package services

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

func TestDeploymentWindowBounds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "windows.json")
	p := NewProber(nil, 0, 0, 3, 2, 90)
	p.SetDeploymentFile(path)
	now := time.Unix(200, 0)
	p.now = func() time.Time { return now.Add(3 * time.Second) }
	if p.deploymentFailure("one", now) {
		t.Fatal("missing file excluded a failure")
	}
	for _, tc := range []struct {
		data string
		want bool
	}{
		{`{"one":{"start":200,"end":290}}`, true},
		{`{"one":{"start":202,"end":208}}`, true},
		{`{"two":{"start":200,"end":220}}`, false},
		{`{"one":{"start":200,"end":291}}`, false},
		{`{"one":{"start":180,"end":200}}`, false},
		{`{"one":{"start":204,"end":205}}`, false},
		{`{"one":{"start":201,"end":201}}`, false},
		{`{"one":{"start":201,"end":200}}`, false},
		{`not json`, false},
	} {
		if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		if got := p.deploymentFailure("one", now); got != tc.want {
			t.Errorf("window %s got %v", tc.data, got)
		}
	}
}

func TestDeploymentSkipsOnlyMatchingFailures(t *testing.T) {
	dir := t.TempDir()
	db, err := database.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	makeMonitor := func(name string) *database.Monitor {
		m, err := database.CreateMonitor(db, name, "http", "https://example.org/", 30)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	a, b := makeMonitor("A"), makeMonitor("B")
	p := NewProber(db, 0, 0, 2, 1, 90)
	path := filepath.Join(dir, "windows.json")
	p.SetDeploymentFile(path)
	begin := time.Now().Unix() - 300
	if err := os.WriteFile(path, fmt.Appendf(nil, `{"%s":{"start":%d,"end":%d}}`, a.ID, begin, begin+90), 0600); err != nil {
		t.Fatal(err)
	}
	check := func(m *database.Monitor, offset int64, ok bool) {
		ts := time.Unix(begin+offset, 0)
		p.now = func() time.Time { return ts.Add(3 * time.Second) }
		p.inFlight[m.ID] = true
		p.recordOutcome(m, ProbeResult{OK: ok}, ts)
		if p.inFlight[m.ID] || !p.lastRun[m.ID].Equal(ts) {
			t.Fatal("check was not rescheduled")
		}
	}
	assertCounts := func(m *database.Monitor, n int, open bool) {
		rows, err := database.ListChecksForMonitor(db, m.ID, 20)
		if err != nil || len(rows) != n {
			t.Fatalf("wrong number of samples %d, want %d: %v", len(rows), n, err)
		}
		inc, err := database.OpenIncidentForMonitor(db, m.ID)
		if (err != nil && !errors.Is(err, sql.ErrNoRows)) || (inc != nil) != open {
			t.Fatalf("open incident expected %v: %v", open, err)
		}
	}
	check(a, 0, true)
	for _, s := range []int64{30, 60} {
		check(a, s, false)
		check(b, s, false)
	}
	assertCounts(a, 1, false)
	assertCounts(b, 2, true)
	check(a, 90, false)
	assertCounts(a, 2, false)
	check(a, 120, false)
	assertCounts(a, 3, true)
	check(a, 150, true)
	assertCounts(a, 4, false)
}
