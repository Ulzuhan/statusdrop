package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/domains"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
	"github.com/Ulzuhan/statusdrop/internal/spaces"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fixtureDomains struct{}

func (fixtureDomains) Owns(context.Context, domains.Binding) (bool, error) { return true, nil }
func (fixtureDomains) Destination(context.Context, string) (string, error) {
	return "pages.example.net", nil
}
func (fixtureDomains) Capacity(context.Context) (domains.Quota, error) {
	return domains.Quota{Allocated: 100, HardCap: 50000}, nil
}
func (fixtureDomains) Create(_ context.Context, h string) (string, error) { return h, nil }
func (fixtureDomains) Status(context.Context, domains.Binding) (string, string, error) {
	return "active", "active", nil
}
func (fixtureDomains) Probe(context.Context, domains.Binding) error  { return nil }
func (fixtureDomains) Delete(context.Context, domains.Binding) error { return nil }

func TestPublicDomainBoundary(t *testing.T) {
	fp := newFakeProvider(t)
	_, cfg, db := oidcRouter(t, fp, "ops-admins", "users")
	cfg.Workspaces = true
	store, e := spaces.Open(cfg.DBPath + ".spaces.db")
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	cfg.DomainContact = "sales@example.org"
	cfg.DomainGrants = map[string]string{}
	manager, e := domains.New(store.ProbeDB().DB, fixtureDomains{}, "pages.example.net", "example.net", cfg.DomainGrants)
	if e != nil {
		t.Fatal(e)
	}
	owner := handlers.NewRouterWithDomains(cfg, db, auth.NewAuthService(cfg, db), nil, store, manager)
	public := handlers.NewPublicDomains(cfg, store, manager)
	fp.groups = []string{"users"}
	cookie := loginFlow(t, owner, fp)
	call := func(h http.Handler, host, path, body string, want int) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Cookie", cookie)
		if host != "" {
			req.Host = host
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-StatusDrop", "1")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s %d want %d: %.140s", host, path, w.Code, want, w.Body.String())
		}
		if host != "" && w.Header().Get("Set-Cookie") != "" {
			t.Fatal("shared session")
		}
		return w.Body.String()
	}
	requests := handlers.NewRouterWithSpaces(cfg, db, auth.NewAuthService(cfg, db), nil, store)
	var ids []string
	for _, name := range []string{"alpha", "beta"} {
		host := name + ".example.org"
		var created struct{ Created string }
		raw := call(owner, "", "/api/spaces", `{"name":"`+name+`"}`, 200)
		if err := json.Unmarshal([]byte(raw), &created); err != nil {
			t.Fatal(err)
		}
		id := created.Created
		ids = append(ids, id)
		path := "/api/spaces/" + id
		for _, router := range []http.Handler{requests, owner} {
			resp := call(router, "", path, "", 200)
			if !strings.Contains(resp, `"domainContact":"sales@example.org"`) || strings.Contains(resp, "domainHost") {
				t.Fatal("expected a quote only")
			}
			call(router, "", path+"/domain", "", 404)
			call(router, "", path+"/domain", `{"action":"start","host":"`+host+`"}`, 404)
		}
		cfg.DomainGrants[id] = host
		if resp := call(owner, "", path, "", 200); !strings.Contains(resp, `"domainHost":"`+host+`"`) || strings.Contains(resp, "domainContact") {
			t.Fatal("expected approved hostname only")
		}
		call(owner, "", path+"/domain", `{"action":"start","host":"`+host+`"}`, 422)
		call(owner, "", path+"/monitor", `{"name":"`+name+`","target":"https://fixture.example/hidden","interval":60}`, 204)
		var snapshot spaces.Board
		if e = json.Unmarshal([]byte(call(owner, "", path, "", 200)), &snapshot); e != nil {
			t.Fatal(e)
		}
		call(owner, "", path+"/page", fmt.Sprintf(`{"revision":1,"audience":"public","selected":["%s"],"name":"%s","confirm":true}`, snapshot.Monitors[0].ID, name), 204)
		call(owner, "", path+"/domain", `{"action":"start","host":"other.example.org"}`, 404)
		var state domains.State
		change := func(action string) {
			payload, _ := json.Marshal(domains.Command{Action: action, Revision: state.Revision, Host: host})
			if err := json.Unmarshal([]byte(call(owner, "", path+"/domain", string(payload), 200)), &state); err != nil {
				t.Fatal(err)
			}
		}
		change("start")
		call(public, host, "/", "", 404)
		change("check")
		call(public, host, "/", "", 404)
		call(public, host, domains.ProbePath, "", 200)
		change("check")
		if !strings.Contains(call(public, host, "/", "", 200), id) {
			t.Fatal("missing identity")
		}
		call(public, host, "/feed.xml", "", 200)
		result := call(public, host, "/api/boards/public/"+id, "", 200)
		if strings.Contains(result, "domainContact") || strings.Contains(result, "domainHost") || strings.Contains(result, "hidden") || !strings.Contains(result, name) {
			t.Fatal(result)
		}
		call(owner, "", path+"/domain", "", 200)
	}
	for _, path := range []string{"/app", "/admin", "/auth/me", "/api/spaces", "/team/" + ids[0], "/api/boards/team/" + ids[0], "/api/boards/public/" + ids[1], "/api/status.json", "/s/" + ids[0]} {
		call(public, "alpha.example.org", path, "", 404)
	}
	call(public, "alpha.example.org", "/api/subscriptions/"+ids[1]+"/subscribe", "{}", 404)
	call(public, "alpha.example.org", "/api/subscriptions/"+ids[0]+"/manage", "{}", 404)
	call(public, "unbound.example.org", "/", "", 404)
}
