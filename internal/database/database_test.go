package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestOpenAndMigrate(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "db_test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	// Idempotent migration
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}
}

func TestMonitorCRUD(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "crud_test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	// Create
	m, err := CreateMonitor(db, "Test API", "http", "https://api.example.com", 60)
	if err != nil {
		t.Fatalf("CreateMonitor failed: %v", err)
	}
	if m.Name != "Test API" || m.IntervalS != 60 || m.Active != 1 {
		t.Fatalf("unexpected monitor data: %+v", m)
	}

	// Get
	fetched, err := GetMonitor(db, m.ID)
	if err != nil {
		t.Fatalf("GetMonitor failed: %v", err)
	}
	if fetched.ID != m.ID || fetched.Name != m.Name {
		t.Fatalf("fetched != created: %+v vs %+v", fetched, m)
	}

	// Update
	updated, err := UpdateMonitor(db, m.ID, "Updated API", "tcp", "api.example.com:443", 30, 1)
	if err != nil {
		t.Fatalf("UpdateMonitor failed: %v", err)
	}
	if updated.Name != "Updated API" || updated.Kind != "tcp" || updated.IntervalS != 30 {
		t.Fatalf("unexpected updated monitor: %+v", updated)
	}

	// List
	list, err := ListMonitors(db)
	if err != nil {
		t.Fatalf("ListMonitors failed: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(list))
	}

	// Delete
	if err := DeleteMonitor(db, m.ID); err != nil {
		t.Fatalf("DeleteMonitor failed: %v", err)
	}
	listAfter, err := ListMonitors(db)
	if err != nil {
		t.Fatalf("ListMonitors after delete failed: %v", err)
	}
	if len(listAfter) != 0 {
		t.Fatalf("expected 0 monitors after delete, got %d", len(listAfter))
	}
}

func TestConcurrentAddIncidentUpdateNoDeadlocks(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "concurrent_updates.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	m, err := CreateMonitor(db, "Service Outage", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("CreateMonitor failed: %v", err)
	}

	now := time.Now().Unix()
	inc, err := OpenIncident(db, m.ID, "Major Outage", now)
	if err != nil {
		t.Fatalf("OpenIncident failed: %v", err)
	}

	const concurrency = 20
	var wg sync.WaitGroup
	errCh := make(chan error, concurrency)

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			msg := fmt.Sprintf("Incident status update %02d", idx)
			_, uErr := AddIncidentUpdate(db, inc.ID, msg, now+int64(idx+1))
			if uErr != nil {
				errCh <- fmt.Errorf("goroutine %d failed: %w", idx, uErr)
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent AddIncidentUpdate failed: %v", err)
	}

	refreshed, err := GetIncident(db, inc.ID)
	if err != nil {
		t.Fatalf("GetIncident failed: %v", err)
	}

	var updates []IncidentUpdate
	if err := json.Unmarshal([]byte(refreshed.Updates), &updates); err != nil {
		t.Fatalf("failed to unmarshal updates: %v", err)
	}

	if len(updates) != concurrency {
		t.Fatalf("expected %d updates, got %d", concurrency, len(updates))
	}

	// Close incident
	closed, err := CloseIncident(db, inc.ID, now+100)
	if err != nil {
		t.Fatalf("CloseIncident failed: %v", err)
	}
	if closed.ClosedAt == nil {
		t.Fatalf("expected ClosedAt to be set")
	}
}

func TestUptimeWindowsAndDaySeries(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "uptime_test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	m, err := CreateMonitor(db, "Uptime Mon", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("CreateMonitor failed: %v", err)
	}

	now := time.Now().Unix()
	// Record several checks: 4 ok, 1 down
	for i := 0; i < 4; i++ {
		if err := RecordCheck(db, m.ID, now-int64(i*60), true, 50+i*10, 200, ""); err != nil {
			t.Fatalf("RecordCheck failed: %v", err)
		}
	}
	if err := RecordCheck(db, m.ID, now-300, false, 0, 500, "server error"); err != nil {
		t.Fatalf("RecordCheck down failed: %v", err)
	}

	// Test UptimeWindowAll
	allStats, err := UptimeWindowAll(db, now-3600, now)
	if err != nil {
		t.Fatalf("UptimeWindowAll failed: %v", err)
	}
	stat, ok := allStats[m.ID]
	if !ok {
		t.Fatalf("missing stats for monitor")
	}
	if stat.Up != 4 || stat.Down != 1 {
		t.Fatalf("expected 4 up, 1 down, got %d up, %d down", stat.Up, stat.Down)
	}
	if stat.P95 <= 0 {
		t.Fatalf("expected positive p95, got %d", stat.P95)
	}

	// Test UptimeWindow single
	up, down, p95, err := UptimeWindow(db, m.ID, now-3600, now)
	if err != nil {
		t.Fatalf("UptimeWindow failed: %v", err)
	}
	if up != 4 || down != 1 || p95 <= 0 {
		t.Fatalf("UptimeWindow mismatch: up=%d down=%d p95=%d", up, down, p95)
	}

	// Test Pct calculation
	pct := Pct(up, down)
	if pct == nil || *pct != 80.0 {
		t.Fatalf("expected 80%%, got %v", pct)
	}
	if pZero := Pct(0, 0); pZero != nil {
		t.Fatalf("expected nil for 0 total checks, got %v", pZero)
	}

	// Test DaySeries
	series, err := DaySeries(db, m.ID, 7, now)
	if err != nil {
		t.Fatalf("DaySeries failed: %v", err)
	}
	if len(series) != 7 {
		t.Fatalf("expected 7 day points, got %d", len(series))
	}

	// Test Prune
	if err := Prune(db, now, 30); err != nil {
		t.Fatalf("Prune failed: %v", err)
	}
}

