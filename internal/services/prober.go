package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/buildinfo"
	"github.com/Ulzuhan/statusdrop/internal/database"
)

var ErrPrivateTargetBlocked = errors.New("probe target resolves to a private or reserved IP address")

// reservedPrefixes are ranges the netip predicates do not cover. Two of them
// carry an IPv4 address inside IPv6 (NAT64 and 6to4), so a gateway on the path
// could turn them into a private IPv4 destination.
var reservedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),      // "this network"
	netip.MustParsePrefix("100.64.0.0/10"),  // CGNAT
	netip.MustParsePrefix("192.0.0.0/24"),   // IETF protocol assignments
	netip.MustParsePrefix("198.18.0.0/15"),  // benchmarking
	netip.MustParsePrefix("240.0.0.0/4"),    // reserved, with broadcast
	netip.MustParsePrefix("64:ff9b::/96"),   // NAT64, well-known prefix
	netip.MustParsePrefix("64:ff9b:1::/48"), // NAT64, local use
	netip.MustParsePrefix("2002::/16"),      // 6to4
}

type ProbeResult struct {
	OK        bool
	LatencyMS int
	Code      int
	Err       string
}

func isPrivateOrReservedAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsValid() {
		return true
	}
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, prefix := range reservedPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func safeDialControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return ErrPrivateTargetBlocked
	}
	addr, err := netip.ParseAddr(host)
	if err != nil || isPrivateOrReservedAddr(addr) {
		return ErrPrivateTargetBlocked
	}
	return nil
}

// Probe dispatches by monitor kind with private/reserved IP blocking enabled.
// Unknown kinds fail closed: an unrecognized kind is recorded as down, never skipped silently.
func Probe(kind, target string, timeout time.Duration) ProbeResult {
	return ProbeWithContext(context.Background(), kind, target, timeout)
}

func ProbeWithContext(ctx context.Context, kind, target string, timeout time.Duration) ProbeResult {
	return ProbeWithOptions(ctx, kind, target, timeout, false)
}

func ProbeWithOptions(ctx context.Context, kind, target string, timeout time.Duration, allowPrivate bool) ProbeResult {
	switch kind {
	case "http":
		return ProbeHTTPWithOptions(ctx, target, timeout, allowPrivate)
	case "tcp":
		return ProbeTCPWithOptions(ctx, target, timeout, allowPrivate)
	default:
		return ProbeResult{Err: "unknown monitor kind"}
	}
}

func newNoRedirectClient(allowPrivate bool) *http.Client {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	if !allowPrivate {
		dialer.Control = safeDialControl
	}
	return &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
		// No proxy, even if the environment names one: the dial guard checks
		// the address it connects to, and through a proxy that is the proxy.
		Transport: &http.Transport{
			Proxy:                 nil,
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
	}
}

var (
	safeNoRedirectClient         = newNoRedirectClient(false)
	allowPrivateNoRedirectClient = newNoRedirectClient(true)
)

// CloseIdleTransport closes any idle keep-alive connections pooled in the HTTP probe clients.
func CloseIdleTransport() {
	for _, client := range []*http.Client{safeNoRedirectClient, allowPrivateNoRedirectClient} {
		if tr, ok := client.Transport.(*http.Transport); ok {
			tr.CloseIdleConnections()
		}
	}
}

// ProbeHTTP uses GET with redirects disabled: a redirect target is
// someone else's infrastructure, and following it would probe an address
// the operator never configured. 2xx-3xx counts as up.
func ProbeHTTP(target string, timeout time.Duration) ProbeResult {
	return ProbeHTTPWithContext(context.Background(), target, timeout)
}

func ProbeHTTPWithContext(ctx context.Context, target string, timeout time.Duration) ProbeResult {
	return ProbeHTTPWithOptions(ctx, target, timeout, false)
}

func ProbeHTTPWithOptions(ctx context.Context, target string, timeout time.Duration, allowPrivate bool) ProbeResult {
	client := safeNoRedirectClient
	if allowPrivate {
		client = allowPrivateNoRedirectClient
	}
	return probeGET(ctx, client, target, timeout)
}

