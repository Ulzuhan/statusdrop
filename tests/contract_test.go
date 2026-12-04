package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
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

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	cfg := config.Load()
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db))
}

func TestHealthz(t *testing.T) {
	r := testRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz = %d, want 200", rec.Code)
	}
}

func TestHealthzDatabaseUnavailable(t *testing.T) {
	cfg := config.Load()
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	r := handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db))
	// Close database to simulate failure
	_ = db.Close()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("healthz with closed db = %d, want 503", rec.Code)
	}
}

func TestStatusJSONShape(t *testing.T) {
	r := testRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/status.json", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status.json = %d, want 200", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("status.json is not JSON: %v", err)
	}
	if _, ok := body["monitors"]; !ok {
		t.Fatalf("status.json missing monitors key: %v", body)
	}
}

func TestAPIResponsesAreNoStore(t *testing.T) {
	r := testRouter(t)
	// /healthz carries no content worth caching and must never be stored.
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", rec.Header().Get("Cache-Control"))
	}
	// /api/status.json is public and explicitly cacheable for 15s
	// (CONTRATOS.md); the handler header must say so.
	req = httptest.NewRequest(http.MethodGet, "/api/status.json", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=15" {
		t.Fatalf("status.json Cache-Control = %q, want public, max-age=15", got)
	}
}

func TestHealthzHeadMethod(t *testing.T) {
	r := testRouter(t)
	req := httptest.NewRequest(http.MethodHead, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("HEAD /healthz = %d, want 200", rec.Code)
	}
}

func TestPublicCORSHeaders(t *testing.T) {
	r := testRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/status.json", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status.json = %d, want 200", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected Access-Control-Allow-Origin: *, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if rec.Header().Get("Access-Control-Allow-Methods") != "GET, HEAD, OPTIONS" {
		t.Fatalf("expected Access-Control-Allow-Methods: GET, HEAD, OPTIONS, got %q", rec.Header().Get("Access-Control-Allow-Methods"))
	}
	if rec.Header().Get("Cross-Origin-Resource-Policy") != "cross-origin" {
		t.Fatalf("expected Cross-Origin-Resource-Policy: cross-origin, got %q", rec.Header().Get("Cross-Origin-Resource-Policy"))
	}
}

func TestOptionsCORSPreflight(t *testing.T) {
	r := testRouter(t)
	endpoints := []string{
		"/api/status.json",
		"/badge/test-id.svg",
		"/api/monitors/test-id/uptime",
	}
	for _, ep := range endpoints {
		req := httptest.NewRequest(http.MethodOptions, ep, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("OPTIONS %s = %d, want 204", ep, rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Fatalf("OPTIONS %s missing Access-Control-Allow-Origin: *", ep)
		}
		if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "OPTIONS") {
			t.Fatalf("OPTIONS %s missing OPTIONS in Access-Control-Allow-Methods: %q", ep, rec.Header().Get("Access-Control-Allow-Methods"))
		}
		if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "HEAD") {
			t.Fatalf("OPTIONS %s missing HEAD in Access-Control-Allow-Methods: %q", ep, rec.Header().Get("Access-Control-Allow-Methods"))
		}
		if rec.Header().Get("Access-Control-Max-Age") == "" {
			t.Fatalf("OPTIONS %s missing Access-Control-Max-Age header", ep)
		}
		if rec.Header().Get("Cross-Origin-Resource-Policy") != "cross-origin" {
			t.Fatalf("OPTIONS %s missing Cross-Origin-Resource-Policy: cross-origin", ep)
		}
	}
}

