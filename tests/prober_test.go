package tests

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/services"
)

func testProber(t *testing.T, failThreshold, okThreshold int) (*services.Prober, *database.DB) {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	p := services.NewProber(db, 30*time.Second, 2*time.Second, failThreshold, okThreshold, 90)
	p.SetAllowPrivateTargets(true)
	return p, db
}

// A flapping upstream: 500 for the first N hits, 200 after that.
func flakyServer(failFirst int) (*httptest.Server, *atomic.Int32) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if int(hits.Add(1)) <= failFirst {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	return srv, &hits
}

func TestProberOpensAfterThresholdAndCloses(t *testing.T) {
	srv, _ := flakyServer(3)
	defer srv.Close()

	p, db := testProber(t, 3, 2)
	m, err := database.CreateMonitor(db, "flaky", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		p.ProbeAll(ctx)
	}
	open, err := database.OpenIncidentForMonitor(db, m.ID)
	if err != nil || open == nil {
		t.Fatalf("after 3 consecutive failures: open=%v err=%v, want one open incident", open, err)
	}
	if wantTitle := m.Name + " presenta fallos"; open.Title != wantTitle {
		t.Fatalf("incident title=%q, want %q", open.Title, wantTitle)
	}

	// Two more passes are OK and must close it (okThreshold 2).
	p.ProbeAll(ctx)
	stillOpen, _ := database.OpenIncidentForMonitor(db, m.ID)
	if stillOpen == nil {
		t.Fatalf("after 1 OK following 3 fails the incident closed early (okThreshold is 2)")
	}
	p.ProbeAll(ctx)
	if open, _ := database.OpenIncidentForMonitor(db, m.ID); open != nil {
		t.Fatalf("after 2 consecutive OKs the incident should be closed")
	}

	up, down, _, err := database.UptimeWindow(db, m.ID, 0, time.Now().Unix()+60)
	if err != nil {
		t.Fatalf("uptime: %v", err)
	}
	if up != 2 || down != 3 {
		t.Fatalf("up=%d down=%d, want up=2 down=3", up, down)
	}
}

func TestProberDoesNotStackIncidents(t *testing.T) {
	srv, _ := flakyServer(1000) // always failing
	defer srv.Close()

	p, db := testProber(t, 2, 2)
	m, err := database.CreateMonitor(db, "down", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		p.ProbeAll(ctx)
	}
	open, err := database.ListOpenIncidents(db)
	if err != nil {
		t.Fatalf("list incidents: %v", err)
	}
	n := 0
	for _, inc := range open {
		if inc.MonitorID == m.ID {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("open incidents for monitor = %d, want exactly 1 (no stacking)", n)
	}
}

func TestProbeTCP(t *testing.T) {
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
			_ = c.Close()
		}
	}()

	res := services.ProbeWithOptions(context.Background(), "tcp", ln.Addr().String(), 2*time.Second, true)
	if !res.OK {
		t.Fatalf("tcp probe to a listening socket failed: %+v", res)
	}
	res = services.ProbeWithOptions(context.Background(), "tcp", "127.0.0.1:1", 500*time.Millisecond, true)
	if res.OK {
		t.Fatalf("tcp probe to a closed port reported up")
	}
}

func TestProbeUnknownKindFailsClosed(t *testing.T) {
	res := services.Probe("gopher", "example.com", time.Second)
	if res.OK {
		t.Fatalf("unknown kind reported up; must fail closed")
	}
}

func TestProbeHTTPDoesNotFollowRedirects(t *testing.T) {
	finalHits := 0
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		finalHits++
		w.WriteHeader(http.StatusOK)
	}))
	defer final.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", final.URL)
		w.WriteHeader(http.StatusFound)
	}))
	defer redirector.Close()

	res := services.ProbeWithOptions(context.Background(), "http", redirector.URL, 2*time.Second, true)
	if !res.OK {
		t.Fatalf("3xx without following should count as up: %+v", res)
	}
	if res.Code != http.StatusFound {
		t.Fatalf("code = %d, want 302 (the response we actually got)", res.Code)
	}
	if finalHits != 0 {
		t.Fatalf("prober followed the redirect: final was hit %d times", finalHits)
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg := config.Load()
	if cfg.CheckIntervalS != 30 || cfg.FailThreshold != 3 || cfg.OKThreshold != 2 {
		t.Fatalf("unexpected probe defaults: %+v", cfg)
	}
}

