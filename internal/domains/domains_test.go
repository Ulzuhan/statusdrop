package domains

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	_ "modernc.org/sqlite"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fake struct {
	valid, broken, down, delFail bool
	count, deleted               int
	name, tls, dns               string
	q                            Quota
}

func (f *fake) Owns(context.Context, Binding) (bool, error)         { return f.valid, nil }
func (f *fake) Destination(context.Context, string) (string, error) { return f.dns, nil }
func (f *fake) Capacity(context.Context) (Quota, error) {
	if f.down {
		return Quota{}, errProvider
	}
	return f.q, nil
}
func (f *fake) Create(_ context.Context, h string) (string, error) {
	f.count++
	return "remote-" + h, nil
}
func (f *fake) Status(context.Context, Binding) (string, string, error) { return f.name, f.tls, nil }
func (f *fake) Probe(context.Context, Binding) error {
	if f.broken {
		return errProvider
	}
	return nil
}
func (f *fake) Delete(context.Context, Binding) error {
	if f.delFail {
		return errProvider
	}
	f.deleted++
	return nil
}

func setup(t *testing.T) (*Manager, *fake) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if _, err = db.Exec("CREATE TABLE space(id TEXT PRIMARY KEY,owner TEXT); CREATE TABLE scope(space_id TEXT,published INTEGER);"); err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 12; n++ {
		key := fmt.Sprint(n)
		if _, err = db.Exec("INSERT INTO space VALUES(?,?)", key, "user"+key); err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec("INSERT INTO scope VALUES(?,1)", key); err != nil {
			t.Fatal(err)
		}
	}
	f := &fake{q: Quota{HardCap: 50000, Allocated: 100}, tls: "active", name: "active"}
	m, err := New(db, f, "pages.example.net", "example.net", map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	return m, f
}
func must(t *testing.T, m *Manager, id string, c *Command) State {
	t.Helper()
	s, e := m.Do(t.Context(), "user"+id, id, c)
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestNormalize(t *testing.T) {
	for _, host := range []string{"example.com", "example.co.uk", "https://s.example.com", "127.0.0.1", "s.example.com:80", "*.example.com", "a.b.example.com/", "s..test.com", strings.Repeat("z", 64) + ".example.com", "a.b.123"} {
		if _, e := Normalize(host); e == nil {
			t.Errorf("accepted %q", host)
		}
	}
	if host, e := Normalize(" Status.BÜCHER.de. "); e != nil || host != "status.xn--bcher-kva.de" {
		t.Fatal(host, e)
	}
}
func TestStateMachine(t *testing.T) {
	m, f := setup(t)
	ctx := t.Context()
	host := "status.example.org"
	m.grants["0"], m.grants["1"] = host, host
	if _, e := m.Do(ctx, "user1", "0", nil); e != ErrDenied {
		t.Fatal(e)
	}
	if _, e := m.Do(ctx, "user0", "0", &Command{Action: "start", Host: "s.example.net"}); e != ErrTaken {
		t.Fatal(e)
	}
	s := must(t, m, "0", &Command{Action: "start", Host: host})
	if s.Token == "" || s.Stage != "txt" {
		t.Fatal(s)
	}
	other := must(t, m, "1", &Command{Action: "start", Host: host})
	if other.Token == s.Token {
		t.Fatal("reused proof")
	}
	if _, e := m.Do(ctx, "user0", "0", &Command{Action: "check", Revision: s.Revision, Simulation: "verify"}); e != ErrInput {
		t.Fatal("live simulation", e)
	}
	if _, e := m.Do(ctx, "user0", "0", &Command{Action: "remove"}); e != ErrStale {
		t.Fatal("missing revision", e)
	}
	advance := func(stage, issue string) {
		t.Helper()
		s = must(t, m, "0", &Command{Action: "check", Revision: s.Revision})
		if s.Stage != stage || s.Issue != issue {
			t.Fatalf("got %s %s, expected %s %s", s.Stage, s.Issue, stage, issue)
		}
		if stage != "ready" {
			if _, _, err := m.Resolve(host, false); err == nil {
				t.Fatal("published too early")
			}
		}
	}
	advance("txt", "miss")
	f.valid = true
	f.down = true
	advance("txt", "api")
	f.down = false
	f.q.Used = 100
	advance("txt", "quota")
	if f.count != 0 {
		t.Fatal("created before validation")
	}
	f.q.Used = 99
	advance("dns", "")
	if x := must(t, m, "1", &Command{Action: "check", Revision: other.Revision}); x.Issue != "taken" {
		t.Fatal(x)
	}
	if s.Token != "" || f.count != 1 {
		t.Fatal("ownership or double billing")
	}
	advance("dns", "pending")
	f.dns = "elsewhere.example.com"
	advance("dns", "wrong")
	f.dns = m.target
	f.tls = "pending_validation"
	advance("issuing", "")
	f.tls = "validation_failed"
	advance("issuing", "blocked")
	f.tls = "active"
	f.name = "pending"
	advance("validating", "")
	f.name = "active"
	f.broken = true
	advance("routing", "origin")
	f.broken = false
	advance("ready", "")
	if id, _, e := m.Resolve("Status.Example.Org:443", false); e != nil || id != "0" {
		t.Fatal(id, e)
	}
	if _, _, e := m.Resolve("other.example.org", false); e == nil {
		t.Fatal("unbound")
	}
	if _, e := m.db.Exec("UPDATE scope SET published=0 WHERE space_id='0'"); e != nil {
		t.Fatal(e)
	}
	if _, _, e := m.Resolve(host, false); e == nil {
		t.Fatal("unpublished")
	}
	if _, e := m.db.Exec("UPDATE scope SET published=1"); e != nil {
		t.Fatal(e)
	}
	f.dns = ""
	advance("dns", "lost")
	f.valid = false
	f.dns = m.target
	advance("reverify", "miss")
	f.valid = true
	advance("dns", "")
	advance("ready", "")
	f.delFail = true
	s = must(t, m, "0", &Command{Action: "remove", Revision: s.Revision})
	if s.Stage != "removing" {
		t.Fatal(s)
	}
	if _, _, e := m.Resolve(host, false); e == nil {
		t.Fatal("still live")
	}
	f.delFail = false
	s = must(t, m, "0", &Command{Action: "remove", Revision: s.Revision})
	if s.Stage != "new" || f.deleted != 1 {
		t.Fatal(s)
	}
}
func TestPilotLimitAndExpiry(t *testing.T) {
	m, f := setup(t)
	f.valid = true
	for i := 0; i < 11; i++ {
		id := fmt.Sprint(i)
		m.grants[id] = "p" + id + ".example.org"
		s := must(t, m, id, &Command{Action: "start", Host: m.grants[id]})
		s = must(t, m, id, &Command{Action: "check", Revision: s.Revision})
		if (i == 10) != (s.Issue == "quota") {
			t.Fatal(i, s)
		}
	}
	if f.count != 10 {
		t.Fatal(f.count)
	}
	b, err := m.read("0")
	if err != nil {
		t.Fatal(err)
	}
	b.Created = time.Now().Add(-49 * time.Hour).Unix()
	if e := m.reconcile(t.Context(), &b); e != nil || b.Stage != "new" || f.deleted != 1 {
		t.Fatal(e, b)
	}
}
func TestProviderContract(t *testing.T) {
	const host = "s.example.org"
	const id = "0123456789abcdef0123456789abcdef"
	var invalid bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer placeholder" {
			t.Error("auth")
		}
		result := any(cfHost{ID: id, Hostname: host, Status: "active"})
		switch r.Method + " " + r.URL.Path {
		case "GET /quota":
			if invalid {
				result = map[string]int{"allocated": 100}
			} else {
				result = Quota{Used: 3, Allocated: 100, HardCap: 50000}
			}
		case "GET /fallback_origin":
		case "GET /":
			if r.URL.Query().Get("hostname") != host {
				t.Error("missing query")
			}
			result = []cfHost{}
		case "POST /":
			var req struct {
				Hostname string
				SSL      struct{ Type, Method string }
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || req.Hostname != host || req.SSL.Method != "http" || req.SSL.Type != "dv" {
				t.Error("invalid payload")
			}
		case "GET /" + id, "DELETE /" + id:
		default:
			t.Error(r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": result})
	}))
	defer server.Close()
	c := cloudflare{base: server.URL, client: server.Client(), token: "placeholder"}
	ctx := t.Context()
	if q, e := c.Capacity(ctx); e != nil || q.Used != 3 {
		t.Fatal(q, e)
	}
	invalid = true
	if _, e := c.Capacity(ctx); !errors.Is(e, errProvider) {
		t.Fatal(e)
	}
	if v, e := c.Create(ctx, host); e != nil || v != id {
		t.Fatal(v, e)
	}
	if e := c.Delete(ctx, Binding{Host: "another.example.org", Remote: id}); e == nil {
		t.Fatal("wrong mapping")
	}
	if e := c.Delete(ctx, Binding{Host: host, Remote: id}); e != nil {
		t.Fatal(e)
	}
}

func TestRequestsDoNotGrantAccess(t *testing.T) {
	m, f := setup(t)
	f.valid = true
	start := &Command{Action: "start", Host: "status.customer.org"}
	for _, cmd := range []*Command{nil, start, {Action: "check"}, {Action: "remove"}} {
		if _, err := m.Do(t.Context(), "user0", "0", cmd); err != ErrDenied {
			t.Fatalf("unapproved access: %v", err)
		}
	}
	m.grants["0"] = "other.customer.org"
	if _, err := m.Do(t.Context(), "user0", "0", start); err != ErrDenied {
		t.Fatalf("unapproved hostname: %v", err)
	}
	m.grants["0"] = start.Host
	s := must(t, m, "0", start)
	m.grants["0"] = "changed.customer.org"
	s = must(t, m, "0", &Command{Action: "check", Revision: s.Revision})
	if f.count != 0 || s.Stage != "txt" {
		t.Fatal("created a provider resource after approval changed")
	}
}