func TestRecordCheckDefensiveLatencyClamping(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	m, err := database.CreateMonitor(db, "Service A", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}

	// Insert negative latency (e.g. clock skew / NTP anomaly)
	now := int64(1700000000)
	if err := database.RecordCheck(db, m.ID, now, true, -150, 200, ""); err != nil {
		t.Fatalf("record negative latency: %v", err)
	}
	if err := database.RecordCheck(db, m.ID, now+10, true, 42, 200, ""); err != nil {
		t.Fatalf("record positive latency: %v", err)
	}

	var clampedLatency, normalLatency int
	if err := db.QueryRow(`SELECT latency_ms FROM check_ WHERE ts = ?`, now).Scan(&clampedLatency); err != nil {
		t.Fatalf("query clamped latency: %v", err)
	}
	if clampedLatency != 0 {
		t.Fatalf("expected negative latency -150 to be clamped to 0, got %d", clampedLatency)
	}

	if err := db.QueryRow(`SELECT latency_ms FROM check_ WHERE ts = ?`, now+10).Scan(&normalLatency); err != nil {
		t.Fatalf("query normal latency: %v", err)
	}
	if normalLatency != 42 {
		t.Fatalf("expected normal latency 42 to remain 42, got %d", normalLatency)
	}
}

func TestCreateIncidentStrictFallbackTitle(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	m, err := database.CreateMonitor(db, "Service B", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}

	inc, err := database.CreateIncidentStrict(db, m.ID, "   ", 1700000000)
	if err != nil {
		t.Fatalf("create incident strict: %v", err)
	}
	if inc.Title != "Monitor con fallos" {
		t.Fatalf("expected title 'Monitor con fallos', got %q", inc.Title)
	}
}