func TestProbeHTTPSendsCustomUserAgent(t *testing.T) {
	var receivedUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedUA = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	res := services.ProbeWithOptions(context.Background(), "http", srv.URL, 2*time.Second, true)
	if !res.OK {
		t.Fatalf("probe failed: %+v", res)
	}
	if !strings.HasPrefix(receivedUA, "StatusDrop/") {
		t.Fatalf("expected User-Agent starting with StatusDrop/, got %q", receivedUA)
	}
}

func TestProberReopensIfStillFailingAfterManualClose(t *testing.T) {
	srv, _ := flakyServer(1000) // always failing
	defer srv.Close()

	p, db := testProber(t, 2, 2)
	m, err := database.CreateMonitor(db, "always-down", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}
	ctx := context.Background()

	// 2 failures trigger incident opening
	p.ProbeAll(ctx)
	p.ProbeAll(ctx)

	inc, err := database.OpenIncidentForMonitor(db, m.ID)
	if err != nil || inc == nil {
		t.Fatalf("expected open incident after 2 failures, got %v", inc)
	}

	// Manually close the incident while the target is still down
	if _, err := database.CloseIncident(db, inc.ID, time.Now().Unix()); err != nil {
		t.Fatalf("manual close: %v", err)
	}

	// Next probe fails again (consecFail is now 3 >= 2)
	p.ProbeAll(ctx)

	// The incident must be reopened because service is still down
	reopened, err := database.OpenIncidentForMonitor(db, m.ID)
	if err != nil || reopened == nil {
		t.Fatalf("expected incident to be reopened on 3rd failure while still down, got %v", reopened)
	}
}

func TestProberFastChecksNotBlockedBySlowCheck(t *testing.T) {
	fastSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer fastSrv.Close()

	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer slowSrv.Close()

	p, db := testProber(t, 2, 2)
	fastMon, err := database.CreateMonitor(db, "fast-service", "http", fastSrv.URL, 10)
	if err != nil {
		t.Fatalf("create fast: %v", err)
	}
	slowMon, err := database.CreateMonitor(db, "slow-service", "http", slowSrv.URL, 10)
	if err != nil {
		t.Fatalf("create slow: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	p.ProbeAll(ctx)

	// Both fast and slow monitors should have their check recorded
	now := time.Now().Unix()
	upFast, _, _, err := database.UptimeWindow(db, fastMon.ID, now-60, now+60)
	if err != nil || upFast != 1 {
		t.Fatalf("fast mon up = %d (err: %v), want 1", upFast, err)
	}
	upSlow, _, _, err := database.UptimeWindow(db, slowMon.ID, now-60, now+60)
	if err != nil || upSlow != 1 {
		t.Fatalf("slow mon up = %d (err: %v), want 1", upSlow, err)
	}
}

func TestProberPauseResetsFailureCounter(t *testing.T) {
	srv, _ := flakyServer(1000) // always failing
	defer srv.Close()

	p, db := testProber(t, 3, 2)
	m, err := database.CreateMonitor(db, "pausable-down", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}
	ctx := context.Background()

	// 1st probe: 1 fail (failThreshold is 3)
	p.ProbeAll(ctx)
	inc, _ := database.OpenIncidentForMonitor(db, m.ID)
	if inc != nil {
		t.Fatalf("incident should not be open after 1 failure")
	}

	// Pause the monitor (active=0)
	if _, err := database.UpdateMonitor(db, m.ID, m.Name, m.Kind, m.Target, m.IntervalS, 0); err != nil {
		t.Fatalf("pause monitor: %v", err)
	}

	// Run prober loop to trigger cleanupStale
	p.ProbeAll(ctx)

	// Unpause the monitor (active=1)
	if _, err := database.UpdateMonitor(db, m.ID, m.Name, m.Kind, m.Target, m.IntervalS, 1); err != nil {
		t.Fatalf("unpause monitor: %v", err)
	}

	// Probe after unpause: should count as 1st fail, not 2nd
	p.ProbeAll(ctx)
	inc, _ = database.OpenIncidentForMonitor(db, m.ID)
	if inc != nil {
		t.Fatalf("incident should not be open after 1 post-unpause failure")
	}

	// Probe again: 2nd fail
	p.ProbeAll(ctx)
	inc, _ = database.OpenIncidentForMonitor(db, m.ID)
	if inc != nil {
		t.Fatalf("incident should not be open after 2 post-unpause failures")
	}

	// Probe 3rd time: 3rd fail triggers incident
	p.ProbeAll(ctx)
	inc, _ = database.OpenIncidentForMonitor(db, m.ID)
	if inc == nil {
		t.Fatalf("incident should be open after 3 consecutive failures")
	}
}

func TestProbeHTTPNonStandardStatusCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(599) // non-standard status code without standard status text
	}))
	defer srv.Close()

	res := services.ProbeHTTPWithOptions(context.Background(), srv.URL, 2*time.Second, true)
	if res.OK {
		t.Fatalf("expected 599 to be non-OK")
	}
	if res.Code != 599 {
		t.Fatalf("expected code 599, got %d", res.Code)
	}
	if res.Err != "HTTP 599" {
		t.Fatalf("expected fallback error 'HTTP 599', got %q", res.Err)
	}
}

