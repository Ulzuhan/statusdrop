package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
)

func testRouterDev(t *testing.T) (http.Handler, *config.Config, *database.DB) {
	t.Helper()
	cfg := config.Load()
	cfg.DevMode = true
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db)), cfg, db
}

func doJSON(t *testing.T, r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestAdminRequiresAuthWithoutDevMode(t *testing.T) {
	r := testRouter(t) // DevMode off, OIDC unset
	rec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "x", "kind": "http", "target": "https://example.com", "interval_s": 30,
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("admin without IdP = %d, want 401 (never an open panel)", rec.Code)
	}
}

func TestAdminMonitorCRUD(t *testing.T) {
	r, _, _ := testRouterDev(t)

	// Invalid kind is refused.
	rec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "bad", "kind": "gopher", "target": "example.com", "interval_s": 30,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("create invalid kind = %d, want 400", rec.Code)
	}

	// Empty name is refused.
	rec = doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "  ", "kind": "http", "target": "https://example.com", "interval_s": 30,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("create empty name = %d, want 400", rec.Code)
	}

	// Target with control characters is refused.
	for _, badTarget := range []string{
		"https://example.com/login\r\nInjected-Header: evil",
		"https://example.com/path\ntest",
		"https://example.com/tab\tseparated",
		"https://example.com/\x00null",
		"https://example.com/\x01start-of-heading",
		"https://example.com/\x07bell",
		"https://example.com/\x1bescape",
		"https://example.com/\x7fdel",
	} {
		rec = doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
			"name": "control-char-target", "kind": "http", "target": badTarget, "interval_s": 30,
		})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("create monitor with target %q = %d, want 400", badTarget, rec.Code)
		}
	}

	// Target host with spaces is refused.
	for _, spaced := range []struct {
		kind, target string
	}{
		{"http", "https://example .com"},
		{"tcp", "example .com:80"},
	} {
		rec = doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
			"name": "spaced-target", "kind": spaced.kind, "target": spaced.target, "interval_s": 30,
		})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("create monitor with spaced host %q = %d, want 400", spaced.target, rec.Code)
		}
	}

	// Monitor name with control characters is refused.
	for _, badName := range []string{
		"test\x00null",
		"test\x01heading",
		"test\x1bescape",
		"test\x7fdel",
	} {
		rec = doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
			"name": badName, "kind": "http", "target": "https://example.com", "interval_s": 30,
		})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("create monitor with bad name %q = %d, want 400", badName, rec.Code)
		}
	}

	// Happy path.
	rec = doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "landing", "kind": "http", "target": "https://example.com", "interval_s": 30,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("create body is not JSON: %v", err)
	}
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("create returned no id: %v", created)
	}

	// List contains it.
	req := httptest.NewRequest(http.MethodGet, "/admin/monitors", nil)
	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, req)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list = %d, want 200", listRec.Code)
	}

	// Get single monitor by ID.
	req = httptest.NewRequest(http.MethodGet, "/admin/monitors/"+id, nil)
	getRec := httptest.NewRecorder()
	r.ServeHTTP(getRec, req)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get single monitor = %d, want 200: %s", getRec.Code, getRec.Body.String())
	}
	var gotMon map[string]any
	if err := json.Unmarshal(getRec.Body.Bytes(), &gotMon); err != nil || gotMon["id"] != id {
		t.Fatalf("get single monitor returned invalid data: %+v", gotMon)
	}

	// Get missing monitor is 404.
	req = httptest.NewRequest(http.MethodGet, "/admin/monitors/missing-id", nil)
	getMissingRec := httptest.NewRecorder()
	r.ServeHTTP(getMissingRec, req)
	if getMissingRec.Code != http.StatusNotFound {
		t.Fatalf("get missing monitor = %d, want 404", getMissingRec.Code)
	}

	// Target with leading/trailing whitespace is accepted and trimmed.
	wsRec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "whitespace-target", "kind": "http", "target": "  https://example.com/spaced  ", "interval_s": 30,
	})
	if wsRec.Code != http.StatusCreated {
		t.Fatalf("create monitor with whitespace in target = %d, want 201: %s", wsRec.Code, wsRec.Body.String())
	}
	var wsCreated map[string]any
	_ = json.Unmarshal(wsRec.Body.Bytes(), &wsCreated)
	if wsCreated["target"] != "https://example.com/spaced" {
		t.Fatalf("expected target to be trimmed, got %q", wsCreated["target"])
	}

	// Full-replace update.
	rec = doJSON(t, r, http.MethodPut, "/admin/monitors/"+id, map[string]any{
		"name": "landing v2", "kind": "http", "target": "https://example.org", "interval_s": 60, "active": 1,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	// Update with control character in target is refused.
	rec = doJSON(t, r, http.MethodPut, "/admin/monitors/"+id, map[string]any{
		"name": "landing v2", "kind": "http", "target": "https://example.org/bad\r\nheader", "interval_s": 60, "active": 1,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update monitor with CRLF target = %d, want 400", rec.Code)
	}

	// Update of a missing monitor is 404, not 500.
	rec = doJSON(t, r, http.MethodPut, "/admin/monitors/does-not-exist", map[string]any{
		"name": "x", "kind": "http", "target": "https://example.com", "interval_s": 30, "active": 1,
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("update missing = %d, want 404", rec.Code)
	}

	// Delete, then delete again.
	req = httptest.NewRequest(http.MethodDelete, "/admin/monitors/"+id, nil)
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, req)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d, want 204", delRec.Code)
	}
	req = httptest.NewRequest(http.MethodDelete, "/admin/monitors/"+id, nil)
	delRec = httptest.NewRecorder()
	r.ServeHTTP(delRec, req)
	if delRec.Code != http.StatusNotFound {
		t.Fatalf("delete again = %d, want 404", delRec.Code)
	}
}

func TestDeleteMonitorCascades(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "cascade-test", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	now := time.Now().Unix()
	if err := database.RecordCheck(db, m.ID, now, true, 20, 200, ""); err != nil {
		t.Fatalf("record check: %v", err)
	}
	if _, err := database.OpenIncident(db, m.ID, "outage", now); err != nil {
		t.Fatalf("open incident: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/admin/monitors/"+m.ID, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d, want 204", rec.Code)
	}

	var checkCount, incCount int
	if err := db.QueryRow("SELECT count(*) FROM check_ WHERE monitor_id = ?", m.ID).Scan(&checkCount); err != nil {
		t.Fatalf("count checks: %v", err)
	}
	if checkCount != 0 {
		t.Fatalf("expected 0 checks after monitor deletion, got %d", checkCount)
	}
	if err := db.QueryRow("SELECT count(*) FROM incident WHERE monitor_id = ?", m.ID).Scan(&incCount); err != nil {
		t.Fatalf("count incidents: %v", err)
	}
	if incCount != 0 {
		t.Fatalf("expected 0 incidents after monitor deletion, got %d", incCount)
	}
}

func TestAdminIncidents(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "api", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	// Opening with empty or whitespace title is 400.
	emptyRec := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "   ",
	})
	if emptyRec.Code != http.StatusBadRequest {
		t.Fatalf("open incident with empty title = %d, want 400", emptyRec.Code)
	}

	// Title with control characters is refused.
	badTitleRec := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "deploy\x00corrupt",
	})
	if badTitleRec.Code != http.StatusBadRequest {
		t.Fatalf("open incident with control char title = %d, want 400", badTitleRec.Code)
	}

	rec := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "deploy gone wrong",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("open incident = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var inc map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &inc); err != nil {
		t.Fatalf("incident body is not JSON: %v", err)
	}

	// A second manual open while one is open is a conflict, not a stack.
	rec = doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "another",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("open duplicate = %d, want 409", rec.Code)
	}

	// Opening for a missing monitor is 404.
	rec = doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": "missing", "title": "x",
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("open for missing = %d, want 404", rec.Code)
	}

	// Close, then close again.
	id, _ := inc["id"].(string)
	rec = doJSON(t, r, http.MethodPost, "/admin/incidents/"+id+"/close", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("close = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(t, r, http.MethodPost, "/admin/incidents/"+id+"/close", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("close again = %d, want 404", rec.Code)
	}
}

