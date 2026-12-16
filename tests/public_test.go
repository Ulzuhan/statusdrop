package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
	"github.com/Ulzuhan/statusdrop/internal/services"
)

func TestBadgeUnknownMonitor(t *testing.T) {
	r, _, _ := testRouterDev(t)
	req := httptest.NewRequest(http.MethodGet, "/badge/does-not-exist.svg", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("badge missing = %d, want 404", rec.Code)
	}
}

func TestBadgeAndUptimeAfterProbes(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "site", "http", upstream.URL, 10)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}
	p := services.NewProber(db, 30*time.Second, 2*time.Second, 3, 2, 90)
	p.SetAllowPrivateTargets(true)
	p.ProbeAll(context.Background())

	req := httptest.NewRequest(http.MethodGet, "/badge/"+m.ID+".svg", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("badge = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("badge content-type = %q, want image/svg+xml", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age=60") {
		t.Fatalf("badge cache = %q, want public max-age=60", cc)
	}
	if !strings.Contains(rec.Body.String(), "100.0%") {
		t.Fatalf("badge body should show 100.0%%, got: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "<title>uptime: 100.0%</title>") {
		t.Fatalf("badge missing accessible <title> element: %s", rec.Body.String())
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected Access-Control-Allow-Origin: * on badge, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	req = httptest.NewRequest(http.MethodGet, "/api/monitors/"+m.ID+"/uptime?days=7", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("uptime = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		MonitorID string `json:"monitor_id"`
		Days      []struct {
			Day  string `json:"day"`
			Up   int    `json:"up"`
			Down int    `json:"down"`
		} `json:"days"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("uptime body is not JSON: %v", err)
	}
	if len(body.Days) != 7 {
		t.Fatalf("uptime days = %d, want 7", len(body.Days))
	}
}

func TestStatusJSONReflectsProbes(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "site", "http", upstream.URL, 10)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}
	p := services.NewProber(db, 30*time.Second, 2*time.Second, 3, 2, 90)
	p.SetAllowPrivateTargets(true)
	p.ProbeAll(context.Background())

	req := httptest.NewRequest(http.MethodGet, "/api/status.json", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status.json = %d, want 200", rec.Code)
	}
	var body struct {
		Monitors []struct {
			ID            string   `json:"id"`
			Up            bool     `json:"up"`
			Status        string   `json:"status"`
			Up24h         int      `json:"up_24h"`
			Pct           *float64 `json:"uptime_pct_24h"`
			LatencyP9524h int      `json:"latency_p95_24h"`
		} `json:"monitors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("status.json is not JSON: %v", err)
	}
	if len(body.Monitors) != 1 || body.Monitors[0].ID != m.ID {
		t.Fatalf("status.json monitors = %+v, want the seeded one", body.Monitors)
	}
	if !body.Monitors[0].Up || body.Monitors[0].Status != "operational" {
		t.Fatalf("expected monitor to have up=true and status=operational, got up=%v status=%q", body.Monitors[0].Up, body.Monitors[0].Status)
	}
	if body.Monitors[0].Up24h < 1 {
		t.Fatalf("up_24h = %d, want >= 1 after a probe", body.Monitors[0].Up24h)
	}
	if body.Monitors[0].Pct == nil || *body.Monitors[0].Pct != 100 {
		t.Fatalf("pct = %v, want 100", body.Monitors[0].Pct)
	}
	if body.Monitors[0].LatencyP9524h < 0 {
		t.Fatalf("latency_p95_24h = %d, want >= 0", body.Monitors[0].LatencyP9524h)
	}
}

func TestPruneFoldsAndDeletes(t *testing.T) {
	_, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "old", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}
	now := time.Now().Unix()
	// Seeded 10 days back, pruned with a 7-day retention: folded into the
	// rollup for that day, which is still inside a 30-day series window.
	old := now - 10*86400
	for i := 0; i < 3; i++ {
		if err := database.RecordCheck(db, m.ID, old+int64(i), true, 12, 200, ""); err != nil {
			t.Fatalf("seed check: %v", err)
		}
	}
	if err := database.RecordCheck(db, m.ID, now, true, 12, 200, ""); err != nil {
		t.Fatalf("seed check: %v", err)
	}
	if err := database.Prune(db, now, 7); err != nil {
		t.Fatalf("prune: %v", err)
	}
	series, err := database.DaySeries(db, m.ID, 30, now)
	if err != nil {
		t.Fatalf("series: %v", err)
	}
	total := 0
	for _, d := range series {
		total += d.Up + d.Down
	}
	// 3 folded + 1 live. Prune must neither lose samples nor double them.
	if total != 4 {
		t.Fatalf("series total after prune = %d, want 4", total)
	}
}

func TestStatusJSONDoesNotLeakTarget(t *testing.T) {
	r, _, db := testRouterDev(t)
	_, err := database.CreateMonitor(db, "secret-site", "http", "http://10.0.0.42:8080/private-health", 10)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/status.json", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status.json = %d, want 200", rec.Code)
	}

	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	monitorsList, ok := raw["monitors"].([]any)
	if !ok || len(monitorsList) == 0 {
		t.Fatalf("missing monitors array: %v", raw)
	}
	firstMon := monitorsList[0].(map[string]any)
	if _, hasTarget := firstMon["target"]; hasTarget {
		t.Fatalf("SECURITY VIOLATION: /api/status.json leaked monitor target: %v", firstMon["target"])
	}
	if strings.Contains(rec.Body.String(), "10.0.0.42") {
		t.Fatalf("SECURITY VIOLATION: /api/status.json body contains private IP: %s", rec.Body.String())
	}
}

