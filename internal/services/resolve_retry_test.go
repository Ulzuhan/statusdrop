package services

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

func TestRecoveryTransitionAfterStorageFailure(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		interruptions            int
		failAgain, exclude, read bool
		expected                 int
	}{
		{name: "healthy", expected: 2},
		{name: "one retry", interruptions: 1, expected: 3},
		{name: "read unavailable", interruptions: 1, read: true, expected: 3},
		{name: "successive retries", interruptions: 2, expected: 4},
		{name: "new failure restarts streak", interruptions: 1, failAgain: true, expected: 4},
		{name: "policy changed while waiting", interruptions: 1, exclude: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := database.Open(filepath.Join(t.TempDir(), "status.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			// TEMP objects belong to a single connection.
			db.SetMaxOpenConns(1)
			m, err := database.CreateMonitor(db, "example", "http", "https://example.org/", 30)
			if err != nil {
				t.Fatal(err)
			}
			p := NewProber(db, 30*time.Second, time.Second, 2, 2, 90)
			notifications := &WebhookNotifier{queue: make(chan WebhookEvent, 16)}
			p.SetNotifier(notifications)
			now := time.Unix(1800000000, 0)
			emit := func(ok bool) {
				now = now.Add(30 * time.Second)
				p.recordOutcome(m, ProbeResult{OK: ok, Code: 200}, now)
			}
			open := func() bool {
				incident, e := database.OpenIncidentForMonitor(db, m.ID)
				if e != nil && !errors.Is(e, sql.ErrNoRows) {
					t.Fatal(e)
				}
				return incident != nil
			}
			emit(false)
			emit(false)
			if !open() {
				t.Fatal("expected an open incident")
			}
			interrupt := "CREATE TEMP TRIGGER transient BEFORE UPDATE OF closed_at ON incident BEGIN SELECT RAISE(FAIL, 'temporary write failure'); END;"
			restore := "DROP TRIGGER transient"
			if tc.read {
				// Shadow the incident table for one lookup without changing the stored row.
				interrupt = "CREATE TEMP TABLE incident(unavailable INTEGER)"
				restore = "DROP TABLE temp.incident"
			}
			for n := 1; n <= 7; n++ {
				if n == 2 && tc.interruptions > 0 {
					if _, err := db.Exec(interrupt); err != nil {
						t.Fatal(err)
					}
				}
				emit(true)
				if tc.interruptions > 0 && n == 1+tc.interruptions {
					if _, err := db.Exec(restore); err != nil {
						t.Fatal(err)
					}
					if tc.failAgain {
						emit(false)
					}
					if tc.exclude {
						p.SetAutoResolvePolicy(func(string) bool { return false })
					}
				}
				if want := tc.expected == 0 || n < tc.expected; open() != want {
					t.Fatalf("after success %d expected open=%t", n, want)
				}
			}
			var notices int
			for len(notifications.queue) > 0 {
				if (<-notifications.queue).Event == "incident.closed" {
					notices++
				}
			}
			want := 1
			if tc.exclude {
				want = 0
			}
			if notices != want {
				t.Fatalf("got %d close notifications, want %d", notices, want)
			}
		})
	}
}