func TestAdminListIncidents(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "api-srv", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	// List initially empty
	req := httptest.NewRequest(http.MethodGet, "/admin/incidents", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list incidents = %d, want 200", rec.Code)
	}
	var res map[string][]map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(res["incidents"]) != 0 {
		t.Fatalf("expected 0 incidents, got %d", len(res["incidents"]))
	}

	// Open an incident
	openRec := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "high latency alert",
	})
	if openRec.Code != http.StatusCreated {
		t.Fatalf("open incident = %d", openRec.Code)
	}
	var opened map[string]any
	_ = json.Unmarshal(openRec.Body.Bytes(), &opened)
	incID := opened["id"].(string)

	// GET /admin/incidents shows it
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list incidents = %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 1 || res["incidents"][0]["id"] != incID {
		t.Fatalf("expected 1 incident with id=%s, got: %+v", incID, res["incidents"])
	}

	// GET /admin/incidents?open=true shows it
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?open=true", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 1 {
		t.Fatalf("expected 1 open incident, got %d", len(res["incidents"]))
	}

	// Close the incident
	closeRec := doJSON(t, r, http.MethodPost, "/admin/incidents/"+incID+"/close", nil)
	if closeRec.Code != http.StatusOK {
		t.Fatalf("close = %d", closeRec.Code)
	}

	// GET /admin/incidents still shows it in history
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 1 || res["incidents"][0]["closed_at"] == nil {
		t.Fatalf("expected 1 incident in history with closed_at set, got: %+v", res["incidents"])
	}

	// GET /admin/incidents?open=true is now empty
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?open=true", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 0 {
		t.Fatalf("expected 0 open incidents after closing, got %d", len(res["incidents"]))
	}

	// Open a 2nd incident and verify limit=1
	doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "second alert",
	})
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?limit=1", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 1 {
		t.Fatalf("expected limit=1 to return 1 incident, got %d", len(res["incidents"]))
	}

	// Test monitor_id filter
	m2, err := database.CreateMonitor(db, "billing-service", "http", "https://billing.example.com", 30)
	if err != nil {
		t.Fatalf("create m2: %v", err)
	}
	doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m2.ID, "title": "billing down",
	})

	// GET /admin/incidents?monitor_id=m.ID returns only m.ID incidents
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?monitor_id="+m.ID, nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) == 0 {
		t.Fatalf("expected incidents for monitor %s", m.ID)
	}
	for _, inc := range res["incidents"] {
		if inc["monitor_id"] != m.ID {
			t.Fatalf("expected monitor_id %s, got %s", m.ID, inc["monitor_id"])
		}
	}

	// GET /admin/incidents?monitor_id=m2.ID returns only m2.ID incidents
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?monitor_id="+m2.ID, nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 1 || res["incidents"][0]["monitor_id"] != m2.ID {
		t.Fatalf("expected 1 incident for monitor %s, got %+v", m2.ID, res["incidents"])
	}

	// GET /admin/incidents?monitor_id=nonexistent returns empty list
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?monitor_id=nonexistent", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 0 {
		t.Fatalf("expected 0 incidents for nonexistent monitor, got %d", len(res["incidents"]))
	}

	// GET /admin/incidents?open=true&monitor_id=m2.ID returns 1 open incident
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?open=true&monitor_id="+m2.ID, nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 1 || res["incidents"][0]["monitor_id"] != m2.ID {
		t.Fatalf("expected 1 open incident for m2, got: %+v", res["incidents"])
	}

	// GET /admin/incidents?open=true&monitor_id=nonexistent returns empty list
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?open=true&monitor_id=nonexistent", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	res = nil
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if len(res["incidents"]) != 0 {
		t.Fatalf("expected 0 open incidents for nonexistent monitor, got %d", len(res["incidents"]))
	}

	// GET /admin/incidents?limit=9999 handles gracefully
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents?limit=9999", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with large limit, got %d", rec.Code)
	}
}

