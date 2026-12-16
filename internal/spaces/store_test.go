package spaces

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func expect(t *testing.T, e, want error) {
	t.Helper()
	if !errors.Is(e, want) {
		t.Fatalf("got %v, want %v", e, want)
	}
}
func store(t *testing.T) *Store {
	t.Helper()
	s, e := Open(filepath.Join(t.TempDir(), "workspaces.db"))
	must(t, e)
	t.Cleanup(func() { s.Close() })
	return s
}

var owner = User{"issuer:1", "one@example.org"}
var reader = User{"issuer:2", "two@example.org"}
var foreign = User{"issuer:3", "three@example.org"}

func TestIsolationMembershipAndPrivacy(t *testing.T) {
	s := store(t)
	id, e := s.Create(owner, "Studio", false)
	must(t, e)
	other, e := s.Create(foreign, "", true)
	must(t, e)
	personal, e := s.Create(foreign, "", true)
	must(t, e)
	if personal != other {
		t.Fatal("duplicate personal space")
	}
	if _, e = s.Create(reader, " ", false); e != ErrInput {
		t.Fatal(e)
	}
	view := func(u User, role string, expected error) *Board {
		t.Helper()
		v, e := s.Snapshot(u, id, role, 1)
		expect(t, e, expected)
		return v
	}
	view(User{}, "public", ErrDenied)
	view(foreign, "owner", ErrDenied)
	view(reader, "team", ErrDenied)
	view(User{}, "team", ErrDenied)
	view(owner, "bad", ErrInput)
	_, e = s.Snapshot(owner, id, "owner", 6)
	expect(t, e, ErrInput)
	_, e = s.Snapshot(owner, "no", "public", 1)
	expect(t, e, ErrDenied)
	rev := 0
	change := func(action string, c Change, want error) {
		t.Helper()
		c.Revision = rev
		expect(t, s.Change(owner, id, action, c), want)
		if want == nil {
			rev++
		}
	}
	change("rename", Change{}, ErrInput)
	change("rename", Change{Name: "Team"}, nil)
	change("unknown", Change{}, ErrInput)
	expect(t, s.Change(User{}, id, "rename", Change{}), ErrDenied)
	expect(t, s.Change(foreign, id, "rename", Change{}), ErrDenied)
	expect(t, s.Change(owner, id, "rename", Change{}), ErrConflict)
	add := Change{Name: "Site", Target: "https://service.example/secret-origin", Interval: 60}
	for _, target := range []string{"", "http://test.example", "https://admin:pass@test.example", "https://127.0.0.1", "https://[::1]", "https://foo.local", "https://foo.localhost", "https://test.example:81", "https://service.example?q=1", "https://a..com", "https://inv_alid.net", "https://test.example/#fragment"} {
		v := add
		v.Target = target
		change("monitor", v, ErrInput)
	}
	change("monitor", add, nil)
	change("monitor", add, ErrInput)
	change("monitor", Change{Name: "Payroll", Target: "https://internal.example", Interval: 30}, nil)
	own := view(owner, "owner", nil)
	if len(own.Monitors) != 2 || own.Name != "Team" {
		t.Fatal(own)
	}
	a, b := own.Monitors[0].ID, own.Monitors[1].ID
	add.ID = a
	add.Name = "Site 2"
	change("monitor", add, nil)
	change("monitor", Change{ID: "bad"}, ErrDenied)
	change("pause", Change{ID: a}, nil)
	if view(owner, "owner", nil).Monitors[0].Active {
		t.Fatal("not paused")
	}
	change("resume", Change{ID: a}, nil)
	change("page", Change{}, ErrInput)
	change("page", Change{Name: "test", Audience: "invalid"}, ErrInput)
	pick := Change{Name: "Public", Audience: "public", Selected: []string{a}}
	change("page", pick, ErrPublish)
	view(User{}, "public", ErrDenied)
	pick.Confirm = true
	change("page", pick, nil)
	change("page", Change{Name: "Private", Audience: "team", Selected: []string{a, b}}, nil)
	pick.Selected = []string{a, a}
	change("page", pick, ErrInput)
	pick.Selected = []string{a, "bad"}
	change("page", pick, ErrDenied)
	expect(t, s.Change(foreign, other, "page", Change{Name: "x", Audience: "team", Selected: []string{a}}), ErrDenied)
	for _, action := range []string{"monitor", "pause", "resume", "resolve", "incident", "update"} {
		expect(t, s.Change(foreign, other, action, Change{ID: a}), ErrDenied)
	}
	now := time.Now().Unix()
	must(t, database.RecordCheck(s.ProbeDB(), a, now-500, true, 33, 200, ""))
	must(t, database.RecordCheck(s.db, a, now-100, false, 43, 503, "secret probe error"))
	_, e = s.db.Exec("INSERT INTO day_rollup VALUES(?,date('now','-5 days'),40,2,150)", a)
	must(t, e)
	change("resolve", Change{ID: a}, ErrConflict)
	change("incident", Change{ID: a}, ErrInput)
	change("incident", Change{ID: a, Name: "Delay"}, nil)
	change("incident", Change{ID: b, Name: "Pay issue"}, nil)
	actual, err := database.OpenIncidentForMonitor(s.db, b)
	must(t, err)
	if s.CanAutoResolve(actual.ID) || !s.CanAutoResolve("automatic") {
		t.Fatal("wrong recovery policy")
	}
	change("incident", Change{ID: a, Name: "Again"}, ErrConflict)
	change("update", Change{ID: a, Name: "Restoring"}, nil)
	change("resolve", Change{ID: a}, nil)
	pub := view(User{}, "public", nil)
	encoded, _ := json.Marshal(pub)
	for _, secret := range []string{"target", "secret", "Payroll", "Pay issue", "interval", "checks", "settings", "Private", "example.org"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatal(secret)
		}
	}
	if len(pub.Monitors) != 1 || pub.Monitors[0].Up != 1 || pub.Monitors[0].Down != 1 || pub.Monitors[0].Issues[0].Closed == 0 || pub.Monitors[0].Issues[0].Updates[0].Message != "Restoring" {
		t.Fatal(string(encoded))
	}
	for _, d := range []int{7, 30, 90} {
		span, e := s.Snapshot(owner, id, "owner", d)
		must(t, e)
		m := span.Monitors[0]
		if m.Up != 41 || m.Down != 3 || len(m.Points) != d || len(m.Checks) != 2 || m.P95 != 33 {
			t.Fatal(m)
		}
	}
	change("invite", Change{Email: owner.Email}, ErrInput)
	change("invite", Change{Email: "invalid"}, ErrInput)
	change("invite", Change{Email: reader.Email}, nil)
	change("invite", Change{Email: reader.Email}, ErrInput)
	ls, e := s.List(reader)
	must(t, e)
	if len(ls) != 1 || ls[0].Role != "pending" {
		t.Fatal(ls)
	}
	view(reader, "team", ErrDenied)
	expect(t, s.Change(foreign, id, "accept", Change{}), ErrDenied)
	expect(t, s.Change(User{reader.ID, ""}, id, "accept", Change{}), ErrDenied)
	must(t, s.Change(reader, id, "accept", Change{}))
	rev++
	expect(t, s.Change(reader, id, "accept", Change{}), ErrDenied)
	ls, e = s.List(reader)
	must(t, e)
	if ls[0].Role != "member" {
		t.Fatal(ls)
	}
	shared := view(User{reader.ID, "new@example.org"}, "team", nil)
	if len(shared.Monitors) != 2 || shared.Settings != nil || shared.Monitors[0].Target != "" {
		t.Fatal(shared)
	}
	view(reader, "owner", ErrDenied)
	expect(t, s.Change(reader, id, "resume", Change{ID: b}), ErrDenied)
	change("remove", Change{ID: "bad"}, ErrDenied)
	change("remove", Change{ID: view(owner, "owner", nil).Settings.Members[0].ID}, nil)
	view(reader, "team", ErrDenied)
	change("invite", Change{Email: reader.Email}, nil)
	_, e = s.db.Exec("UPDATE reader SET expires=0")
	must(t, e)
	expect(t, s.Change(reader, id, "accept", Change{}), ErrDenied)
	change("page", Change{Name: "Off", Audience: "public"}, nil)
	view(User{}, "public", ErrDenied)
	if view(owner, "owner", nil).Monitors[0].Down != 1 {
		t.Fatal("history changed")
	}
}

func TestWorkspaceConcurrencyQuotasAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spaces.db")
	s, e := Open(path)
	must(t, e)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if _, err := s.Create(owner, "", true); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	list, e := s.List(owner)
	must(t, e)
	if len(list) != 1 {
		t.Fatal(list)
	}
	id := list[0].ID
	for i := range 6 {
		_, err := s.Create(owner, "Team", false)
		if i == 5 {
			expect(t, err, ErrLimit)
		} else {
			must(t, err)
		}
	}
	for i := range 21 {
		err := s.Change(owner, id, "monitor", Change{Revision: i, Name: fmt.Sprint(i), Target: "https://e.example", Interval: 60})
		if i == 20 {
			expect(t, err, ErrLimit)
		} else {
			must(t, err)
		}
	}
	must(t, s.Close())
	s, e = Open(path)
	must(t, e)
	defer s.Close()
	board, e := s.Snapshot(owner, id, "owner", 30)
	must(t, e)
	if len(board.Monitors) != 20 {
		t.Fatal("restart lost monitors")
	}
}
func TestLegacyStoreRemainsUntouched(t *testing.T) {
	path := filepath.Join(t.TempDir(), "statusdrop.db")
	db, e := database.Open(path)
	must(t, e)
	now := time.Now().Unix()
	for i := range 13 {
		m, e := database.CreateMonitorWithVisibility(db, fmt.Sprint(i), "http", "https://test.example", 60, map[bool]int{true: 1}[i < 7])
		must(t, e)
		must(t, database.RecordCheck(db, m.ID, now-15, true, 42, 200, ""))
		_, e = database.CreateIncidentStrict(db, m.ID, "History", now-1)
		must(t, e)
		_, e = db.Exec("INSERT INTO day_rollup VALUES(?,date('now','-5 days'),4,1,50)", m.ID)
		must(t, e)
	}
	digest := func() string {
		var buf strings.Builder
		for _, table := range []string{"monitor", "check_", "incident", "day_rollup"} {
			rows, e := db.Query("SELECT * FROM " + table + " ORDER BY rowid")
			must(t, e)
			cols, e := rows.Columns()
			must(t, e)
			for rows.Next() {
				row := make([]any, len(cols))
				p := make([]any, len(row))
				for i := range p {
					p[i] = &row[i]
				}
				must(t, rows.Scan(p...))
				out, e := json.Marshal(row)
				must(t, e)
				buf.Write(out)
			}
			must(t, rows.Err())
			rows.Close()
		}
		return buf.String()
	}
	before := digest()
	must(t, db.Close())
	db, e = database.Open(path)
	must(t, e)
	defer db.Close()
	s, e := Open(path + ".spaces.db")
	must(t, e)
	defer s.Close()
	id, e := s.Create(owner, "", true)
	must(t, e)
	must(t, s.Change(owner, id, "monitor", Change{Name: "External", Target: "https://new.example", Interval: 30}))
	if before != digest() {
		t.Fatal("legacy data changed")
	}
	pub, e := database.ListPublicMonitors(db)
	must(t, e)
	if len(pub) != 7 {
		t.Fatal("visibility changed")
	}
	if _, err := Open(path); err == nil {
		t.Fatal("accepted legacy monitor store")
	}
}