func TestDaySeriesDaysOneIncludesTodayChecks(t *testing.T) {
	_, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "site", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	now := time.Now().Unix()
	// Check recorded earlier today (60s ago)
	if err := database.RecordCheck(db, m.ID, now-60, true, 20, 200, ""); err != nil {
		t.Fatalf("record check: %v", err)
	}

	series, err := database.DaySeries(db, m.ID, 1, now)
	if err != nil {
		t.Fatalf("DaySeries: %v", err)
	}
	if len(series) != 1 {
		t.Fatalf("expected 1 day point, got %d", len(series))
	}
	if series[0].Up != 1 {
		t.Fatalf("DaySeries days=1: expected Up=1 for check recorded earlier today, got %d", series[0].Up)
	}
}

func TestDaySeriesExactCountNoDoubleCounting(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	_, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "site", "http", upstream.URL, 10)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	p := services.NewProber(db, 30*time.Second, 2*time.Second, 3, 2, 90)
	p.SetAllowPrivateTargets(true)
	// Run exactly 2 probes
	p.ProbeAll(context.Background())
	p.ProbeAll(context.Background())

	series, err := database.DaySeries(db, m.ID, 1, time.Now().Unix())
	if err != nil {
		t.Fatalf("DaySeries: %v", err)
	}
	if len(series) != 1 {
		t.Fatalf("expected 1 day point, got %d", len(series))
	}
	// Exactly 2 checks were made, so Up must be exactly 2 (never 4 from double-counting)
	if series[0].Up != 2 {
		t.Fatalf("expected exactly Up=2 after 2 probes, got Up=%d (possible double counting)", series[0].Up)
	}
}

func TestSecurityHeadersPresent(t *testing.T) {
	r, _, _ := testRouterDev(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options: nosniff, got %q", rec.Header().Get("X-Content-Type-Options"))
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("expected X-Frame-Options: DENY, got %q", rec.Header().Get("X-Frame-Options"))
	}
	if rec.Header().Get("Referrer-Policy") != "strict-origin-when-cross-origin" {
		t.Fatalf("expected Referrer-Policy: strict-origin-when-cross-origin, got %q", rec.Header().Get("Referrer-Policy"))
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatalf("expected Content-Security-Policy with default-src 'self', got %q", rec.Header().Get("Content-Security-Policy"))
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "base-uri 'none'") {
		t.Fatalf("expected Content-Security-Policy with base-uri 'none', got %q", rec.Header().Get("Content-Security-Policy"))
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "form-action 'self'") {
		t.Fatalf("expected Content-Security-Policy with form-action 'self', got %q", rec.Header().Get("Content-Security-Policy"))
	}
	if rec.Header().Get("Cross-Origin-Opener-Policy") != "same-origin" {
		t.Fatalf("expected Cross-Origin-Opener-Policy: same-origin, got %q", rec.Header().Get("Cross-Origin-Opener-Policy"))
	}
	if rec.Header().Get("X-DNS-Prefetch-Control") != "off" {
		t.Fatalf("expected X-DNS-Prefetch-Control: off, got %q", rec.Header().Get("X-DNS-Prefetch-Control"))
	}
	if rec.Header().Get("Permissions-Policy") != "accelerometer=(), camera=(), geolocation=(), gyroscope=(), magnetometer=(), microphone=(), payment=(), usb=()" {
		t.Fatalf("expected Permissions-Policy header, got %q", rec.Header().Get("Permissions-Policy"))
	}
}