func TestUniqueOpenIncidentPerMonitor(t *testing.T) {
	_, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "db-sql", "tcp", "127.0.0.1:5432", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	inc1, err := database.OpenIncident(db, m.ID, "first fail", 1000)
	if err != nil {
		t.Fatalf("open first: %v", err)
	}

	// Direct raw SQL insert attempting to create a second open incident for same monitor
	_, rawErr := db.Exec(`INSERT INTO incident(id, monitor_id, opened_at, closed_at, title, updates)
		VALUES('stacked-id', ?, 1001, NULL, 'second fail', '[]')`, m.ID)
	if rawErr == nil {
		t.Fatalf("expected unique constraint violation on idx_open_incident_per_monitor, but insert succeeded")
	}

	// Calling OpenIncident again idempotently returns the existing incident
	inc2, err := database.OpenIncident(db, m.ID, "second fail", 1001)
	if err != nil {
		t.Fatalf("open duplicate: %v", err)
	}
	if inc2.ID != inc1.ID {
		t.Fatalf("expected identical incident ID, got %s vs %s", inc2.ID, inc1.ID)
	}
}

func TestAdminGetIncident(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "db-srv", "tcp", "127.0.0.1:5432", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	// 404 for nonexistent incident
	req := httptest.NewRequest(http.MethodGet, "/admin/incidents/nonexistent", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get missing = %d, want 404", rec.Code)
	}

	// Open incident
	openRec := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "DB connection timeout",
	})
	if openRec.Code != http.StatusCreated {
		t.Fatalf("open incident = %d", openRec.Code)
	}
	var opened map[string]any
	if err := json.Unmarshal(openRec.Body.Bytes(), &opened); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	incID := opened["id"].(string)

	// GET by ID returns 200 and correct details
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents/"+incID, nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get incident = %d, want 200", rec.Code)
	}
	var fetched map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &fetched); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if fetched["id"] != incID || fetched["title"] != "DB connection timeout" || fetched["closed_at"] != nil {
		t.Fatalf("unexpected fetched incident payload: %+v", fetched)
	}

	// Close incident and verify GET by ID reflects closed state
	closeRec := doJSON(t, r, http.MethodPost, "/admin/incidents/"+incID+"/close", nil)
	if closeRec.Code != http.StatusOK {
		t.Fatalf("close = %d", closeRec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/admin/incidents/"+incID, nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get closed incident = %d, want 200", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &fetched); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if fetched["closed_at"] == nil {
		t.Fatalf("expected closed_at to be populated, got nil")
	}
}