func TestFreshnessWithoutChangingAccessOrHistory(t *testing.T) {
	s := store(t)
	id, err := s.Create(owner, "Coverage", false)
	must(t, err)
	must(t, s.Change(owner, id, "monitor", Change{Name: "Web", Target: "https://web.example/", Interval: 120}))
	initial, err := s.Snapshot(owner, id, "owner", 1)
	must(t, err)
	m := initial.Monitors[0]
	if m.Stale || m.Last != 0 {
		t.Fatal("unmeasured monitor reported as stale")
	}
	for i, audience := range []string{"public", "team"} {
		must(t, s.Change(owner, id, "page", Change{Revision: i + 1, Name: "Coverage", Audience: audience, Selected: []string{m.ID}, Confirm: true}))
	}
	now := time.Now().Unix()
	if database.CheckStale(now, now-359, 120) || !database.CheckStale(now, now-360, 120) {
		t.Fatal("incorrect stale boundary")
	}
	must(t, database.RecordCheck(s.ProbeDB(), m.ID, now-361, true, 10, 200, ""))
	for _, audience := range []string{"owner", "public", "team"} {
		b, e := s.Snapshot(owner, id, audience, 1)
		must(t, e)
		v := b.Monitors[0]
		if !v.Stale || v.Up != 1 || v.Down != 0 || len(v.Issues) != 0 {
			t.Fatal("missing coverage must not count as downtime")
		}
		if audience != "owner" && (v.Interval != 0 || v.Target != "" || len(v.Checks) > 0) {
			t.Fatal("private details visible")
		}
	}
	must(t, s.Change(owner, id, "pause", Change{Revision: 3, ID: m.ID}))
	b, e := s.Snapshot(owner, id, "team", 1)
	must(t, e)
	if b.Monitors[0].Stale {
		t.Fatal("a paused monitor is not late")
	}
	must(t, s.Change(owner, id, "resume", Change{Revision: 4, ID: m.ID}))
	must(t, database.RecordCheck(s.ProbeDB(), m.ID, now, true, 12, 200, ""))
	b, e = s.Snapshot(owner, id, "public", 1)
	must(t, e)
	if b.Monitors[0].Stale || b.Monitors[0].Up != 2 {
		t.Fatal("fresh sample did not restore coverage")
	}
}