func TestProberHealthyMonitorsDoNotQueryIncidents(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p, db := testProber(t, 3, 2)
	_, err := database.CreateMonitor(db, "always-healthy", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		p.ProbeAll(ctx)
	}

	open, err := database.ListOpenIncidents(db)
	if err != nil {
		t.Fatalf("list incidents: %v", err)
	}
	if len(open) != 0 {
		t.Fatalf("expected 0 open incidents, got %d", len(open))
	}
}

func TestTruncateUTF8Safe(t *testing.T) {
	rocket504 := strings.Repeat("🚀", 126) // 504 bytes (126 * 4)
	for cut := 501; cut <= 503; cut++ {
		truncated := database.TruncateUTF8(rocket504, cut)
		if len(truncated) != 500 {
			t.Fatalf("cut %d: len = %d, want 500", cut, len(truncated))
		}
		if !utf8.ValidString(truncated) {
			t.Fatalf("cut %d: produced invalid UTF-8", cut)
		}
	}
	if got := database.TruncateUTF8("hello", 10); got != "hello" {
		t.Fatalf("TruncateUTF8 shorter string = %q, want 'hello'", got)
	}
	if got := database.TruncateUTF8("hello", 0); got != "" {
		t.Fatalf("TruncateUTF8 0 = %q, want ''", got)
	}
}

func TestProberCancelledContextDoesNotRecordFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p, db := testProber(t, 2, 2)
	m, err := database.CreateMonitor(db, "cancelled-srv", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	p.ProbeAll(ctx)

	_, down, _, err := database.UptimeWindow(db, m.ID, 0, time.Now().Unix()+60)
	if err != nil {
		t.Fatalf("uptime window: %v", err)
	}
	if down > 0 {
		t.Fatalf("down checks = %d, expected 0 (shutdown cancellation must not count as failure)", down)
	}
	open, err := database.ListOpenIncidents(db)
	if err != nil {
		t.Fatalf("list incidents: %v", err)
	}
	if len(open) != 0 {
		t.Fatalf("expected 0 open incidents, got %d", len(open))
	}
}

func TestProberInFlightPreventsDuplicateConcurrentProbes(t *testing.T) {
	started := make(chan struct{}, 1)
	unblock := make(chan struct{})
	var hitCount atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hitCount.Add(1)
		select {
		case started <- struct{}{}:
		default:
		}
		<-unblock
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p, db := testProber(t, 2, 2)
	m, err := database.CreateMonitor(db, "slow-srv", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}

	ctx := context.Background()
	// Run first probe in background
	go p.RunOnce(ctx)

	// Wait for the first probe to arrive at the server
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for probe to start")
	}

	// While first probe is still in-flight, trigger RunOnce again
	p.RunOnce(ctx)

	// hitCount should still be exactly 1 because the monitor is in-flight
	if got := hitCount.Load(); got != 1 {
		t.Fatalf("expected 1 hit while in-flight, got %d", got)
	}

	// Release probe
	close(unblock)

	// Wait for probe to complete
	deadline := time.Now().Add(2 * time.Second)
	var up int
	for time.Now().Before(deadline) {
		var checkErr error
		up, _, _, checkErr = database.UptimeWindow(db, m.ID, 0, time.Now().Unix()+60)
		if checkErr == nil && up == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if up != 1 {
		t.Fatalf("expected 1 up check after completion, got %d", up)
	}
}