func TestMigrateTransactionalAtomicity(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	// Calling Migrate() idempotently must succeed within transaction
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate() failed: %v", err)
	}

	// Verify all schema tables exist
	var count int
	err = db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('oidc_sessions', 'monitor', 'check_', 'incident', 'day_rollup')`).Scan(&count)
	if err != nil {
		t.Fatalf("count tables: %v", err)
	}
	if count != 5 {
		t.Fatalf("expected 5 core tables after transactional migrate, got %d", count)
	}
}

func TestPublicEndpointsHeadMethod(t *testing.T) {
	cfg := config.Load()
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	m, err := database.CreateMonitor(db, "Mon 1", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}
	r := handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db))

	endpoints := []struct {
		path        string
		contentType string
	}{
		{"/healthz", "application/json"},
		{"/robots.txt", "text/plain; charset=utf-8"},
		{"/", "text/html; charset=utf-8"},
		{"/api/status.json", "application/json"},
		{"/badge/" + m.ID + ".svg", "image/svg+xml"},
		{"/api/monitors/" + m.ID + "/uptime", "application/json"},
	}

	for _, ep := range endpoints {
		req := httptest.NewRequest(http.MethodHead, ep.path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("HEAD %s = %d, want 200", ep.path, rec.Code)
		}
		if len(rec.Body.Bytes()) != 0 {
			t.Fatalf("HEAD %s returned non-empty body (%d bytes)", ep.path, len(rec.Body.Bytes()))
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, ep.contentType) {
			t.Fatalf("HEAD %s Content-Type = %q, want %q", ep.path, ct, ep.contentType)
		}
	}
}

func TestDatabaseDirectoryPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "secure_sub", "db_folder")
	dbPath := filepath.Join(dir, "test.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat db directory: %v", err)
	}
	perm := info.Mode().Perm()
	if perm != 0700 {
		t.Fatalf("expected db directory permissions 0700, got %#o", perm)
	}
}

func TestCloseIdleTransport(t *testing.T) {
	// Must run without panic or deadlock
	services.CloseIdleTransport()
}

func TestClearSessionCookieIncludesPastExpires(t *testing.T) {
	cfg := config.Load()
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	svc := auth.NewAuthService(cfg, db)
	rec := httptest.NewRecorder()
	svc.ClearSessionCookie(rec)

	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected cookies to be cleared, got none")
	}
	for _, c := range cookies {
		if c.MaxAge != -1 {
			t.Fatalf("cookie %s MaxAge = %d, want -1", c.Name, c.MaxAge)
		}
		if c.Expires.After(time.Unix(10, 0)) {
			t.Fatalf("cookie %s Expires = %v, want past date near unix epoch", c.Name, c.Expires)
		}
	}
}

func TestProbeDefensiveLatencyClamping(t *testing.T) {
	res := services.Probe("http", "http://127.0.0.1:65534/nonexistent", 500*time.Millisecond)
	if res.LatencyMS < 0 {
		t.Fatalf("expected non-negative latency, got %d", res.LatencyMS)
	}

	tcpRes := services.Probe("tcp", "127.0.0.1:65534", 500*time.Millisecond)
	if tcpRes.LatencyMS < 0 {
		t.Fatalf("expected non-negative tcp latency, got %d", tcpRes.LatencyMS)
	}
}

func TestRecordCheckDefensiveCodeClamping(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	m, err := database.CreateMonitor(db, "Service C", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}

	// Negative code -> clamped to 0
	now := int64(1700000000)
	if err := database.RecordCheck(db, m.ID, now, false, 50, -5, "negative"); err != nil {
		t.Fatalf("record negative code: %v", err)
	}
	// Excessively high code -> clamped to 0
	if err := database.RecordCheck(db, m.ID, now+1, false, 50, 1000, "out of range"); err != nil {
		t.Fatalf("record excessive code: %v", err)
	}
	// Normal 200 code -> unchanged
	if err := database.RecordCheck(db, m.ID, now+2, true, 20, 200, ""); err != nil {
		t.Fatalf("record normal code: %v", err)
	}

	var codeNeg, codeHigh, codeOK int
	if err := db.QueryRow(`SELECT code FROM check_ WHERE ts = ?`, now).Scan(&codeNeg); err != nil {
		t.Fatalf("query codeNeg: %v", err)
	}
	if codeNeg != 0 {
		t.Fatalf("expected negative code -5 to be clamped to 0, got %d", codeNeg)
	}

	if err := db.QueryRow(`SELECT code FROM check_ WHERE ts = ?`, now+1).Scan(&codeHigh); err != nil {
		t.Fatalf("query codeHigh: %v", err)
	}
	if codeHigh != 0 {
		t.Fatalf("expected excessive code 1000 to be clamped to 0, got %d", codeHigh)
	}

	if err := db.QueryRow(`SELECT code FROM check_ WHERE ts = ?`, now+2).Scan(&codeOK); err != nil {
		t.Fatalf("query codeOK: %v", err)
	}
	if codeOK != 200 {
		t.Fatalf("expected normal code 200 to remain 200, got %d", codeOK)
	}
}

func TestStrictTransportSecurityHeaderDevModeFalseVsTrue(t *testing.T) {
	// 1. DevMode = false (Production): Strict-Transport-Security MUST be present
	cfgProd := config.Load()
	cfgProd.DevMode = false
	cfgProd.DBPath = filepath.Join(t.TempDir(), "prod.db")
	dbProd, err := database.Open(cfgProd.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer dbProd.Close()
	rProd := handlers.NewRouter(cfgProd, dbProd, auth.NewAuthService(cfgProd, dbProd))

	reqProd := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recProd := httptest.NewRecorder()
	rProd.ServeHTTP(recProd, reqProd)

	hsts := recProd.Header().Get("Strict-Transport-Security")
	if hsts != "max-age=31536000; includeSubDomains" {
		t.Fatalf("expected HSTS header 'max-age=31536000; includeSubDomains' in prod mode, got %q", hsts)
	}

	// 2. DevMode = true: Strict-Transport-Security MUST NOT be present
	cfgDev := config.Load()
	cfgDev.DevMode = true
	cfgDev.DBPath = filepath.Join(t.TempDir(), "dev.db")
	dbDev, err := database.Open(cfgDev.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer dbDev.Close()
	rDev := handlers.NewRouter(cfgDev, dbDev, auth.NewAuthService(cfgDev, dbDev))

	reqDev := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recDev := httptest.NewRecorder()
	rDev.ServeHTTP(recDev, reqDev)

	if hstsDev := recDev.Header().Get("Strict-Transport-Security"); hstsDev != "" {
		t.Fatalf("expected NO HSTS header in dev mode, got %q", hstsDev)
	}
}
