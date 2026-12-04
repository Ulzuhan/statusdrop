package services

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

type ProbeResult struct {
	OK        bool
	LatencyMS int
	Code      int
	Err       string
}

// Probe dispatches by monitor kind. Unknown kinds fail closed: an
// unrecognized kind is recorded as down, never skipped silently.
func Probe(kind, target string, timeout time.Duration) ProbeResult {
	return ProbeWithContext(context.Background(), kind, target, timeout)
}

func ProbeWithContext(ctx context.Context, kind, target string, timeout time.Duration) ProbeResult {
	switch kind {
	case "http":
		return ProbeHTTPWithContext(ctx, target, timeout)
	case "tcp":
		return ProbeTCPWithContext(ctx, target, timeout)
	default:
		return ProbeResult{Err: "unknown monitor kind"}
	}
}

var noRedirectClient = &http.Client{
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	},
}

// CloseIdleTransport closes any idle keep-alive connections pooled in the HTTP probe client.
func CloseIdleTransport() {
	if tr, ok := noRedirectClient.Transport.(*http.Transport); ok {
		tr.CloseIdleConnections()
	}
}

// ProbeHTTP issues one GET with redirects disabled: a redirect target is
// someone else's infrastructure, and following it would probe an address
// the operator never configured. 2xx-3xx counts as up.
func ProbeHTTP(target string, timeout time.Duration) ProbeResult {
	return ProbeHTTPWithContext(context.Background(), target, timeout)
}

func ProbeHTTPWithContext(ctx context.Context, target string, timeout time.Duration) ProbeResult {
	start := time.Now()
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(timeoutCtx, http.MethodGet, target, nil)
	if err != nil {
		return ProbeResult{Err: err.Error()}
	}
	req.Header.Set("User-Agent", "StatusDrop/0.4 (+https://github.com/Ulzuhan/statusdrop)")
	resp, err := noRedirectClient.Do(req)
	latency := int(time.Since(start).Milliseconds())
	if latency < 0 {
		latency = 0
	}
	if err != nil {
		return ProbeResult{LatencyMS: latency, Err: err.Error()}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	ok := resp.StatusCode >= 200 && resp.StatusCode < 400
	res := ProbeResult{OK: ok, LatencyMS: latency, Code: resp.StatusCode}
	if !ok {
		res.Err = http.StatusText(resp.StatusCode)
		if res.Err == "" {
			res.Err = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
	}
	return res
}

func ProbeTCP(target string, timeout time.Duration) ProbeResult {
	return ProbeTCPWithContext(context.Background(), target, timeout)
}

func ProbeTCPWithContext(ctx context.Context, target string, timeout time.Duration) ProbeResult {
	start := time.Now()
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(timeoutCtx, "tcp", target)
	latency := int(time.Since(start).Milliseconds())
	if latency < 0 {
		latency = 0
	}
	if err != nil {
		return ProbeResult{LatencyMS: latency, Err: err.Error()}
	}
	_ = conn.Close()
	return ProbeResult{OK: true, LatencyMS: latency}
}

type Prober struct {
	db            *database.DB
	interval      time.Duration
	timeout       time.Duration
	failThreshold int
	okThreshold   int
	retentionDays int
	now           func() time.Time

	mu         sync.Mutex
	consecFail map[string]int
	consecOK   map[string]int
	lastRun    map[string]time.Time
	inFlight   map[string]bool
	lastPrune  time.Time
}

func NewProber(db *database.DB, interval, timeout time.Duration, failThreshold, okThreshold, retentionDays int) *Prober {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	if failThreshold < 1 {
		failThreshold = 1
	}
	if okThreshold < 1 {
		okThreshold = 1
	}
	if retentionDays < 1 {
		retentionDays = 90
	}
	return &Prober{
		db:            db,
		interval:      interval,
		timeout:       timeout,
		failThreshold: failThreshold,
		okThreshold:   okThreshold,
		retentionDays: retentionDays,
		now:           time.Now,
		consecFail:    map[string]int{},
		consecOK:      map[string]int{},
		lastRun:       map[string]time.Time{},
		inFlight:      map[string]bool{},
	}
}

// Start ticks every second and probes monitors whose schedule is due.
// One goroutine, one process: single-node by design, like the rest of
// the house. Stops when ctx is cancelled.
func (p *Prober) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	p.RunOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			p.runDue(ctx, now)
			p.maybePrune(now)
		}
	}
}

