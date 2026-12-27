package database

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func seriesDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "series.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestDaySeriesUTCAndRetention(t *testing.T) {
	db := seriesDB(t)
	monitor := func(name string) string {
		t.Helper()
		m, err := CreateMonitor(db, name, "http", "https://example.com/"+name, 30)
		if err != nil {
			t.Fatal(err)
		}
		return m.ID
	}
	id, other := monitor("first"), monitor("second")
	today := time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC)
	start := today.AddDate(0, 0, -3).Unix()
	now := today.Add(12 * time.Hour).Unix()
	add := func(id string, ts, ok int64) {
		t.Helper()
		if _, err := db.Exec("INSERT INTO check_(monitor_id, ts, ok) VALUES(?, ?, ?)", id, ts, ok); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("INSERT INTO day_rollup(monitor_id, day, up, down) VALUES(?, '2024-02-29', 3, 2), (?, '2024-02-29', 99, 99)", id, other); err != nil {
		t.Fatal(err)
	}
	add(id, start-1, 0)
	add(id, start, 1)
	add(id, start+86399, 0)
	add(id, start+86400, 1)
	add(id, start+86400, 1)
	add(other, start+86400, 0)
	add(id, today.Unix(), 0)
	add(id, today.Unix()+86399, 0)
	add(id, today.Unix()+86400, 1)
	want := []DayPoint{
		{Day: "2024-02-28", Up: 1, Down: 1, UptimePct: Pct(1, 1)},
		{Day: "2024-02-29", Up: 5, Down: 2, UptimePct: Pct(5, 2)},
		{Day: "2024-03-01"},
		{Day: "2024-03-02", Down: 2, UptimePct: Pct(0, 2)},
	}
	for pass := 0; pass < 3; pass++ {
		if pass != 0 {
			if err := Prune(db, now, 1); err != nil {
				t.Fatal(err)
			}
		}
		got, err := DaySeries(db, id, 4, now)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("after %d retention passes: got %+v, want %+v", pass, got, want)
		}
	}
	one, err := DaySeries(db, id, 0, now)
	if err != nil || !reflect.DeepEqual(one, want[3:]) {
		t.Fatalf("minimum window: %+v, %v", one, err)
	}
	ninety, err := DaySeries(db, id, 91, now)
	if err != nil || len(ninety) != 90 || ninety[0].Day != today.AddDate(0, 0, -89).Format(time.DateOnly) || !reflect.DeepEqual(ninety[86:], want) {
		t.Fatalf("maximum window: %+v, %v", ninety, err)
	}
}

func TestDaySeriesCancelWhileQueued(t *testing.T) {
	db := seriesDB(t)
	for range cap(db.historyReads) {
		db.historyReads <- struct{}{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := DaySeriesContext(ctx, db, "sample", 7, 0)
		done <- err
	}()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a canceled request kept waiting for a slot")
	}
	if len(db.historyReads) != cap(db.historyReads) {
		t.Fatal("canceled waiter released another reader's slot")
	}
	for range cap(db.historyReads) {
		<-db.historyReads
	}
	if _, err := DaySeries(db, "sample", 7, 0); err != nil || len(db.historyReads) != 0 {
		t.Fatalf("reader leaked a slot: %v", err)
	}
}

func TestDaySeriesIndexedRanges(t *testing.T) {
	db := seriesDB(t)
	rows, err := db.Query("EXPLAIN QUERY PLAN "+daySeriesQuery, 0, 89*86400, "sample")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan []string
	for rows.Next() {
		var node, parent, aux int
		var detail string
		if err := rows.Scan(&node, &parent, &aux, &detail); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	// A small sort of calendar days is fine. Grouping the raw probes is not.
	s := strings.Join(plan, "\n")
	if strings.Count(s, "SEARCH check_ USING COVERING INDEX idx_check_monitor_ts_covering") != 2 ||
		strings.Contains(s, "SCAN check_") || strings.Contains(s, "TEMP B-TREE FOR GROUP BY") {
		t.Fatalf("expected both live counts to use indexed ranges:\n%s", s)
	}
}
