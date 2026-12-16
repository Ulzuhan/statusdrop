package tests

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
	"github.com/Ulzuhan/statusdrop/internal/spaces"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorkspaceHTTP(t *testing.T) {
	fp := newFakeProvider(t)
	classic, cfg, db := oidcRouter(t, fp, "ops-admins", "users")
	if rec := authed(t, classic, "GET", "/api/spaces", ""); rec.Code != 404 {
		t.Fatal(rec.Code)
	}
	cfg.Workspaces = true
	cfg.FooterLinks = true
	s, e := spaces.Open(cfg.DBPath + ".spaces.db")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	router := handlers.NewRouterWithSpaces(cfg, db, auth.NewAuthService(cfg, db), nil, s)
	call := func(cookie, path, body string, status int) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		if body != "" && body != "no-media" {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-StatusDrop", "1")
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %d, expected %d: %.150s", path, w.Code, status, w.Body.String())
		}
		return w.Body.String()
	}
	call("", "/app", "", 303)
	call("", "/api/spaces", "", 401)
	call("", "/api/spaces/x", "", 401)
	call("", "/api/spaces/x/monitor", "{}", 401)
	call("", "/s/x", "", 404)
	call("", "/?sso=1", "", 302)
	call("", "/", "", 200)
	fp.groups = []string{"users"}
	cookie := loginFlow(t, router, fp)
	call(cookie, "/admin", "", 403)
	for _, lang := range []string{"es", "en", "fr", "de"} {
		for _, path := range []string{"/", "/app"} {
			body := call(cookie, path+"?lang="+lang+"&kc_theme=dark", "", 200)
			prefs := "?kc_theme=dark&amp;lang=" + lang
			for _, want := range []string{
				`lang="` + lang + `"`,
				`href="/app` + prefs + `" class="kn-brand"`,
				`href="/app` + prefs + `" class="kc-switcher-link"`,
				`href="/` + prefs + `"><svg`,
			} {
				if !strings.Contains(body, want) {
					t.Fatalf("%s (%s) missing %s", path, lang, want)
				}
			}
		}
	}
	call(cookie, "/api/spaces", "no-media", 415)
	call(cookie, "/api/spaces", `{"unexpected":true}`, 422)
	call(cookie, "/api/spaces", `{}`, 422)
	var result struct{ Created string }
	if err := json.Unmarshal([]byte(call(cookie, "/api/spaces", `{"personal":true}`, 200)), &result); err != nil || result.Created == "" {
		t.Fatal(err)
	}
	id := result.Created
	path := "/api/spaces/" + id
	call(cookie, "/api/spaces", "", 200)
	call("", "/team/"+id, "", 200)
	call("", "/s/"+id, "", 200)
	call("", "/s/"+id+"/feed.xml", "", 404)
	call("", "/api/boards/public/"+id, "", 404)
	call("", "/api/boards/team/"+id, "", 401)
	call(cookie, "/api/boards/evil/"+id, "", 404)
	call(cookie, "/api/boards/team/"+id, "", 200)
	call(cookie, path+"/monitor", "no-media", 415)
	call(cookie, path+"/monitor", `{"name":"A","target":"https://host.example/hidden","interval":60}`, 204)
	call(cookie, path+"/monitor", "{}", 409)
	var board spaces.Board
	if err := json.Unmarshal([]byte(call(cookie, path+"?days=7", "", 200)), &board); err != nil {
		t.Fatal(err)
	}
	mid := board.Monitors[0].ID
	publish := fmt.Sprintf(`{"revision":1,"audience":"public","selected":["%s"],"name":"Page","confirm":`, mid)
	call(cookie, path+"/page", publish+"false}", 422)
	call(cookie, path+"/page", publish+"true}", 204)
	for i, action := range []string{"incident", "update", "resolve"} {
		call(cookie, path+"/"+action, fmt.Sprintf(`{"revision":%d,"id":"%s","name":"Service & Test"}`, i+2, mid), 204)
	}
	s.EnableMail(true)
	call("", path+"/preview?lang=de&kind=confirm", "", 401)
	call(cookie, path+"/preview?lang=fr&kind=unknown", "", 422)
	if preview := call(cookie, path+"/preview?lang=de&kind=confirm", "", 200); !strings.Contains(preview, "Bestätige") || strings.Contains(preview, "host.example/hidden") {
		t.Fatal("bad mail preview")
	}
	route := "/api/subscriptions/" + id + "/"
	call("", route+"subscribe", "no-media", 415)
	call("", route+"subscribe", `{"lang":"es"}`, 422)
	call("", route+"subscribe", fmt.Sprintf(`{"lang":"es","email":"test@example.org","ids":["%s"],"updates":true}`, mid), 204)
	call("", route+"manage", `{"token":"invalid"}`, 404)
	out := call("", "/api/boards/public/"+id, "", 200)
	if strings.Contains(out, "hidden") || strings.Contains(out, "settings") {
		t.Fatal("private data exposed")
	}
	text := call("", "/s/"+id+"/feed.xml", "", 200)
	var feed struct {
		Entries []struct {
			Title string `xml:"title"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal([]byte(text), &feed); err != nil || len(feed.Entries) != 3 {
		t.Fatal(text, err)
	}
	req := httptest.NewRequest(http.MethodPost, path+"/pause", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://other.example")
	req.Header.Set("Cookie", cookie)
	r := httptest.NewRecorder()
	router.ServeHTTP(r, req)
	if r.Code != 403 {
		t.Fatal(r.Code)
	}
	design := fmt.Sprintf(`{"id":"confirm","revision":5,"name":"Public page","lang":"es","selected":["%s"],"design":{"slug":"public-page","theme":"dark","accent":"#abcdef","cover":"orbit","days":7,"groups":[{"name":"Services","items":[{"id":"%s","name":"Example"}]}]}}`, mid, mid)
	call("", path+"/design", design, 401)
	call(cookie, path+"/design-preview", design, 200)
	call(cookie, path+"/design", design, 204)
	call(cookie, path+"/design", design, 409)
	call(cookie, path+"/design-preview", design, 409)
	call("", "/s/public-page", "", 200)
	call("", "/team/public-page", "", 404)
	call("", "/s/public-page/feed.xml", "", 200)
	short := call("", "/api/boards/public/public-page", "", 200)
	if !strings.Contains(short, `"days":7`) || !strings.Contains(short, "Example") || strings.Contains(short, "hidden") {
		t.Fatal("unexpected public design")
	}
	fp.mu.Lock()
	fp.groups = nil
	fp.mu.Unlock()
	call(cookie, path, "", 401)
	call("", "/api/boards/public/"+id, "", 200)
}