// RunOnce probes every active monitor whose schedule is due.
func (p *Prober) RunOnce(ctx context.Context) {
	p.runDue(ctx, p.now())
}

type probeOutcome struct {
	m   *database.Monitor
	res ProbeResult
	ts  time.Time
}

const maxConcurrentProbes = 32

// ProbeAll probes every active monitor concurrently regardless of schedule. Used by
// tests and by a future manual "check now" action; Start never calls it.
func (p *Prober) ProbeAll(ctx context.Context) {
	monitors, err := database.ListMonitors(p.db)
	if err != nil {
		log.Printf("[PROBER] Failed to list monitors: %v", err)
		return
	}
	var due []*database.Monitor
	p.mu.Lock()
	p.cleanupStaleLocked(monitors)
	for _, m := range monitors {
		if m.Active != 1 {
			continue
		}
		select {
		case <-ctx.Done():
			p.mu.Unlock()
			return
		default:
		}
		p.inFlight[m.ID] = true
		due = append(due, m)
	}
	p.mu.Unlock()
	if len(due) == 0 {
		return
	}
	outcomesCh := make(chan probeOutcome, len(due))
	sem := make(chan struct{}, maxConcurrentProbes)
	var wg sync.WaitGroup
	for idx, m := range due {
		select {
		case <-ctx.Done():
			p.mu.Lock()
			for _, rem := range due[idx:] {
				delete(p.inFlight, rem.ID)
			}
			p.mu.Unlock()
			goto waitProbeAll
		case sem <- struct{}{}:
		}
		wg.Add(1)
		go func(mon *database.Monitor) {
			defer wg.Done()
			defer func() { <-sem }()
			ts := p.now()
			res := ProbeWithContext(ctx, mon.Kind, mon.Target, p.timeout)
			outcomesCh <- probeOutcome{m: mon, res: res, ts: ts}
		}(m)
	}
waitProbeAll:
	go func() {
		wg.Wait()
		close(outcomesCh)
	}()
	for o := range outcomesCh {
		if o.m == nil {
			continue
		}
		if ctx.Err() != nil && !o.res.OK {
			p.mu.Lock()
			delete(p.inFlight, o.m.ID)
			p.mu.Unlock()
			continue
		}
		p.recordOutcome(o.m, o.res, o.ts)
	}
}

func (p *Prober) runDue(ctx context.Context, now time.Time) {
	monitors, err := database.ListMonitors(p.db)
	if err != nil {
		log.Printf("[PROBER] Failed to list monitors: %v", err)
		return
	}
	var due []*database.Monitor
	p.mu.Lock()
	p.cleanupStaleLocked(monitors)
	for _, m := range monitors {
		if m.Active != 1 || p.inFlight[m.ID] {
			continue
		}
		interval := time.Duration(m.IntervalS) * time.Second
		if interval < 10*time.Second {
			interval = 10 * time.Second
		}
		last, seen := p.lastRun[m.ID]
		if seen && now.Sub(last) < interval {
			continue
		}
		p.inFlight[m.ID] = true
		due = append(due, m)
	}
	p.mu.Unlock()
	if len(due) == 0 {
		return
	}
	outcomesCh := make(chan probeOutcome, len(due))
	sem := make(chan struct{}, maxConcurrentProbes)
	var wg sync.WaitGroup
	for idx, m := range due {
		select {
		case <-ctx.Done():
			p.mu.Lock()
			for _, rem := range due[idx:] {
				delete(p.inFlight, rem.ID)
			}
			p.mu.Unlock()
			goto waitRunDue
		case sem <- struct{}{}:
		}
		wg.Add(1)
		go func(mon *database.Monitor) {
			defer wg.Done()
			defer func() { <-sem }()
			ts := p.now()
			res := ProbeWithContext(ctx, mon.Kind, mon.Target, p.timeout)
			outcomesCh <- probeOutcome{m: mon, res: res, ts: ts}
		}(m)
	}
waitRunDue:
	go func() {
		wg.Wait()
		close(outcomesCh)
	}()
	for o := range outcomesCh {
		if o.m == nil {
			continue
		}
		if ctx.Err() != nil && !o.res.OK {
			p.mu.Lock()
			delete(p.inFlight, o.m.ID)
			p.mu.Unlock()
			continue
		}
		p.recordOutcome(o.m, o.res, o.ts)
	}
}

