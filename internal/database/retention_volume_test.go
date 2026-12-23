package database

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Run explicitly (about 1 GiB of temporary storage):
// STATUSDROP_VOLUME_TEST=1 go test -v -run TestRetentionVolume ./internal/database
func TestRetentionVolume(t *testing.T) {
	if os.Getenv("STATUSDROP_VOLUME_TEST") != "1" {
		t.Skip("opt in to the 91-day retention test")
	}
	path := filepath.Join(t.TempDir(), "statusdrop.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	measure := func(label string) {
		t.Helper()
		var total int64
		for _, suffix := range []string{"", "-wal", "-shm"} {
			st, e := os.Stat(path + suffix)
			if e == nil {
				total += st.Size()
			} else if !os.IsNotExist(e) {
				t.Fatal(e)
			}
		}
		t.Logf("%s: %d bytes, including the WAL and shared memory", label, total)
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	id := func(i int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", i) }
	for i := range 13 {
		exec("INSERT INTO monitor(id,name,target,created_at) VALUES(?,?,?,?)", id(i), fmt.Sprint(i), "https://example.invalid", start)
	}
	for day := range 91 {
		exec(`WITH RECURSIVE r(n) AS (VALUES(0) UNION ALL SELECT n+1 FROM r WHERE n<2879)
            INSERT INTO check_(monitor_id,ts,ok,latency_ms,code)
            SELECT monitor.id,?+n*30,n!=0,100,CASE WHEN n=0 THEN 503 ELSE 200 END FROM r CROSS JOIN monitor`, start+int64(day)*86400)
		if day == 59 || day == 74 || day == 89 || day == 90 {
			measure(fmt.Sprintf("Day %d", day+1))
		}
	}
	now := start + 91*86400 + 1
	series := func() []DayPoint {
		t.Helper()
		s, err := DaySeries(db, id(0), 90, now)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := series()
	for range 2 {
		if err := Prune(db, now, 90); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(before, series()) {
			t.Fatal("availability changed during retention")
		}
		var raw, up, down int
		if err := db.QueryRow("SELECT count(*) FROM check_").Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow("SELECT sum(up),sum(down) FROM day_rollup").Scan(&up, &down); err != nil {
			t.Fatal(err)
		}
		if raw != 90*2880*13 || up != 13*2879 || down != 13 {
			t.Fatal(raw, up, down)
		}
	}
	measure("After two pruning passes")
	exec("PRAGMA wal_checkpoint(TRUNCATE)")
	measure("After checkpoint")
}