func probeGET(ctx context.Context, client *http.Client, target string, timeout time.Duration) ProbeResult {
	start := time.Now()
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(timeoutCtx, http.MethodGet, target, nil)
	if err != nil {
		return ProbeResult{Err: err.Error()}
	}
	req.Header.Set("User-Agent", buildinfo.UserAgent())
	resp, err := getWithResetRetry(client, req)
	latency := max(0, int(time.Since(start).Milliseconds()))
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

func getWithResetRetry(client *http.Client, req *http.Request) (*http.Response, error) {
	resp, err := client.Do(req)
	// Only a reset while reading the first response qualifies. Never retry a
	// status code, a dial or certificate error, or a cancelled check. Use the
	// original deadline for both requests and record one end-to-end latency.
	var op *net.OpError
	if req.Method != http.MethodGet || resp != nil || !errors.As(err, &op) || op.Op != "read" || !errors.Is(op, syscall.ECONNRESET) {
		return resp, err
	}
	ctx := req.Context()
	delay := 80*time.Millisecond + rand.N(100*time.Millisecond)
	if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) <= delay {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(delay):
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	// A new pool avoids the failed connection while keeping the original
	// dial policy, TLS settings and redirect restrictions.
	next := *client
	if tr, ok := client.Transport.(*http.Transport); ok {
		next.Transport = tr.Clone()
		defer next.CloseIdleConnections()
	}
	resp, err = next.Do(req.Clone(ctx))
	log.Printf("[PROBER] HTTP read reset retried, response received=%t", resp != nil)
	return resp, err
}

func ProbeTCP(target string, timeout time.Duration) ProbeResult {
	return ProbeTCPWithContext(context.Background(), target, timeout)
}

func ProbeTCPWithContext(ctx context.Context, target string, timeout time.Duration) ProbeResult {
	return ProbeTCPWithOptions(ctx, target, timeout, false)
}

func ProbeTCPWithOptions(ctx context.Context, target string, timeout time.Duration, allowPrivate bool) ProbeResult {
	start := time.Now()
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	d := net.Dialer{Timeout: timeout}
	if !allowPrivate {
		d.Control = safeDialControl
	}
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
	deploymentFile      string
	canAutoResolve      func(string) bool
	db                  *database.DB
	interval            time.Duration
	timeout             time.Duration
	failThreshold       int
	okThreshold         int
	retentionDays       int
	allowPrivateTargets bool
	notifier            *WebhookNotifier
	now                 func() time.Time

	sem        chan struct{}
	wg         sync.WaitGroup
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
		sem:           make(chan struct{}, maxConcurrentProbes),
		consecFail:    map[string]int{},
		consecOK:      map[string]int{},
		lastRun:       map[string]time.Time{},
		inFlight:      map[string]bool{},
	}
}

// SetAllowPrivateTargets controls whether probes are allowed to connect to
// private, loopback, or link-local IP addresses (disabled by default for SSRF protection).
func (p *Prober) SetAllowPrivateTargets(allow bool) {
	p.mu.Lock()
	p.allowPrivateTargets = allow
	p.mu.Unlock()
}

// SetAutoResolvePolicy sets the optional incident filter for automatic recovery.
func (p *Prober) SetAutoResolvePolicy(allow func(string) bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.canAutoResolve = allow
}

// SetNotifier attaches an optional asynchronous WebhookNotifier for incident transitions.
func (p *Prober) SetNotifier(n *WebhookNotifier) {
	p.mu.Lock()
	p.notifier = n
	p.mu.Unlock()
}

// Start ticks every second and dispatches probes asynchronously for monitors whose
// schedule is due without blocking slow monitors on the ticker loop. Stops when ctx is cancelled.
func (p *Prober) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	p.dispatchDue(ctx, p.now())
	for {
		select {
		case <-ctx.Done():
			p.wg.Wait()
			return
		case now := <-ticker.C:
			p.dispatchDue(ctx, now)
			p.maybePrune(now)
		}
	}
}

// RunOnce probes every active monitor whose schedule is due and waits for completion.
func (p *Prober) RunOnce(ctx context.Context) {
	p.runDue(ctx, p.now())
}

type probeOutcome struct {
	m   *database.Monitor
	res ProbeResult
	ts  time.Time
}

const maxConcurrentProbes = 32

func (p *Prober) monitorInterval(m *database.Monitor) time.Duration {
	if m.IntervalS > 0 {
		interval := time.Duration(m.IntervalS) * time.Second
		if interval < 10*time.Second {
			return 10 * time.Second
		}
		return interval
	}
	if p.interval < 10*time.Second {
		return 10 * time.Second
	}
	return p.interval
}

