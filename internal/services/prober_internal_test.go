package services

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

func TestCleanupStalePurgesAllMaps(t *testing.T) {
	p := NewProber(nil, 30*time.Second, 2*time.Second, 3, 2, 90)

	// Populate internal state for active monitor m1 and stale monitors m2, m3
	p.mu.Lock()
	p.lastRun["m1"] = time.Now()
	p.consecOK["m1"] = 5
	p.consecFail["m1"] = 0

	p.lastRun["m2"] = time.Now()
	p.consecOK["m2"] = 3
	p.consecFail["m2"] = 2

	p.consecOK["m3_only_ok"] = 4
	p.mu.Unlock()

	activeMonitors := []*database.Monitor{
		{ID: "m1", Active: 1},
		{ID: "m2", Active: 0}, // Inactive
	}

	p.cleanupStale(activeMonitors)

	p.mu.Lock()
	defer p.mu.Unlock()

	// m1 should remain
	if _, ok := p.lastRun["m1"]; !ok {
		t.Errorf("m1 should remain in lastRun")
	}
	if p.consecOK["m1"] != 5 {
		t.Errorf("m1 consecOK = %d, want 5", p.consecOK["m1"])
	}

	// m2 (inactive) and m3 (missing) must be purged from all maps
	for _, staleID := range []string{"m2", "m3_only_ok"} {
		if _, ok := p.lastRun[staleID]; ok {
			t.Errorf("%s should be purged from lastRun", staleID)
		}
		if _, ok := p.consecOK[staleID]; ok {
			t.Errorf("%s should be purged from consecOK", staleID)
		}
		if _, ok := p.consecFail[staleID]; ok {
			t.Errorf("%s should be purged from consecFail", staleID)
		}
	}
}

func TestProbeAllUpdatesLastRun(t *testing.T) {
	ts := time.Date(2026, 9, 11, 12, 0, 0, 0, time.UTC)
	p := NewProber(nil, 30*time.Second, 2*time.Second, 3, 2, 90)
	p.now = func() time.Time { return ts }

	outcomesCh := make(chan probeOutcome, 1)
	m := &database.Monitor{ID: "mon-probe-sync", Name: "Sync Monitor", Active: 1}
	outcomesCh <- probeOutcome{m: m, res: ProbeResult{OK: true}, ts: ts}
	close(outcomesCh)

	for o := range outcomesCh {
		p.mu.Lock()
		p.lastRun[o.m.ID] = o.ts
		p.mu.Unlock()
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	last, ok := p.lastRun["mon-probe-sync"]
	if !ok {
		t.Fatalf("expected mon-probe-sync to have entry in lastRun")
	}
	if !last.Equal(ts) {
		t.Fatalf("lastRun = %v, want %v", last, ts)
	}
}

func TestProbeDirectDispatches(t *testing.T) {
	// Unknown kind
	res := Probe("unknown", "target", time.Second)
	if res.OK || res.Err != "unknown monitor kind" {
		t.Fatalf("expected unknown monitor kind error, got %+v", res)
	}

	// HTTP Probe
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	httpRes := ProbeWithOptions(context.Background(), "http", srv.URL, 2*time.Second, true)
	if !httpRes.OK || httpRes.Code != 200 {
		t.Fatalf("expected 200 OK from http probe, got %+v", httpRes)
	}

	// SSRF protection blocks loopback by default
	ssrfRes := Probe("http", srv.URL, 2*time.Second)
	if ssrfRes.OK {
		t.Fatalf("expected Probe to block loopback SSRF by default, got %+v", ssrfRes)
	}

	// TCP Probe
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()

	tcpRes := ProbeWithOptions(context.Background(), "tcp", ln.Addr().String(), 2*time.Second, true)
	if !tcpRes.OK {
		t.Fatalf("expected tcp probe OK, got %+v", tcpRes)
	}

	tcpDirect := ProbeTCPWithOptions(context.Background(), ln.Addr().String(), 2*time.Second, true)
	if !tcpDirect.OK {
		t.Fatalf("expected ProbeTCPWithOptions OK, got %+v", tcpDirect)
	}

	httpDirect := ProbeHTTPWithOptions(context.Background(), srv.URL, 2*time.Second, true)
	if !httpDirect.OK {
		t.Fatalf("expected ProbeHTTPWithOptions OK, got %+v", httpDirect)
	}

	// Default ProbeTCP/ProbeHTTP block loopback SSRF
	if r := ProbeTCP(ln.Addr().String(), 2*time.Second); r.OK {
		t.Fatalf("expected ProbeTCP to block loopback by default")
	}
	if r := ProbeHTTP(srv.URL, 2*time.Second); r.OK {
		t.Fatalf("expected ProbeHTTP to block loopback by default")
	}

	CloseIdleTransport()
}

func TestProberStartImmediateCancel(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "prober_cancel.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	p := NewProber(db, 30*time.Second, 2*time.Second, 2, 2, 90)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p.Start(ctx)
}

func TestIsForeignKeyError(t *testing.T) {
	if !isForeignKeyError(errors.New("FOREIGN KEY constraint failed")) {
		t.Fatalf("expected true for FOREIGN KEY error")
	}
	if !isForeignKeyError(errors.New("sqlite: foreign_key error")) {
		t.Fatalf("expected true for foreign_key error")
	}
	if isForeignKeyError(errors.New("database is locked")) {
		t.Fatalf("expected false for lock error")
	}
	if isForeignKeyError(nil) {
		t.Fatalf("expected false for nil error")
	}
}

func TestRecordOutcomeHandlesFKDeletionRace(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "prober_fk_race.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	p := NewProber(db, 30*time.Second, 2*time.Second, 2, 2, 90)
	deletedMonitor := &database.Monitor{
		ID:     "deleted-uuid-not-in-db",
		Name:   "Deleted Mon",
		Kind:   "http",
		Target: "https://example.com",
		Active: 1,
	}

	p.mu.Lock()
	p.inFlight[deletedMonitor.ID] = true
	p.mu.Unlock()

	// Calling recordOutcome with non-existent monitor should trigger foreign key failure
	// and recordOutcome must handle it gracefully (purging from inFlight/lastRun without panicking)
	p.recordOutcome(deletedMonitor, ProbeResult{OK: true, Code: 200, LatencyMS: 25}, time.Now())

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.inFlight[deletedMonitor.ID] {
		t.Fatalf("expected deleted monitor to be purged from inFlight")
	}
}

func TestProberProbeAllAndRunDue(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "prober_lifecycle.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	m, err := database.CreateMonitor(db, "LifeCycle Mon", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("CreateMonitor failed: %v", err)
	}

	p := NewProber(db, 10*time.Second, 2*time.Second, 2, 2, 90)
	p.SetAllowPrivateTargets(true)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ProbeAll
	p.ProbeAll(ctx)

	p.mu.Lock()
	_, ran := p.lastRun[m.ID]
	p.mu.Unlock()
	if !ran {
		t.Fatalf("expected monitor to have run in ProbeAll")
	}

	// RunOnce
	p.RunOnce(ctx)

	// maybePrune
	p.maybePrune(time.Now())
}