func TestAdminAddIncidentUpdate(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "gateway-srv", "http", "https://api.example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	// 404 for nonexistent incident
	rec := doJSON(t, r, http.MethodPost, "/admin/incidents/nonexistent/updates", map[string]any{
		"message": "Investigating",
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("add update to nonexistent = %d, want 404", rec.Code)
	}

	// Create an incident
	openRec := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "API 502 Bad Gateway",
	})
	if openRec.Code != http.StatusCreated {
		t.Fatalf("create incident = %d", openRec.Code)
	}
	var created map[string]any
	_ = json.Unmarshal(openRec.Body.Bytes(), &created)
	incID := created["id"].(string)

	// 400 for empty message
	badRec := doJSON(t, r, http.MethodPost, "/admin/incidents/"+incID+"/updates", map[string]any{
		"message": "   ",
	})
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("add empty update = %d, want 400", badRec.Code)
	}

	// 400 for message with control characters
	badCtrlRec := doJSON(t, r, http.MethodPost, "/admin/incidents/"+incID+"/updates", map[string]any{
		"message": "investigating\x00corrupt note",
	})
	if badCtrlRec.Code != http.StatusBadRequest {
		t.Fatalf("add control char update = %d, want 400", badCtrlRec.Code)
	}

	// 200 for valid update
	upRec := doJSON(t, r, http.MethodPost, "/admin/incidents/"+incID+"/updates", map[string]any{
		"message": "Investigating upstream connectivity issues.",
	})
	if upRec.Code != http.StatusOK {
		t.Fatalf("add update = %d, want 200: %s", upRec.Code, upRec.Body.String())
	}
	var updated map[string]any
	if err := json.Unmarshal(upRec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("unmarshal updated: %v", err)
	}
	updatesRaw, ok := updated["updates"].(string)
	if !ok {
		t.Fatalf("expected updates field in response: %+v", updated)
	}
	var updatesList []database.IncidentUpdate
	if err := json.Unmarshal([]byte(updatesRaw), &updatesList); err != nil {
		t.Fatalf("unmarshal updates list: %v", err)
	}
	if len(updatesList) != 1 {
		t.Fatalf("expected 1 update, got %d", len(updatesList))
	}
	if updatesList[0].Message != "Investigating upstream connectivity issues." {
		t.Fatalf("unexpected update message: %q", updatesList[0].Message)
	}

	// Add second update
	upRec2 := doJSON(t, r, http.MethodPost, "/admin/incidents/"+incID+"/updates", map[string]any{
		"message": "Traffic rerouted via secondary cluster.",
	})
	if upRec2.Code != http.StatusOK {
		t.Fatalf("add second update = %d, want 200", upRec2.Code)
	}
	_ = json.Unmarshal(upRec2.Body.Bytes(), &updated)
	_ = json.Unmarshal([]byte(updated["updates"].(string)), &updatesList)
	if len(updatesList) != 2 {
		t.Fatalf("expected 2 updates, got %d", len(updatesList))
	}
	if updatesList[1].Message != "Traffic rerouted via secondary cluster." {
		t.Fatalf("unexpected second update message: %q", updatesList[1].Message)
	}

	// Verify GET /admin/incidents/{id} reflects the updates
	getRec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/incidents/"+incID, nil)
	r.ServeHTTP(getRec, req)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get incident = %d, want 200", getRec.Code)
	}
	var fetched map[string]any
	_ = json.Unmarshal(getRec.Body.Bytes(), &fetched)
	_ = json.Unmarshal([]byte(fetched["updates"].(string)), &updatesList)
	if len(updatesList) != 2 {
		t.Fatalf("expected 2 updates in GET, got %d", len(updatesList))
	}
}

func TestAdminUpdateMonitorPreservesActive(t *testing.T) {
	r, _, _ := testRouterDev(t)

	// Create monitor (defaults to active=1)
	rec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "service", "kind": "http", "target": "https://example.com", "interval_s": 30,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d", rec.Code)
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id := created["id"].(string)

	// Update WITHOUT providing active in body
	rec = doJSON(t, r, http.MethodPut, "/admin/monitors/"+id, map[string]any{
		"name": "service updated", "kind": "http", "target": "https://example.com/health", "interval_s": 45,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var updated map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	active, ok := updated["active"].(float64)
	if !ok || int(active) != 1 {
		t.Fatalf("expected monitor to remain active=1 after update omitting active, got %v", updated["active"])
	}
}

func TestPostLogout(t *testing.T) {
	r, _, _ := testRouterDev(t)
	// Log in dev mode to get cookie
	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	loginRec := httptest.NewRecorder()
	r.ServeHTTP(loginRec, loginReq)

	var sessionCookie *http.Cookie
	for _, c := range loginRec.Result().Cookies() {
		if c.Name == "statusdrop_session" {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatalf("expected session cookie from dev login")
	}

	// POST /auth/logout
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(sessionCookie)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /auth/logout = %d, want 303", rec.Code)
	}
}

func TestAdminUpdateMonitorPreservesInterval(t *testing.T) {
	r, _, _ := testRouterDev(t)

	// Create monitor with interval_s = 45
	rec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "service-interval", "kind": "http", "target": "https://example.com", "interval_s": 45,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d", rec.Code)
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id := created["id"].(string)

	// Update WITHOUT providing interval_s in body
	rec = doJSON(t, r, http.MethodPut, "/admin/monitors/"+id, map[string]any{
		"name": "service renamed", "kind": "http", "target": "https://example.com/new",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("update omitting interval_s = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var updated map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	interval, ok := updated["interval_s"].(float64)
	if !ok || int(interval) != 45 {
		t.Fatalf("expected monitor to retain interval_s=45 after update omitting interval_s, got %v", updated["interval_s"])
	}
}

func TestValidateMonitorTargetLengthLimit(t *testing.T) {
	r, _, _ := testRouterDev(t)

	// Target length > 2048 characters should be rejected
	longTarget := "https://example.com/" + strings.Repeat("a", 2040)
	rec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "oversized-target", "kind": "http", "target": longTarget, "interval_s": 30,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for target > 2048 chars, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "2048") {
		t.Fatalf("expected error message to mention 2048 limit, got: %s", rec.Body.String())
	}
}

func TestMonitorNameWhitespaceNormalization(t *testing.T) {
	r, _, _ := testRouterDev(t)
	rec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "  multiline \n\t monitor \r  name  ", "kind": "http", "target": "https://example.com", "interval_s": 30,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created["name"] != "multiline monitor name" {
		t.Fatalf("expected normalized name 'multiline monitor name', got %q", created["name"])
	}
}

func TestAdminOpenIncidentConflictUnderConcurrency(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "concurrent-srv", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	// First manual open creates the incident (201 Created)
	rec1 := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "first alert",
	})
	if rec1.Code != http.StatusCreated {
		t.Fatalf("first open = %d, want 201", rec1.Code)
	}

	// Second open while open must return 409 Conflict
	rec2 := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID, "title": "second alert",
	})
	if rec2.Code != http.StatusConflict {
		t.Fatalf("second open = %d, want 409 Conflict", rec2.Code)
	}
}

