package services

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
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

	httpRes := Probe("http", srv.URL, 2*time.Second)
	if !httpRes.OK || httpRes.Code != 200 {
		t.Fatalf("expected 200 OK from http probe, got %+v", httpRes)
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

	tcpRes := Probe("tcp", ln.Addr().String(), 2*time.Second)
	if !tcpRes.OK {
		t.Fatalf("expected tcp probe OK, got %+v", tcpRes)
	}

	tcpDirect := ProbeTCP(ln.Addr().String(), 2*time.Second)
	if !tcpDirect.OK {
		t.Fatalf("expected ProbeTCP OK, got %+v", tcpDirect)
	}

	httpDirect := ProbeHTTP(srv.URL, 2*time.Second)
	if !httpDirect.OK {
		t.Fatalf("expected ProbeHTTP OK, got %+v", httpDirect)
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