func (p *Prober) dispatchDue(ctx context.Context, now time.Time) {
	monitors, err := database.ListMonitors(p.db)
	if err != nil {
		log.Printf("[PROBER] Failed to list monitors: %v", err)
		return
	}
	var due []*database.Monitor
	p.mu.Lock()
	p.cleanupStaleLocked(monitors)
	allowPrivate := p.allowPrivateTargets
	for _, m := range monitors {
		if m.Active != 1 || p.inFlight[m.ID] {
			continue
		}
		interval := p.monitorInterval(m)
		last, seen := p.lastRun[m.ID]
		if seen && now.Sub(last) < interval {
			continue
		}
		p.inFlight[m.ID] = true
		due = append(due, m)
	}
	p.mu.Unlock()

	for idx, m := range due {
		if ctx.Err() != nil {
			p.mu.Lock()
			for _, rem := range due[idx:] {
				delete(p.inFlight, rem.ID)
			}
			p.mu.Unlock()
			return
		}
		select {
		case p.sem <- struct{}{}:
		default:
			p.mu.Lock()
			delete(p.inFlight, m.ID)
			p.mu.Unlock()
			continue
		}
		p.wg.Add(1)
		go func(mon *database.Monitor) {
			defer p.wg.Done()
			defer func() { <-p.sem }()
			ts := p.now()
			res := ProbeWithOptions(ctx, mon.Kind, mon.Target, p.timeout, allowPrivate)
			if ctx.Err() != nil && !res.OK {
				p.mu.Lock()
				delete(p.inFlight, mon.ID)
				p.mu.Unlock()
				return
			}
			p.recordOutcome(mon, res, ts)
		}(m)
	}
}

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
	allowPrivate := p.allowPrivateTargets
	for _, m := range monitors {
		if m.Active != 1 || p.inFlight[m.ID] {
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
		case p.sem <- struct{}{}:
		}
		wg.Add(1)
		go func(mon *database.Monitor) {
			defer wg.Done()
			defer func() { <-p.sem }()
			ts := p.now()
			res := ProbeWithOptions(ctx, mon.Kind, mon.Target, p.timeout, allowPrivate)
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
	allowPrivate := p.allowPrivateTargets
	for _, m := range monitors {
		if m.Active != 1 || p.inFlight[m.ID] {
			continue
		}
		interval := p.monitorInterval(m)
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
		case p.sem <- struct{}{}:
		}
		wg.Add(1)
		go func(mon *database.Monitor) {
			defer wg.Done()
			defer func() { <-p.sem }()
			ts := p.now()
			res := ProbeWithOptions(ctx, mon.Kind, mon.Target, p.timeout, allowPrivate)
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
	if !res.OK && m.Public == 1 && p.deploymentFailure(m.ID, now) {
		// Keep the existing streak and incident. This is neither success nor failure.
		p.mu.Lock()
		delete(p.inFlight, m.ID)
		p.lastRun[m.ID] = now
		p.mu.Unlock()
		log.Printf("[PROBER] Monitor %s: excluded failed probe during scheduled deployment", m.ID)
		return
	}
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
	notifier := p.notifier
	allow := p.canAutoResolve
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

	// Do not schedule another probe of this monitor while its transition is
	// pending. The database call runs without holding the global mutex.
	defer func() {
		p.mu.Lock()
		delete(p.inFlight, m.ID)
		p.mu.Unlock()
	}()
	if shouldClose {
		if err := p.closeRecovered(m, now, allow, notifier); err != nil && !errors.Is(err, sql.ErrNoRows) {
			// Re-arm the transition, not a permanent query on every healthy
			// probe. A subsequent failure resets the success streak as usual.
			p.mu.Lock()
			if p.lastRun[m.ID].Equal(now) && p.consecOK[m.ID] == p.okThreshold {
				p.consecOK[m.ID]--
			}
			p.mu.Unlock()
			log.Printf("[PROBER] Could not resolve incident for monitor %s, will retry on recovery: %v", m.ID, err)
		}
	} else if shouldOpen {
		if inc, openErr := database.CreateIncidentStrict(p.db, m.ID, m.Name+" is failing", now.Unix()); openErr == nil && inc != nil {
			notifier.Notify(WebhookEvent{
				Event:       "incident.opened",
				Timestamp:   now.Unix(),
				MonitorID:   m.ID,
				MonitorName: m.Name,
				Public:      m.Public == 1,
				IncidentID:  inc.ID,
				Title:       inc.Title,
			})
		}
	}
}

func (p *Prober) closeRecovered(m *database.Monitor, now time.Time, allow func(string) bool, notifier *WebhookNotifier) error {
	open, err := database.OpenIncidentForMonitor(p.db, m.ID)
	if err != nil {
		return err
	}
	if allow != nil && !allow(open.ID) {
		return nil
	}
	closed, err := database.CloseIncident(p.db, open.ID, now.Unix())
	if err != nil {
		return err
	}
	notifier.Notify(WebhookEvent{
		Event:       "incident.closed",
		Timestamp:   now.Unix(),
		MonitorID:   m.ID,
		MonitorName: m.Name,
		Public:      m.Public == 1,
		IncidentID:  closed.ID,
		Title:       closed.Title,
	})
	return nil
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