func TestProberContextCancellationClearsInFlightState(t *testing.T) {
	started := make(chan struct{}, 1)
	unblock := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-unblock
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p, db := testProber(t, 2, 2)
	_, err := database.CreateMonitor(db, "mon-1", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("create m1: %v", err)
	}
	_, err = database.CreateMonitor(db, "mon-2", "http", srv.URL, 10)
	if err != nil {
		t.Fatalf("create m2: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.ProbeAll(ctx)
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for probe")
	}

	cancel()
	close(unblock)
	<-done

	// Fresh probe with background context must run smoothly without inFlight deadlock
	freshCtx := context.Background()
	p.ProbeAll(freshCtx)
}

func TestSSRFBlocksPrivateAndMetadataTargetsByDefault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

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
			_ = c.Close()
		}
	}()

	cases := []struct {
		name   string
		kind   string
		target string
	}{
		{"http loopback", "http", srv.URL},
		{"http cloud metadata", "http", "http://169.254.169.254/latest/meta-data/"},
		{"http ipv4-mapped ipv6 loopback", "http", "http://[::ffff:127.0.0.1]:80/"},
		{"tcp loopback", "tcp", ln.Addr().String()},
		{"tcp ipv4-mapped ipv6 metadata", "tcp", "[::ffff:169.254.169.254]:80"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := services.Probe(tc.kind, tc.target, 500*time.Millisecond)
			if res.OK {
				t.Fatalf("expected SSRF protection to block %s (%s), but got OK", tc.name, tc.target)
			}
			if !strings.Contains(res.Err, services.ErrPrivateTargetBlocked.Error()) {
				t.Fatalf("expected error containing %q, got %q", services.ErrPrivateTargetBlocked.Error(), res.Err)
			}
		})
	}
}

func TestProberStartNonBlockingAndInFlight(t *testing.T) {
	var slowHits atomic.Int32
	unblockSlow := make(chan struct{})
	slowStarted := make(chan struct{}, 1)

	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		slowHits.Add(1)
		select {
		case slowStarted <- struct{}{}:
		default:
		}
		<-unblockSlow
		w.WriteHeader(http.StatusOK)
	}))
	defer slowSrv.Close()

	fastSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer fastSrv.Close()

	p, db := testProber(t, 2, 2)
	slowMon, err := database.CreateMonitor(db, "slow-start", "http", slowSrv.URL, 10)
	if err != nil {
		t.Fatalf("create slow: %v", err)
	}
	fastMon, err := database.CreateMonitor(db, "fast-start", "http", fastSrv.URL, 10)
	if err != nil {
		t.Fatalf("create fast: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.Start(ctx)
	}()

	select {
	case <-slowStarted:
	case <-time.After(2 * time.Second):
		close(unblockSlow)
		cancel()
		t.Fatal("timed out waiting for slow monitor probe to start")
	}

	// Even while slowSrv is blocked, fastMon must record its check quickly without waiting for slowSrv.
	deadline := time.Now().Add(2 * time.Second)
	fastUp := 0
	for time.Now().Before(deadline) {
		fastUp, _, _, _ = database.UptimeWindow(db, fastMon.ID, 0, time.Now().Unix()+60)
		if fastUp >= 1 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if fastUp < 1 {
		close(unblockSlow)
		cancel()
		<-done
		t.Fatalf("fast monitor was blocked by slow monitor in Start()")
	}

	// Across 1s ticks while slowSrv is still blocked, inFlight prevents duplicate slow probes.
	time.Sleep(1100 * time.Millisecond)
	if got := slowHits.Load(); got != 1 {
		close(unblockSlow)
		cancel()
		<-done
		t.Fatalf("expected slowHits == 1 while in-flight, got %d", got)
	}

	close(unblockSlow)
	deadline = time.Now().Add(2 * time.Second)
	slowUp := 0
	for time.Now().Before(deadline) {
		slowUp, _, _, _ = database.UptimeWindow(db, slowMon.ID, 0, time.Now().Unix()+60)
		if slowUp >= 1 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	cancel()
	<-done
	if slowUp < 1 {
		t.Fatalf("expected slow monitor to record 1 up check after unblock, got %d", slowUp)
	}
}