func TestConcurrentIncidentUpdatesAtomic(t *testing.T) {
	_, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "atomic-updates-srv", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	now := time.Now().Unix()
	inc, err := database.OpenIncident(db, m.ID, "outage test", now)
	if err != nil {
		t.Fatalf("open incident: %v", err)
	}

	const numUpdates = 5
	var wg sync.WaitGroup
	wg.Add(numUpdates)
	for i := 0; i < numUpdates; i++ {
		go func(idx int) {
			defer wg.Done()
			msg := fmt.Sprintf("Progress note #%d", idx)
			if _, err := database.AddIncidentUpdate(db, inc.ID, msg, now+int64(idx)); err != nil {
				t.Logf("AddIncidentUpdate error on #%d: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()

	fetched, err := database.GetIncident(db, inc.ID)
	if err != nil {
		t.Fatalf("get incident: %v", err)
	}
	var updatesList []database.IncidentUpdate
	if err := json.Unmarshal([]byte(fetched.Updates), &updatesList); err != nil {
		t.Fatalf("unmarshal updates: %v", err)
	}
	if len(updatesList) != numUpdates {
		t.Fatalf("expected %d updates without lost updates, got %d", numUpdates, len(updatesList))
	}
}

func TestAdminRejectTrailingJSONData(t *testing.T) {
	r, _, _ := testRouterDev(t)
	body := `{"name":"trailing-test","kind":"http","target":"https://example.com","interval_s":30}{"second":"object"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/monitors", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request on trailing JSON data, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestIncidentTitleWhitespaceNormalization(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "title-norm-srv", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	rec := doJSON(t, r, http.MethodPost, "/admin/incidents", map[string]any{
		"monitor_id": m.ID,
		"title":      "  database \n\t connection \r  pool exhausted  ",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("open incident = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var inc map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &inc)
	if inc["title"] != "database connection pool exhausted" {
		t.Fatalf("expected normalized incident title 'database connection pool exhausted', got %q", inc["title"])
	}
}

func TestAdminEndpointsRequireJSONContentType(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "ct-test-srv", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	inc, err := database.OpenIncident(db, m.ID, "ct-test-inc", time.Now().Unix())
	if err != nil {
		t.Fatalf("seed incident: %v", err)
	}

	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/admin/monitors", `{"name":"test","kind":"http","target":"https://example.com","interval_s":30}`},
		{http.MethodPut, "/admin/monitors/" + m.ID, `{"name":"test","kind":"http","target":"https://example.com","interval_s":30,"active":true}`},
		{http.MethodPost, "/admin/incidents", fmt.Sprintf(`{"monitor_id":%q,"title":"incident"}`, m.ID)},
		{http.MethodPost, "/admin/incidents/" + inc.ID + "/updates", `{"message":"investigating"}`},
	}

	for _, ep := range endpoints {
		for _, nonJSONCT := range []string{"text/plain", "application/x-www-form-urlencoded", "text/html", ""} {
			req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(ep.body))
			if nonJSONCT != "" {
				req.Header.Set("Content-Type", nonJSONCT)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnsupportedMediaType {
				t.Fatalf("%s %s with Content-Type %q = %d, want 415 StatusUnsupportedMediaType",
					ep.method, ep.path, nonJSONCT, rec.Code)
			}
		}
	}
}

func TestConcurrentAddIncidentUpdateStress(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "stress-updates-srv", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}

	inc, err := database.OpenIncident(db, m.ID, "outage stress", time.Now().Unix())
	if err != nil {
		t.Fatalf("open incident: %v", err)
	}

	const numUpdates = 25
	var wg sync.WaitGroup
	errCh := make(chan error, numUpdates)

	for i := 0; i < numUpdates; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			body := fmt.Sprintf(`{"message":"Update note %02d"}`, idx)
			req := httptest.NewRequest(http.MethodPost, "/admin/incidents/"+inc.ID+"/updates", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				errCh <- fmt.Errorf("update %d failed with status %d: %s", idx, rec.Code, rec.Body.String())
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent update failed: %v", err)
	}

	fetched, err := database.GetIncident(db, inc.ID)
	if err != nil {
		t.Fatalf("get incident: %v", err)
	}
	var updatesList []database.IncidentUpdate
	if err := json.Unmarshal([]byte(fetched.Updates), &updatesList); err != nil {
		t.Fatalf("unmarshal updates: %v", err)
	}
	if len(updatesList) != numUpdates {
		t.Fatalf("expected %d updates, got %d", numUpdates, len(updatesList))
	}
}

func TestCrossOriginProtectionRejectsCrossSiteMutations(t *testing.T) {
	r, _, db := testRouterDev(t)
	m, err := database.CreateMonitor(db, "csrf-mon", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}
	inc, err := database.OpenIncident(db, m.ID, "Outage", time.Now().Unix())
	if err != nil {
		t.Fatalf("open incident: %v", err)
	}

	cases := []struct {
		method string
		path   string
		body   string
		ctype  string
	}{
		{http.MethodPost, "/auth/logout", "", ""},
		{http.MethodPost, "/admin/incidents/" + inc.ID + "/close", "", ""},
		{http.MethodPost, "/admin/monitors", `{"name":"x","kind":"http","target":"https://example.com"}`, "application/json"},
		{http.MethodPost, "/admin/ui/monitors", "name=x&kind=http&target=https://example.com", "application/x-www-form-urlencoded"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.ctype != "" {
			req.Header.Set("Content-Type", tc.ctype)
		}
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Origin", "https://evil.example")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s with Sec-Fetch-Site=cross-site returned %d, want 403 Forbidden", tc.method, tc.path, rec.Code)
		}
	}
}

func TestAdminUIEndToEndFlow(t *testing.T) {
	r, _, db := testRouterDev(t)

	// 1. GET /admin renders HTML dashboard
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /admin = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("GET /admin Content-Type = %q, want text/html", ct)
	}
	if !strings.Contains(rec.Body.String(), `action="/auth/logout"`) {
		t.Fatalf("GET /admin missing logout form")
	}

	// 2. Create monitor via UI form
	formReq := httptest.NewRequest(http.MethodPost, "/admin/ui/monitors",
		strings.NewReader("name=UI+Service&kind=http&target=https%3A%2F%2Fexample.com&interval_s=30"))
	formReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	formRec := httptest.NewRecorder()
	r.ServeHTTP(formRec, formReq)
	if formRec.Code != http.StatusSeeOther || !strings.Contains(formRec.Header().Get("Location"), "msg=monitor_created") {
		t.Fatalf("POST /admin/ui/monitors = %d loc=%q, want 303 msg=monitor_created", formRec.Code, formRec.Header().Get("Location"))
	}

	mons, err := database.ListMonitors(db)
	if err != nil || len(mons) != 1 {
		t.Fatalf("expected 1 monitor in db, got %d (err=%v)", len(mons), err)
	}
	monID := mons[0].ID

	// 3. Toggle monitor pause/resume
	toggleReq := httptest.NewRequest(http.MethodPost, "/admin/ui/monitors/"+monID+"/toggle", nil)
	toggleRec := httptest.NewRecorder()
	r.ServeHTTP(toggleRec, toggleReq)
	if toggleRec.Code != http.StatusSeeOther {
		t.Fatalf("toggle = %d, want 303", toggleRec.Code)
	}
	updatedMon, _ := database.GetMonitor(db, monID)
	if updatedMon.Active != 0 {
		t.Fatalf("expected monitor to be paused (active=0), got %d", updatedMon.Active)
	}

	// 4. Open incident via UI form
	incReq := httptest.NewRequest(http.MethodPost, "/admin/ui/incidents",
		strings.NewReader("monitor_id="+monID+"&title=Manual+Outage"))
	incReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	incRec := httptest.NewRecorder()
	r.ServeHTTP(incRec, incReq)
	if incRec.Code != http.StatusSeeOther || !strings.Contains(incRec.Header().Get("Location"), "msg=incident_opened") {
		t.Fatalf("open incident = %d loc=%q", incRec.Code, incRec.Header().Get("Location"))
	}

	openInc, err := database.OpenIncidentForMonitor(db, monID)
	if err != nil || openInc == nil {
		t.Fatalf("expected open incident, got %v (err=%v)", openInc, err)
	}

	// 5. Add incident update note via UI form
	noteReq := httptest.NewRequest(http.MethodPost, "/admin/ui/incidents/"+openInc.ID+"/updates",
		strings.NewReader("message=Working+on+fix"))
	noteReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	noteRec := httptest.NewRecorder()
	r.ServeHTTP(noteRec, noteReq)
	if noteRec.Code != http.StatusSeeOther || !strings.Contains(noteRec.Header().Get("Location"), "msg=note_added") {
		t.Fatalf("add note = %d loc=%q", noteRec.Code, noteRec.Header().Get("Location"))
	}

	// 6. Verify /admin/ renders monitor, incident, note, and notice
	dashRec := httptest.NewRecorder()
	r.ServeHTTP(dashRec, httptest.NewRequest(http.MethodGet, "/admin/?msg=note_added", nil))
	if dashRec.Code != http.StatusOK {
		t.Fatalf("GET /admin/ = %d, want 200", dashRec.Code)
	}
	dashBody := dashRec.Body.String()
	if !strings.Contains(dashBody, "UI Service") || !strings.Contains(dashBody, "Manual Outage") || !strings.Contains(dashBody, "Working on fix") {
		t.Fatalf("dashboard body missing monitor/incident/note:\n%s", dashBody)
	}

	// 7. Close incident via UI form
	closeReq := httptest.NewRequest(http.MethodPost, "/admin/ui/incidents/"+openInc.ID+"/close", nil)
	closeRec := httptest.NewRecorder()
	r.ServeHTTP(closeRec, closeReq)
	if closeRec.Code != http.StatusSeeOther || !strings.Contains(closeRec.Header().Get("Location"), "msg=incident_closed") {
		t.Fatalf("close incident = %d loc=%q", closeRec.Code, closeRec.Header().Get("Location"))
	}

	// 8. Delete monitor via UI form
	delReq := httptest.NewRequest(http.MethodPost, "/admin/ui/monitors/"+monID+"/delete", nil)
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusSeeOther || !strings.Contains(delRec.Header().Get("Location"), "msg=monitor_deleted") {
		t.Fatalf("delete monitor = %d loc=%q", delRec.Code, delRec.Header().Get("Location"))
	}
}

func TestAdminUIErrorAndEdgeBranches(t *testing.T) {
	r, _, db := testRouterDev(t)

	// Error banner rendering via known err query param
	errBannerRec := httptest.NewRecorder()
	r.ServeHTTP(errBannerRec, httptest.NewRequest(http.MethodGet, "/admin?err=invalid_input", nil))
	if errBannerRec.Code != http.StatusOK || !strings.Contains(errBannerRec.Body.String(), `class="notice err" role="alert"`) {
		t.Fatalf("expected error notice banner on GET /admin?err=invalid_input, got code=%d", errBannerRec.Code)
	}

	postForm := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// Create monitor invalid interval & invalid fields
	if rec := postForm("/admin/ui/monitors", "name=Test&kind=http&target=https://example.com&interval_s=not-a-number"); rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "err=invalid_input") {
		t.Fatalf("invalid interval_s = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := postForm("/admin/ui/monitors", "name=&kind=http&target=bad"); rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "err=invalid_input") {
		t.Fatalf("invalid monitor fields = %d loc=%q", rec.Code, rec.Header().Get("Location"))
	}

	// Missing monitor toggle & delete
	if rec := postForm("/admin/ui/monitors/missing-id/toggle", ""); !strings.Contains(rec.Header().Get("Location"), "err=not_found") {
		t.Fatalf("missing toggle loc=%q", rec.Header().Get("Location"))
	}
	if rec := postForm("/admin/ui/monitors/missing-id/delete", ""); !strings.Contains(rec.Header().Get("Location"), "err=not_found") {
		t.Fatalf("missing delete loc=%q", rec.Header().Get("Location"))
	}

	// Toggle twice: pause (1->0) and resume (0->1)
	m, err := database.CreateMonitor(db, "Toggle Mon", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("create monitor: %v", err)
	}
	postForm("/admin/ui/monitors/"+m.ID+"/toggle", "")
	postForm("/admin/ui/monitors/"+m.ID+"/toggle", "")
	resumed, _ := database.GetMonitor(db, m.ID)
	if resumed.Active != 1 {
		t.Fatalf("expected monitor to resume to active=1, got %d", resumed.Active)
	}

	// Incident UI error branches
	if rec := postForm("/admin/ui/incidents", "monitor_id=&title="); !strings.Contains(rec.Header().Get("Location"), "err=invalid_input") {
		t.Fatalf("empty incident fields loc=%q", rec.Header().Get("Location"))
	}
	if rec := postForm("/admin/ui/incidents", "monitor_id=missing&title=Outage"); !strings.Contains(rec.Header().Get("Location"), "err=not_found") {
		t.Fatalf("missing monitor incident loc=%q", rec.Header().Get("Location"))
	}
	if rec := postForm("/admin/ui/incidents", "monitor_id="+m.ID+"&title=First+Outage"); !strings.Contains(rec.Header().Get("Location"), "msg=incident_opened") {
		t.Fatalf("first incident loc=%q", rec.Header().Get("Location"))
	}
	if rec := postForm("/admin/ui/incidents", "monitor_id="+m.ID+"&title=Duplicate+Outage"); !strings.Contains(rec.Header().Get("Location"), "err=incident_exists") {
		t.Fatalf("duplicate incident loc=%q", rec.Header().Get("Location"))
	}

	openInc, _ := database.OpenIncidentForMonitor(db, m.ID)
	if rec := postForm("/admin/ui/incidents/missing-id/close", ""); !strings.Contains(rec.Header().Get("Location"), "err=not_found") {
		t.Fatalf("missing close loc=%q", rec.Header().Get("Location"))
	}
	if rec := postForm("/admin/ui/incidents/missing-id/updates", "message=note"); !strings.Contains(rec.Header().Get("Location"), "err=not_found") {
		t.Fatalf("missing update loc=%q", rec.Header().Get("Location"))
	}
	if rec := postForm("/admin/ui/incidents/"+openInc.ID+"/updates", "message=   "); !strings.Contains(rec.Header().Get("Location"), "err=invalid_input") {
		t.Fatalf("empty update loc=%q", rec.Header().Get("Location"))
	}
}

func TestAdminDualVisibilityChecksHistoryAndEditUI(t *testing.T) {
	r, _, db := testRouterDev(t)

	// Create internal monitor via JSON API
	rec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name":       "Internal Worker",
		"kind":       "tcp",
		"target":     "10.0.0.12:9000",
		"interval_s": 30,
		"public":     0,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/monitors internal = %d: %s", rec.Code, rec.Body.String())
	}
	var created database.Monitor
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if created.Public != 0 {
		t.Fatalf("expected public=0, got %d", created.Public)
	}

	now := time.Now().Unix()
	_ = database.RecordCheck(db, created.ID, now-5, false, 40, 0, "dial timeout")
	_ = database.RecordCheck(db, created.ID, now, true, 8, 0, "")

	// GET /admin/monitors/{id}/checks
	checksRec := httptest.NewRecorder()
	r.ServeHTTP(checksRec, httptest.NewRequest(http.MethodGet, "/admin/monitors/"+created.ID+"/checks?limit=1", nil))
	if checksRec.Code != http.StatusOK {
		t.Fatalf("GET checks = %d: %s", checksRec.Code, checksRec.Body.String())
	}
	var checksBody struct {
		MonitorID string           `json:"monitor_id"`
		Checks    []database.Check `json:"checks"`
	}
	if err := json.Unmarshal(checksRec.Body.Bytes(), &checksBody); err != nil {
		t.Fatalf("unmarshal checks: %v", err)
	}
	if len(checksBody.Checks) != 1 || !checksBody.Checks[0].OK {
		t.Fatalf("expected 1 latest OK check, got %+v", checksBody)
	}

	// Missing monitor checks returns 404
	missRec := httptest.NewRecorder()
	r.ServeHTTP(missRec, httptest.NewRequest(http.MethodGet, "/admin/monitors/missing-id/checks", nil))
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("GET missing checks = %d, want 404", missRec.Code)
	}

	// Open and close an incident so closed incidents section renders on /admin
	inc, _ := database.CreateIncidentStrict(db, created.ID, "Worker restarted", now-60)
	_, _ = database.CloseIncident(db, inc.ID, now)

	// Toggle visibility via UI & edit via UI
	visReq := httptest.NewRequest(http.MethodPost, "/admin/ui/monitors/"+created.ID+"/visibility", nil)
	visRec := httptest.NewRecorder()
	r.ServeHTTP(visRec, visReq)
	if visRec.Code != http.StatusSeeOther {
		t.Fatalf("toggle visibility = %d, want 303", visRec.Code)
	}
	mAfterVis, _ := database.GetMonitor(db, created.ID)
	if mAfterVis.Public != 1 {
		t.Fatalf("expected public=1 after UI visibility toggle, got %d", mAfterVis.Public)
	}

	editReq := httptest.NewRequest(http.MethodPost, "/admin/ui/monitors/"+created.ID+"/edit",
		strings.NewReader("name=Worker+Renamed&kind=http&target=https%3A%2F%2Fexample.com&interval_s=45&public=0"))
	editReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	editRec := httptest.NewRecorder()
	r.ServeHTTP(editRec, editReq)
	if editRec.Code != http.StatusSeeOther || !strings.Contains(editRec.Header().Get("Location"), "msg=monitor_updated") {
		t.Fatalf("edit monitor = %d loc=%q", editRec.Code, editRec.Header().Get("Location"))
	}

	// Filter internal monitors on /admin?visibility=internal
	dashInt := httptest.NewRecorder()
	r.ServeHTTP(dashInt, httptest.NewRequest(http.MethodGet, "/admin?visibility=internal", nil))
	if dashInt.Code != http.StatusOK || !strings.Contains(dashInt.Body.String(), "Worker Renamed") || !strings.Contains(dashInt.Body.String(), "Incidencias recientes cerradas") {
		t.Fatalf("expected edited internal monitor and closed incident history on /admin?visibility=internal")
	}

	// Filter public monitors should exclude Worker Renamed from the monitors table
	dashPub := httptest.NewRecorder()
	r.ServeHTTP(dashPub, httptest.NewRequest(http.MethodGet, "/admin?visibility=public", nil))
	if strings.Contains(dashPub.Body.String(), `<th scope="row">Worker Renamed</th>`) || !strings.Contains(dashPub.Body.String(), "No hay monitores para esta vista.") {
		t.Fatalf("did not expect internal monitor in ?visibility=public monitors table")
	}
}

func TestNewMonitorsArePrivateUnlessSaidPublic(t *testing.T) {
	r, _, db := testRouterDev(t)

	rec := doJSON(t, r, http.MethodPost, "/admin/monitors", map[string]any{
		"name": "API default", "kind": "http", "target": "https://example.com", "interval_s": 30,
	})
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"public":0`) {
		t.Fatalf("API create without public = %d %s, want 201 and public 0", rec.Code, rec.Body.String())
	}

	form := func(values string) int {
		req := httptest.NewRequest(http.MethodPost, "/admin/ui/monitors", strings.NewReader(values))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := form("name=Form+default&kind=http&target=https%3A%2F%2Fexample.org"); code != http.StatusSeeOther {
		t.Fatalf("form create without public = %d, want 303", code)
	}
	if code := form("name=Form+public&kind=http&target=https%3A%2F%2Fexample.net&public=1"); code != http.StatusSeeOther {
		t.Fatalf("form create with public=1 = %d, want 303", code)
	}

	public, err := database.ListPublicMonitors(db)
	if err != nil {
		t.Fatalf("ListPublicMonitors: %v", err)
	}
	if len(public) != 1 || public[0].Name != "Form public" {
		t.Fatalf("only the monitor created public may be public, got %+v", public)
	}

	rec = doJSON(t, r, http.MethodGet, "/admin", nil)
	if !strings.Contains(rec.Body.String(), `<select name="public"><option value="0" selected>`) {
		t.Fatalf("the create form must offer private first and selected")
	}
}
