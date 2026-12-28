package spaces

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

func TestWorkspaceRangePlan(t *testing.T) {
	s := store(t)
	rows, err := s.db.Query("EXPLAIN QUERY PLAN "+sampleRange, "monitor", 0, 86400)
	must(t, err)
	defer rows.Close()
	var plan string
	for rows.Next() {
		var a, b, c int
		var detail string
		must(t, rows.Scan(&a, &b, &c, &detail))
		plan += detail + "\n"
	}
	must(t, rows.Err())
	if strings.Contains(plan, "TEMP B-TREE") || !strings.Contains(plan, "COVERING INDEX idx_check_monitor_ts_covering") {
		t.Fatal(plan)
	}
}

func TestWorkspaceAggregationAndRetention(t *testing.T) {
	f := newAlerts(t)
	now := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC).Unix()
	start := now/86400*86400 - 6*86400
	for _, p := range []struct {
		delta int64
		ok    bool
		ms    int
	}{
		{-1, true, 11}, {0, true, 23}, {86399, true, 48}, {86400, false, 999}, {86400, true, 33}, {now - start, true, 20}, {now - start + 1, false, 0},
	} {
		must(t, database.RecordCheck(f.db, f.public, start+p.delta, p.ok, p.ms, 200, ""))
	}
	must(t, database.RecordCheck(f.db, f.private, start, true, 9999, 200, ""))
	_, err := f.db.Exec("INSERT INTO day_rollup(monitor_id,day,up,down) VALUES(?,date(?,'unixepoch'),7,2)", f.public, start)
	must(t, err)
	view := func(tx *sql.Tx, b Board, n int) Service {
		t.Helper()
		s := Service{ID: f.public, Points: make([]Point, n)}
		q, err := tx.Prepare(sampleRange)
		must(t, err)
		defer q.Close()
		must(t, history(context.Background(), tx, q, &s, &b))
		return s
	}
	ctx := context.Background()
	begin := func() *sql.Tx { tx, e := f.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true}); must(t, e); return tx }
	tx := begin()
	defer tx.Rollback()
	b := Board{Now: now, Days: 7, Step: 86400, Start: start}
	v := view(tx, b, 7)
	if v.Up != 11 || v.Down != 3 || v.Points[0] != (Point{9, 2, 35}) || v.Points[1] != (Point{1, 1, 33}) || v.Points[6] != (Point{1, 0, 20}) {
		t.Fatal(v)
	}
	// The snapshot must not prevent writes or mix a new rollup with old rows.
	must(t, database.Prune(f.db, now, 1))
	still := view(tx, b, 7)
	if still.Up != v.Up || still.Down != v.Down || still.Points[0] != v.Points[0] {
		t.Fatal(still)
	}
	must(t, tx.Commit())
	tx = begin()
	defer tx.Rollback()
	after := view(tx, b, 7)
	if after.Up != v.Up || after.Down != v.Down || after.Points[0] != (Point{9, 2, 0}) {
		t.Fatal(after)
	}
	daily := view(tx, Board{Days: 1, Start: now - 86400 + 1, Now: now, Step: 1800}, 48)
	if daily.Up != 1 || daily.Down != 0 || daily.Points[47].MS != 20 {
		t.Fatal(daily)
	}
}

func TestWorkspaceReadsRespectCancellation(t *testing.T) {
	f := newAlerts(t)
	for range cap(f.readers) {
		f.readers <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := f.SnapshotContext(ctx, owner, f.id, "owner", 90)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	for range cap(f.readers) {
		<-f.readers
	}
	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	_, err = f.SnapshotContext(ctx, owner, f.id, "owner", 90)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	_, err = f.SnapshotContext(context.Background(), foreign, f.id, "team", 30)
	expect(t, err, ErrDenied)
	b, err := f.SnapshotContext(context.Background(), User{}, f.id, "public", 30)
	must(t, err)
	if len(f.readers) != 0 || len(b.Monitors) != 1 || b.Settings != nil || b.Monitors[0].Target != "" || b.Monitors[0].Interval != 0 || len(b.Monitors[0].Checks) != 0 {
		t.Fatal("reader or private fields leaked")
	}
}