func TestIncidentQueries(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "inc_queries_test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer db.Close()

	m, err := CreateMonitor(db, "Incident Mon", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("CreateMonitor failed: %v", err)
	}

	now := time.Now().Unix()
	inc1, err := CreateIncidentStrict(db, m.ID, "Outage 1", now)
	if err != nil {
		t.Fatalf("CreateIncidentStrict failed: %v", err)
	}

	// ListOpenIncidents
	openIncs, err := ListOpenIncidents(db)
	if err != nil {
		t.Fatalf("ListOpenIncidents failed: %v", err)
	}
	if len(openIncs) != 1 {
		t.Fatalf("expected 1 open incident, got %d", len(openIncs))
	}

	// OpenIncidentForMonitor
	openMon, err := OpenIncidentForMonitor(db, m.ID)
	if err != nil {
		t.Fatalf("OpenIncidentForMonitor failed: %v", err)
	}
	if openMon.ID != inc1.ID {
		t.Fatalf("expected open incident ID %s, got %s", inc1.ID, openMon.ID)
	}

	// ListIncidentsForMonitor
	monIncs, err := ListIncidentsForMonitor(db, m.ID, 10)
	if err != nil {
		t.Fatalf("ListIncidentsForMonitor failed: %v", err)
	}
	if len(monIncs) != 1 {
		t.Fatalf("expected 1 incident, got %d", len(monIncs))
	}

	// ListAllIncidents
	allIncs, err := ListAllIncidents(db, 10)
	if err != nil {
		t.Fatalf("ListAllIncidents failed: %v", err)
	}
	if len(allIncs) != 1 {
		t.Fatalf("expected 1 incident, got %d", len(allIncs))
	}

	// Close incident
	_, err = CloseIncident(db, inc1.ID, now+60)
	if err != nil {
		t.Fatalf("CloseIncident failed: %v", err)
	}
}

func TestLegacyMigrationAddsPublicColumnAndVisibilityQueries(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	rawSQL, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open raw sqlite: %v", err)
	}
	_, err = rawSQL.Exec(`CREATE TABLE monitor (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, kind TEXT NOT NULL DEFAULT 'http',
		target TEXT NOT NULL, interval_s INTEGER NOT NULL DEFAULT 30, active INTEGER NOT NULL DEFAULT 1,
		created_at INTEGER NOT NULL
	);`)
	if err != nil {
		t.Fatalf("create legacy monitor table: %v", err)
	}
	_, err = rawSQL.Exec(`INSERT INTO monitor(id, name, kind, target, interval_s, active, created_at)
		VALUES('leg-1', 'Legacy Mon', 'http', 'https://example.com', 30, 1, 1700000000);`)
	if err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	_ = rawSQL.Close()

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open migrated db failed: %v", err)
	}
	defer db.Close()

	leg, err := GetMonitor(db, "leg-1")
	if err != nil || leg.Public != 1 {
		t.Fatalf("expected legacy monitor to default to public=1, got %+v (err=%v)", leg, err)
	}

	priv, err := CreateMonitorWithVisibility(db, "Internal DB", "tcp", "10.0.0.5:5432", 30, 0)
	if err != nil {
		t.Fatalf("CreateMonitorWithVisibility failed: %v", err)
	}
	if priv.Public != 0 {
		t.Fatalf("expected priv.Public=0, got %d", priv.Public)
	}

	pubMons, err := ListPublicMonitors(db)
	if err != nil || len(pubMons) != 1 || pubMons[0].ID != "leg-1" {
		t.Fatalf("expected only leg-1 in ListPublicMonitors, got %+v (err=%v)", pubMons, err)
	}

	now := time.Now().Unix()
	if _, err := CreateIncidentStrict(db, priv.ID, "Internal outage", now); err != nil {
		t.Fatalf("open private incident: %v", err)
	}
	pubIncs, err := ListPublicOpenIncidents(db)
	if err != nil || len(pubIncs) != 0 {
		t.Fatalf("expected 0 public open incidents, got %+v (err=%v)", pubIncs, err)
	}

	// Update visibility to public and record checks
	updated, err := UpdateMonitorFull(db, priv.ID, "Promoted DB", "tcp", "10.0.0.5:5432", 30, 1, 1)
	if err != nil || updated.Public != 1 {
		t.Fatalf("UpdateMonitorFull failed: %+v (err=%v)", updated, err)
	}
	if err := RecordCheck(db, priv.ID, now-10, false, 12, 0, "dial error"); err != nil {
		t.Fatalf("RecordCheck 1: %v", err)
	}
	if err := RecordCheck(db, priv.ID, now, true, 5, 0, ""); err != nil {
		t.Fatalf("RecordCheck 2: %v", err)
	}

	checks, err := ListChecksForMonitor(db, priv.ID, 10)
	if err != nil || len(checks) != 2 || !checks[0].OK {
		t.Fatalf("expected 2 checks newest first, got %+v (err=%v)", checks, err)
	}
	latestMap, err := LatestChecksAll(db)
	if err != nil || latestMap[priv.ID] == nil || !latestMap[priv.ID].OK {
		t.Fatalf("expected latest check for priv, got %+v (err=%v)", latestMap, err)
	}
}

func TestANewStoreCreatesMonitorsPrivateByDefault(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "fresh.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO monitor(id, name, kind, target, interval_s, active, created_at)
		VALUES('raw-1', 'Raw', 'http', 'https://example.com', 30, 1, 1700000000);`); err != nil {
		t.Fatalf("insert without public: %v", err)
	}
	m, err := GetMonitor(db, "raw-1")
	if err != nil || m.Public != 0 {
		t.Fatalf("a row without public in a new store = %+v (err=%v), want public 0", m, err)
	}
}