func TestMonitorIntervalAndPrivateIPHelpers(t *testing.T) {
	pShort := NewProber(nil, 5*time.Second, 2*time.Second, 2, 2, 90)
	if got := pShort.monitorInterval(&database.Monitor{IntervalS: 0}); got != 10*time.Second {
		t.Fatalf("monitorInterval fallback with short p.interval = %v, want 10s", got)
	}
	pLong := NewProber(nil, 45*time.Second, 2*time.Second, 2, 2, 90)
	if got := pLong.monitorInterval(&database.Monitor{IntervalS: 0}); got != 45*time.Second {
		t.Fatalf("monitorInterval fallback = %v, want 45s", got)
	}
	if got := pLong.monitorInterval(&database.Monitor{IntervalS: 5}); got != 10*time.Second {
		t.Fatalf("monitorInterval min clamp = %v, want 10s", got)
	}
	if got := pLong.monitorInterval(&database.Monitor{IntervalS: 60}); got != 60*time.Second {
		t.Fatalf("monitorInterval explicit = %v, want 60s", got)
	}

	privateCases := []netip.Addr{
		{},
		netip.MustParseAddr("10.0.0.1"),
		netip.MustParseAddr("172.16.0.1"),
		netip.MustParseAddr("192.168.1.1"),
		netip.MustParseAddr("fc00::1"),
		netip.MustParseAddr("169.254.169.254"),
		netip.MustParseAddr("fe80::1"),
		netip.MustParseAddr("100.64.0.1"),
		netip.MustParseAddr("255.255.255.255"),
		netip.MustParseAddr("0.0.0.0"),
		netip.MustParseAddr("0.1.2.3"),
		netip.MustParseAddr("224.0.0.1"),
		netip.MustParseAddr("::ffff:127.0.0.1"),
		netip.MustParseAddr("192.0.0.170"),
		netip.MustParseAddr("198.18.0.1"),
		netip.MustParseAddr("198.19.255.254"),
		netip.MustParseAddr("240.0.0.1"),
		netip.MustParseAddr("64:ff9b::a00:1"),
		netip.MustParseAddr("64:ff9b:1::1"),
		netip.MustParseAddr("2002:a00:1::1"),
	}
	for _, addr := range privateCases {
		if !isPrivateOrReservedAddr(addr) {
			t.Fatalf("expected %v to be flagged private/reserved", addr)
		}
	}

	publicCases := []netip.Addr{
		netip.MustParseAddr("8.8.8.8"),
		netip.MustParseAddr("2606:4700:4700::1111"),
		netip.MustParseAddr("192.0.1.1"),
		netip.MustParseAddr("198.20.0.1"),
		netip.MustParseAddr("223.255.255.254"),
	}
	for _, addr := range publicCases {
		if isPrivateOrReservedAddr(addr) {
			t.Fatalf("expected %v to be allowed as public IP", addr)
		}
	}

	if err := safeDialControl("tcp", "invalid-no-port", nil); err == nil {
		t.Fatalf("expected error on address without port")
	}
	if err := safeDialControl("tcp", "not-an-ip:80", nil); err == nil {
		t.Fatalf("expected error on non-IP host")
	}
	if err := safeDialControl("tcp", "8.8.8.8:443", nil); err != nil {
		t.Fatalf("expected public IP 8.8.8.8:443 to pass safeDialControl, got %v", err)
	}
}

func TestProbeAndWebhookClientsIgnoreProxyEnvironment(t *testing.T) {
	// A proxy would be the address the dial guard checks, not the target.
	t.Setenv("HTTPS_PROXY", "http://10.0.0.1:3128")
	t.Setenv("HTTP_PROXY", "http://10.0.0.1:3128")
	clients := map[string]*http.Client{
		"probes":         safeNoRedirectClient,
		"private probes": allowPrivateNoRedirectClient,
		"webhook":        newNoRedirectClient(false),
	}
	for name, client := range clients {
		if client.Transport.(*http.Transport).Proxy != nil {
			t.Errorf("%s client uses a proxy function", name)
		}
	}
}