func (p *Prober) recordOutcome(m *database.Monitor, res ProbeResult, now time.Time) {
	if err := database.RecordCheck(p.db, m.ID, now.Unix(), res.OK, res.LatencyMS, res.Code, res.Err); err != nil {
		if isForeignKeyError(err) {
			log.Printf("[PROBER] Monitor %s was deleted while probe was in-flight; ignoring check: %v", m.ID, err)
			p.mu.Lock()
			delete(p.inFlight, m.ID)
			delete(p.lastRun, m.ID)
			delete(p.consecOK, m.ID)
			delete(p.consecFail, m.ID)
			p.mu.Unlock()
			return
		}
		log.Printf("[PROBER] Failed to record check for monitor %s: %v", m.ID, err)
	}

	var shouldClose, shouldOpen bool
	p.mu.Lock()
	delete(p.inFlight, m.ID)
	p.lastRun[m.ID] = now
	if res.OK {
		p.consecOK[m.ID]++
		p.consecFail[m.ID] = 0
		if p.consecOK[m.ID] == p.okThreshold {
			shouldClose = true
		}
		if p.consecOK[m.ID] > p.okThreshold {
			p.consecOK[m.ID] = p.okThreshold + 1
		}
	} else {
		p.consecFail[m.ID]++
		p.consecOK[m.ID] = 0
		if p.consecFail[m.ID] >= p.failThreshold {
			shouldOpen = true
			if p.consecFail[m.ID] > p.failThreshold {
				p.consecFail[m.ID] = p.failThreshold + 1
			}
		}
	}
	p.mu.Unlock()

	if shouldClose {
		if open, err := database.OpenIncidentForMonitor(p.db, m.ID); err == nil && open != nil {
			_, _ = database.CloseIncident(p.db, open.ID, now.Unix())
		}
	} else if shouldOpen {
		_, _ = database.CreateIncidentStrict(p.db, m.ID, m.Name+" presenta fallos", now.Unix())
	}
}

func isForeignKeyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "foreign key") || strings.Contains(msg, "foreign_key")
}

func (p *Prober) cleanupStale(monitors []*database.Monitor) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cleanupStaleLocked(monitors)
}

func (p *Prober) cleanupStaleLocked(monitors []*database.Monitor) {
	activeMap := make(map[string]bool, len(monitors))
	for _, m := range monitors {
		if m.Active == 1 {
			activeMap[m.ID] = true
		}
	}
	for id := range p.lastRun {
		if !activeMap[id] {
			delete(p.lastRun, id)
		}
	}
	for id := range p.consecFail {
		if !activeMap[id] {
			delete(p.consecFail, id)
		}
	}
	for id := range p.consecOK {
		if !activeMap[id] {
			delete(p.consecOK, id)
		}
	}
	for id := range p.inFlight {
		if !activeMap[id] {
			delete(p.inFlight, id)
		}
	}
}

func (p *Prober) maybePrune(now time.Time) {
	p.mu.Lock()
	last := p.lastPrune
	p.mu.Unlock()
	if !last.IsZero() && now.Sub(last) < 24*time.Hour {
		return
	}
	if err := database.Prune(p.db, now.Unix(), p.retentionDays); err != nil {
		log.Printf("[PROBER] Daily prune failed: %v (will retry in 1 hour)", err)
		p.mu.Lock()
		p.lastPrune = now.Add(-23 * time.Hour)
		p.mu.Unlock()
	} else {
		p.mu.Lock()
		p.lastPrune = now
		p.mu.Unlock()
	}
}