func TestIndexHTMLMetaRefresh(t *testing.T) {
	r, _, _ := testRouterDev(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("index status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-cache, no-store, must-revalidate" {
		t.Fatalf("expected Cache-Control: no-cache, no-store, must-revalidate, got %q", rec.Header().Get("Cache-Control"))
	}
	body := rec.Body.String()
	if !strings.Contains(body, `<meta http-equiv="refresh" content="60">`) {
		t.Fatalf("index HTML missing meta refresh tag: %s", body)
	}
	if !strings.Contains(body, `<meta name="description" content="Real-time status and availability of services">`) {
		t.Fatalf("index HTML missing meta description tag: %s", body)
	}
	if !strings.Contains(body, `<meta name="color-scheme" content="light dark">`) {
		t.Fatalf("index HTML missing meta color-scheme tag: %s", body)
	}
	if !strings.Contains(body, `:root{color-scheme:light dark;`) {
		t.Fatalf("index HTML missing :root color-scheme in CSS: %s", body)
	}
}

func TestIndexHTMLOperativoWithoutOpenIncident(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "web-app", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	now := time.Now().Unix()
	// Record 1 success and 1 failure in the last 24 hours.
	if err := database.RecordCheck(db, m.ID, now-300, true, 25, 200, ""); err != nil {
		t.Fatalf("record up check: %v", err)
	}
	if err := database.RecordCheck(db, m.ID, now-60, false, 500, 500, "internal error"); err != nil {
		t.Fatalf("record down check: %v", err)
	}

	// Without an open incident, status should be "operational" despite 1 past failure.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("index = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `<span aria-hidden="true">🟢</span> operational</td>`) {
		t.Fatalf("expected monitor without open incident to show 'operational' 🟢, got: %s", body)
	}
	if strings.Contains(body, `</span> incident</td>`) || strings.Contains(body, "🔴") {
		t.Fatalf("expected monitor without open incident NOT to show 'incident' 🔴, got: %s", body)
	}

	// Now open an incident for this monitor.
	if _, err := database.OpenIncident(db, m.ID, "Database unreachable", now); err != nil {
		t.Fatalf("open incident: %v", err)
	}

	// Now it must show "incident" and 🔴.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()
	if !strings.Contains(body, `<span aria-hidden="true">🔴</span> incident</td>`) {
		t.Fatalf("expected monitor with open incident to show 'incident' 🔴, got: %s", body)
	}
}

func TestIndexHTMLShowsActiveIncidentBanner(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "payment-gateway", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	// Open incident
	now := time.Now().Unix()
	inc, err := database.OpenIncident(db, m.ID, "Payment provider connection timeout", now)
	if err != nil {
		t.Fatalf("open incident: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("index status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `<div class="incidents" role="region" aria-label="Active incidents"><h2>Active incidents</h2>`) {
		t.Fatalf("expected accessible active incidents landmark section in index HTML, got: %s", body)
	}
	if !strings.Contains(body, "Payment provider connection timeout") {
		t.Fatalf("expected incident title in index HTML, got: %s", body)
	}
	if !strings.Contains(body, "payment-gateway") {
		t.Fatalf("expected monitor name in incident banner, got: %s", body)
	}

	// Add an incident update note
	if _, err := database.AddIncidentUpdate(db, inc.ID, "Failover in progress", now+120); err != nil {
		t.Fatalf("add update: %v", err)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()
	if !strings.Contains(body, "Failover in progress") {
		t.Fatalf("expected update note in index HTML, got: %s", body)
	}
	expectedTime := time.Unix(now+120, 0).UTC().Format("15:04 UTC")
	expectedTimeISO := time.Unix(now+120, 0).UTC().Format(time.RFC3339)
	if !strings.Contains(body, `<time datetime="`+expectedTimeISO+`">`+expectedTime+`</time>`) {
		t.Fatalf("expected update timestamp in <time> tag in index HTML, got: %s", body)
	}
}

func TestIndexHTMLRendersMinimalCSSAndAdminLink(t *testing.T) {
	r, _, _ := testRouterDev(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("index status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<style>") || !strings.Contains(body, "system-ui") {
		t.Fatalf("expected index HTML to contain minimal system-ui inline CSS, got: %s", body)
	}
	if !strings.Contains(body, `href="/admin" aria-label="Administration"`) {
		t.Fatalf("expected index HTML to contain admin footer link, got: %s", body)
	}
}

func TestUptimeWindowAll(t *testing.T) {
	_, _, db := testRouterDev(t)
	m1, err := database.CreateMonitor(db, "mon-1", "http", "https://one.example.com", 30)
	if err != nil {
		t.Fatalf("create m1: %v", err)
	}
	m2, err := database.CreateMonitor(db, "mon-2", "tcp", "127.0.0.1:8080", 30)
	if err != nil {
		t.Fatalf("create m2: %v", err)
	}
	m3, err := database.CreateMonitor(db, "mon-3", "http", "https://three.example.com", 30)
	if err != nil {
		t.Fatalf("create m3: %v", err)
	}

	now := time.Now().Unix()
	// Record checks for m1: 2 up, 1 down
	_ = database.RecordCheck(db, m1.ID, now-50, true, 10, 200, "")
	_ = database.RecordCheck(db, m1.ID, now-40, true, 20, 200, "")
	_ = database.RecordCheck(db, m1.ID, now-30, false, 50, 500, "err")

	// Record checks for m2: 3 up
	_ = database.RecordCheck(db, m2.ID, now-50, true, 5, 0, "")
	_ = database.RecordCheck(db, m2.ID, now-40, true, 15, 0, "")
	_ = database.RecordCheck(db, m2.ID, now-30, true, 25, 0, "")

	// m3 has no checks in window

	statsMap, err := database.UptimeWindowAll(db, now-86400, now)
	if err != nil {
		t.Fatalf("UptimeWindowAll: %v", err)
	}

	// Verify m1
	s1, ok := statsMap[m1.ID]
	if !ok {
		t.Fatalf("expected stats for m1")
	}
	if s1.Up != 2 || s1.Down != 1 {
		t.Fatalf("m1 expected up=2, down=1; got up=%d, down=%d", s1.Up, s1.Down)
	}
	if s1.P95 <= 0 {
		t.Fatalf("m1 expected positive p95, got %d", s1.P95)
	}

	// Verify m2
	s2, ok := statsMap[m2.ID]
	if !ok {
		t.Fatalf("expected stats for m2")
	}
	if s2.Up != 3 || s2.Down != 0 {
		t.Fatalf("m2 expected up=3, down=0; got up=%d, down=%d", s2.Up, s2.Down)
	}

	// Verify m3
	if _, ok := statsMap[m3.ID]; ok {
		t.Fatalf("expected no stats entry for m3 without checks")
	}

	// Compare with single UptimeWindow results
	singleUp, singleDown, singleP95, err := database.UptimeWindow(db, m1.ID, now-86400, now)
	if err != nil {
		t.Fatalf("single UptimeWindow: %v", err)
	}
	if singleUp != s1.Up || singleDown != s1.Down || singleP95 != s1.P95 {
		t.Fatalf("mismatch between single and batch: %d/%d/%d vs %d/%d/%d",
			singleUp, singleDown, singleP95, s1.Up, s1.Down, s1.P95)
	}
}

func TestBadgeDaysQueryParameter(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "badge-days-site", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	now := time.Now().Unix()
	_ = database.RecordCheck(db, m.ID, now-3600, true, 20, 200, "")

	for _, daysParam := range []string{"7", "30", "90", "0", "999"} {
		req := httptest.NewRequest(http.MethodGet, "/badge/"+m.ID+".svg?days="+daysParam, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("badge days=%s returned %d, want 200", daysParam, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
			t.Fatalf("badge days=%s content-type = %q, want image/svg+xml", daysParam, ct)
		}
		if !strings.Contains(rec.Body.String(), "<svg") || !strings.Contains(rec.Body.String(), "100.0%") {
			t.Fatalf("badge days=%s missing expected SVG body: %s", daysParam, rec.Body.String())
		}
	}
}

func TestIndexHTMLRendersConfiguredFooterLinks(t *testing.T) {
	cfg := config.Load()
	cfg.DevMode = true
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	cfg.AccountURL = "https://auth.example.com/account"
	cfg.EnrollURL = "https://auth.example.com/enroll"
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	r := handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `href="https://auth.example.com/account"`) {
		t.Fatalf("expected account link in footer: %s", body)
	}
	if !strings.Contains(body, `href="https://auth.example.com/enroll"`) {
		t.Fatalf("expected enroll link in footer: %s", body)
	}
	if !strings.Contains(body, `rel="noopener noreferrer"`) {
		t.Fatalf("expected rel=\"noopener noreferrer\" on external footer links: %s", body)
	}
}

func TestIndexHTMLTitleAlertsOnActiveIncidents(t *testing.T) {
	r, _, db := testRouterDev(t)

	// Case 1: No incidents -> clean title
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<title>StatusDrop</title>") {
		t.Fatalf("expected title <title>StatusDrop</title>, got: %s", body)
	}
	if strings.Contains(body, "🔴 Active incident") {
		t.Fatalf("unexpected incident alert in title when no incidents: %s", body)
	}

	// Case 2: Open incident -> title contains alert indicator
	m, err := database.CreateMonitor(db, "prod-api", "http", "https://api.example.com", 10)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}
	inc, err := database.OpenIncident(db, m.ID, "Outage", time.Now().Unix())
	if err != nil {
		t.Fatalf("open incident: %v", err)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()
	if !strings.Contains(body, "<title>🔴 Active incident — StatusDrop</title>") {
		t.Fatalf("expected alert title with active incident, got: %s", body)
	}

	// Case 3: Incident resolved -> title returns to normal
	if _, err := database.CloseIncident(db, inc.ID, time.Now().Unix()); err != nil {
		t.Fatalf("close incident: %v", err)
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()
	if !strings.Contains(body, "<title>StatusDrop</title>") {
		t.Fatalf("expected restored clean title after resolve, got: %s", body)
	}
	if strings.Contains(body, "🔴 Active incident") {
		t.Fatalf("unexpected alert in title after resolve: %s", body)
	}
}

func TestIndexHTMLCustomTitle(t *testing.T) {
	cfg := config.Load()
	cfg.DevMode = true
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	cfg.Title = "Acme Infra Status"
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	r := handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<title>Acme Infra Status</title>") {
		t.Fatalf("expected custom title in <title>, got: %s", body)
	}
	if !strings.Contains(body, `<h1 class="brand">Acme Infra Status</h1>`) {
		t.Fatalf("expected custom title in <h1>, got: %s", body)
	}

	// With active incident and custom title
	m, err := database.CreateMonitor(db, "db-node", "tcp", "10.0.0.1:5432", 10)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}
	if _, err := database.OpenIncident(db, m.ID, "Database Down", time.Now().Unix()); err != nil {
		t.Fatalf("open incident: %v", err)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()
	if !strings.Contains(body, "<title>🔴 Active incident — Acme Infra Status</title>") {
		t.Fatalf("expected custom alert title, got: %s", body)
	}
}

func TestParseDaysQueryBounds(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "edge", "http", "https://edge.example.com", 10)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}

	type testCase struct {
		query    string
		wantDays int
	}
	cases := []testCase{
		{query: "?days=0", wantDays: 1},        // Clamped to min 1
		{query: "?days=-10", wantDays: 1},      // Clamped to min 1
		{query: "?days=100", wantDays: 90},     // Clamped to max 90
		{query: "?days=1000", wantDays: 90},    // Clamped to max 90
		{query: "?days=invalid", wantDays: 30}, // Default 30
		{query: "?days=15", wantDays: 15},      // Exact 15
		{query: "", wantDays: 30},              // Omitted default 30
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/monitors/"+m.ID+"/uptime"+tc.query, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("uptime %s returned %d, want 200", tc.query, rec.Code)
		}
		var body struct {
			Days []any `json:"days"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal uptime JSON for %s: %v", tc.query, err)
		}
		if len(body.Days) != tc.wantDays {
			t.Fatalf("query %s returned %d days, want %d", tc.query, len(body.Days), tc.wantDays)
		}
	}
}

func TestIndexHTMLDynamicFaviconAndTableA11y(t *testing.T) {
	r, _, db := testRouterDev(t)

	// An empty board is unknown, not healthy.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	greenFav := "font-size='90'>🟢</text></svg>"
	redFav := "font-size='90'>🔴</text></svg>"
	if !strings.Contains(body, "⚪</text></svg>") || strings.Contains(body, greenFav) {
		t.Fatalf("expected neutral favicon without data")
	}
	if !strings.Contains(body, "data:image/svg+xml;charset=utf-8") {
		t.Fatalf("expected explicit charset=utf-8 in favicon SVG data-URI: %s", body)
	}
	if strings.Contains(body, redFav) {
		t.Fatalf("unexpected alert red favicon in / when no incidents: %s", body)
	}

	// Create monitor and verify WCAG 2.1 AA th scope="col"
	m, err := database.CreateMonitor(db, "app-gw", "http", "https://app.example.com", 10)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()
	if !strings.Contains(body, `<div class="table-wrap" role="region" aria-label="Monitored services" tabindex="0">`) {
		t.Fatalf("expected accessible scrollable table region with role and aria-label: %s", body)
	}
	if !strings.Contains(body, `.table-wrap:focus-visible{outline:2px solid var(--accent);outline-offset:2px;border-radius:4px}`) {
		t.Fatalf("expected focus-visible outline in css for table-wrap: %s", body)
	}
	if !strings.Contains(body, `<th scope="col">Service</th>`) {
		t.Fatalf("expected <th scope=\"col\">Service</th> in table header: %s", body)
	}
	if !strings.Contains(body, `<th scope="col">Status</th>`) {
		t.Fatalf("expected <th scope=\"col\">Status</th> in table header: %s", body)
	}
	if !strings.Contains(body, `<th scope="col">Uptime 24h</th>`) {
		t.Fatalf("expected <th scope=\"col\">Uptime 24h</th> in table header: %s", body)
	}
	if !strings.Contains(body, `<th scope="col">p95</th>`) {
		t.Fatalf("expected <th scope=\"col\">p95</th> in table header: %s", body)
	}
	if !strings.Contains(body, `<th scope="row">app-gw</th>`) {
		t.Fatalf("expected <th scope=\"row\">app-gw</th> in table row: %s", body)
	}
	if !strings.Contains(body, `<td><span aria-hidden="true">⚪</span> no data</td>`) {
		t.Fatalf("expected emoji wrapped in aria-hidden span in status cell: %s", body)
	}
	if !strings.Contains(body, `tbody th{font-weight:600`) {
		t.Fatalf("expected tbody th styling in css: %s", body)
	}
	// Footer text is --text-2: #555 on #fff (7.5:1) and #aaa on #121212 (8.4:1).
	if !strings.Contains(body, `.ftr{margin-top:2.5rem;padding-top:1rem;border-top:1px solid var(--line);font-size:.8rem;color:var(--text-2)}`) {
		t.Fatalf("expected the footer to use the --text-2 token: %s", body)
	}
	if !strings.Contains(body, `--text-2:#555;`) || !strings.Contains(body, `--text-2:#aaa;`) {
		t.Fatalf("expected WCAG AA compliant --text-2 in light (#555) and dark (#aaa) mode: %s", body)
	}

	// Open incident -> switches to red favicon
	inc, err := database.OpenIncident(db, m.ID, "Gateway Down", time.Now().Unix())
	if err != nil {
		t.Fatalf("open incident: %v", err)
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()
	if !strings.Contains(body, redFav) {
		t.Fatalf("expected alert red favicon during active incident: %s", body)
	}
	if strings.Contains(body, greenFav) {
		t.Fatalf("unexpected green favicon during active incident: %s", body)
	}

	// A successful check and no open incident restore the green icon.
	if err := database.RecordCheck(db, m.ID, time.Now().Unix(), true, 15, 200, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := database.CloseIncident(db, inc.ID, time.Now().Unix()); err != nil {
		t.Fatalf("close incident: %v", err)
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()
	if !strings.Contains(body, greenFav) {
		t.Fatalf("expected green favicon restored after incident close: %s", body)
	}
}

func TestRobotsTXTDirectives(t *testing.T) {
	r, _, _ := testRouterDev(t)
	req := httptest.NewRequest(http.MethodGet, "/robots.txt", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /robots.txt = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/plain") {
		t.Fatalf("robots.txt Content-Type = %q, want text/plain", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age=86400") {
		t.Fatalf("robots.txt Cache-Control = %q, want max-age=86400", cc)
	}
	body := rec.Body.String()
	for _, expected := range []string{
		"User-agent: *",
		"Allow: /",
		"Disallow: /admin/",
		"Disallow: /auth/",
		"Disallow: /api/auth/",
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("robots.txt missing %q in body:\n%s", expected, body)
		}
	}
}

func TestSQLiteCoveringIndexesPlan(t *testing.T) {
	_, _, db := testRouterDev(t)

	// Test 1: UptimeWindowAll query plan uses COVERING INDEX idx_check_ts_covering
	row := db.QueryRow(`EXPLAIN QUERY PLAN SELECT monitor_id, ok, latency_ms FROM check_ WHERE ts >= ? AND ts <= ?`, 100, 200)
	var id, parent, notused int
	var detail string
	if err := row.Scan(&id, &parent, &notused, &detail); err != nil {
		t.Fatalf("explain query plan for UptimeWindowAll failed: %v", err)
	}
	if !strings.Contains(detail, "COVERING INDEX") || !strings.Contains(detail, "idx_check_ts_covering") {
		t.Fatalf("expected COVERING INDEX idx_check_ts_covering, got plan detail: %q", detail)
	}

	// Test 2: DaySeries query plan uses COVERING INDEX idx_check_monitor_ts_covering
	row = db.QueryRow(`EXPLAIN QUERY PLAN SELECT date(ts, 'unixepoch') AS d,
		SUM(CASE WHEN ok = 1 THEN 1 ELSE 0 END),
		SUM(CASE WHEN ok = 0 THEN 1 ELSE 0 END)
		FROM check_ WHERE monitor_id = ? AND ts >= ? GROUP BY d`, "m-id", 100)
	if err := row.Scan(&id, &parent, &notused, &detail); err != nil {
		t.Fatalf("explain query plan for DaySeries failed: %v", err)
	}
	if !strings.Contains(detail, "COVERING INDEX") || !strings.Contains(detail, "idx_check_monitor_ts_covering") {
		t.Fatalf("expected COVERING INDEX idx_check_monitor_ts_covering, got plan detail: %q", detail)
	}
	// Test 3: ListMonitors query plan uses idx_monitor_created_at to avoid temporary B-tree sorting
	row = db.QueryRow(`EXPLAIN QUERY PLAN SELECT id, name, kind, target, interval_s, active, created_at FROM monitor ORDER BY created_at ASC`)
	if err := row.Scan(&id, &parent, &notused, &detail); err != nil {
		t.Fatalf("explain query plan for ListMonitors failed: %v", err)
	}
	if !strings.Contains(detail, "idx_monitor_created_at") {
		t.Fatalf("expected plan to use idx_monitor_created_at, got plan detail: %q", detail)
	}
	if strings.Contains(detail, "USE TEMP B-TREE") {
		t.Fatalf("expected plan without USE TEMP B-TREE, got plan detail: %q", detail)
	}
}

func TestIndexHTMLSemanticTimeAndThemeColor(t *testing.T) {
	r, _, db := testRouterDev(t)

	// Verify theme-color meta tags
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `<meta name="theme-color" content="#ffffff" media="(prefers-color-scheme: light)">`) {
		t.Fatalf("missing light theme-color meta tag in body: %s", body)
	}
	if !strings.Contains(body, `<meta name="theme-color" content="#121212" media="(prefers-color-scheme: dark)">`) {
		t.Fatalf("missing dark theme-color meta tag in body: %s", body)
	}
	if !strings.Contains(body, "font-variant-numeric:tabular-nums") {
		t.Fatalf("missing font-variant-numeric:tabular-nums in CSS: %s", body)
	}
	if !strings.Contains(body, ".ftr a:focus-visible") {
		t.Fatalf("missing .ftr a:focus-visible in CSS: %s", body)
	}
	if !strings.Contains(body, ".table-wrap:focus-visible{outline:2px solid var(--accent);outline-offset:2px;border-radius:4px}") {
		t.Fatalf("missing .table-wrap:focus-visible with border-radius:4px in CSS: %s", body)
	}

	// Create a monitor and an open incident
	m, err := database.CreateMonitor(db, "api-srv", "http", "https://api.example.com", 10)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}
	now := time.Now().Unix()
	inc, err := database.OpenIncident(db, m.ID, "Service Unavailable", now)
	if err != nil {
		t.Fatalf("open incident: %v", err)
	}

	// Add an update note to the incident
	noteTime := now + 120
	_, err = database.AddIncidentUpdate(db, inc.ID, "Investigating upstream connectivity", noteTime)
	if err != nil {
		t.Fatalf("add incident update: %v", err)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	body = rec.Body.String()

	expectedTimeTag := time.Unix(now, 0).UTC().Format(time.RFC3339)
	if !strings.Contains(body, `<time datetime="`+expectedTimeTag+`">`) {
		t.Fatalf("expected semantic <time datetime=%q> for opened incident in body, got: %s", expectedTimeTag, body)
	}

	expectedNoteTimeTag := time.Unix(noteTime, 0).UTC().Format(time.RFC3339)
	if !strings.Contains(body, `<time datetime="`+expectedNoteTimeTag+`">`) {
		t.Fatalf("expected semantic <time datetime=%q> for incident update note in body, got: %s", expectedNoteTimeTag, body)
	}
	if !strings.Contains(body, "Investigating upstream connectivity") {
		t.Fatalf("expected update message in body, got: %s", body)
	}
}

func TestStatusJSONNoDataMonitorAndCacheInvalidation(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "fresh-mon", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/status.json", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status.json = %d, want 200", rec.Code)
	}
	var body struct {
		Monitors []struct {
			ID     string `json:"id"`
			Up     bool   `json:"up"`
			Status string `json:"status"`
			Up24h  int    `json:"up_24h"`
		} `json:"monitors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(body.Monitors) != 1 || body.Monitors[0].Up || body.Monitors[0].Status != "no_data" {
		t.Fatalf("expected unprobed monitor to have up=false, status=no_data; got %+v", body.Monitors)
	}

	// Recording a check bumps CheckVersion and immediately invalidates the 5s uptime cache.
	if err := database.RecordCheck(db, m.ID, time.Now().Unix(), true, 15, 200, ""); err != nil {
		t.Fatalf("record check: %v", err)
	}
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/status.json", nil))
	if err := json.Unmarshal(rec2.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal 2: %v", err)
	}
	if !body.Monitors[0].Up || body.Monitors[0].Status != "operational" || body.Monitors[0].Up24h != 1 {
		t.Fatalf("expected cache invalidation to reflect new check immediately; got %+v", body.Monitors[0])
	}
}

func TestPrivateMonitorsHiddenFromPublicEndpoints(t *testing.T) {
	r, _, db := testRouterDev(t)
	pubMon, err := database.CreateMonitorWithVisibility(db, "Public Web", "http", "https://status.example.com", 30, 1)
	if err != nil {
		t.Fatalf("create public monitor: %v", err)
	}
	privMon, err := database.CreateMonitorWithVisibility(db, "Internal Postgres", "tcp", "10.0.0.5:5432", 30, 0)
	if err != nil {
		t.Fatalf("create private monitor: %v", err)
	}
	now := time.Now().Unix()
	_ = database.RecordCheck(db, pubMon.ID, now, true, 12, 200, "")
	_ = database.RecordCheck(db, privMon.ID, now, false, 15, 0, "connection refused")
	_, _ = database.CreateIncidentStrict(db, privMon.ID, "Internal DB Down", now)

	// 1. HTML / only exposes Public Web, never Internal Postgres or its incident
	idxRec := httptest.NewRecorder()
	r.ServeHTTP(idxRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if idxRec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", idxRec.Code)
	}
	idxBody := idxRec.Body.String()
	if !strings.Contains(idxBody, "Public Web") {
		t.Fatalf("expected Public Web on /")
	}
	if strings.Contains(idxBody, "Internal Postgres") || strings.Contains(idxBody, "Internal DB Down") {
		t.Fatalf("private monitor or incident leaked on /: %s", idxBody)
	}

	// 2. /api/status.json only lists Public Web
	jsonRec := httptest.NewRecorder()
	r.ServeHTTP(jsonRec, httptest.NewRequest(http.MethodGet, "/api/status.json", nil))
	if jsonRec.Code != http.StatusOK {
		t.Fatalf("GET /api/status.json = %d, want 200", jsonRec.Code)
	}
	if strings.Contains(jsonRec.Body.String(), privMon.ID) || strings.Contains(jsonRec.Body.String(), "Internal Postgres") || strings.Contains(jsonRec.Body.String(), "Internal DB Down") {
		t.Fatalf("private monitor leaked in /api/status.json: %s", jsonRec.Body.String())
	}

	// 3. /badge/{id}.svg and /api/monitors/{id}/uptime return 404 for private monitors
	for _, ep := range []string{"/badge/" + privMon.ID + ".svg", "/api/monitors/" + privMon.ID + "/uptime"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ep, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s for private monitor = %d, want 404", ep, rec.Code)
		}
	}
}

func TestCoverageGapPreservesMeasurements(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "Coverage", "http", "https://coverage.example/", 60)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	for i, stamp := range []int64{now - 200, now} {
		if err := database.RecordCheck(db, m.ID, stamp, true, 32, 200, ""); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status.json", nil))
		var body struct {
			Monitors []struct {
				Status string
				Up     bool
				Up24   int `json:"up_24h"`
				Down24 int `json:"down_24h"`
			}
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Monitors) != 1 {
			t.Fatal(err, rec.Code)
		}
		got := body.Monitors[0]
		if i == 0 {
			for lang, label := range map[string]string{
				"es": "Sin datos recientes", "en": "No recent data", "fr": "Aucune donnée récente", "de": "Keine aktuellen Daten",
			} {
				page := getBody(t, r, "/?lang="+lang, nil)
				if !strings.Contains(page, label) || strings.Contains(page, m.Target) {
					t.Fatalf("incorrect fallback for %s", lang)
				}
			}
		}
		if got.Status != []string{"no_data", "operational"}[i] || got.Up != (i == 1) || got.Up24 != i+1 || got.Down24 != 0 {
			t.Fatalf("coverage %d: %+v", i, got)
		}
	}
}
