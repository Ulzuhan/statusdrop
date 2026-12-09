package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
)

func chromeRouter(t *testing.T, family bool) http.Handler {
	t.Helper()
	cfg := config.Load()
	cfg.DevMode = true
	cfg.FooterLinks = family
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db))
}

func getBody(t *testing.T, r http.Handler, path string, cookie *http.Cookie) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", path, rec.Code)
	}
	return rec.Body.String()
}

var familyHosts = []string{
	"https://tabup.kaicorplabs.com",
	"https://qr.kaicorplabs.com",
	"https://docdrop.kaicorplabs.com",
	"https://secret.kaicorplabs.com",
	"https://pixel.kaicorplabs.com",
	"https://link.kaicorplabs.com",
	"https://trippanel.kaicorplabs.com",
}

func TestFamilyChromeIsOffByDefault(t *testing.T) {
	r := chromeRouter(t, false)
	for _, path := range []string{"/", "/admin"} {
		body := getBody(t, r, path, nil)
		if strings.Contains(body, `id="kc-app-switcher"`) || strings.Contains(body, `class="ftr-nav"`) || strings.Contains(body, "kaicorplabs.com/?sso") {
			t.Fatalf("%s: switcher or family links shown without KAICORP_FOOTER_LINKS: %s", path, body)
		}
		if !strings.Contains(body, `<img src="/static/kaicorp-mark.png" alt="" width="18" height="18"><span>Built by <strong>KaiCorp Labs</strong></span>`) {
			t.Fatalf("%s: the credit to KaiCorp Labs is missing: %s", path, body)
		}
	}
	if body := getBody(t, r, "/admin", nil); strings.Contains(body, ">Your tools<") {
		t.Fatalf("Your tools shown without KAICORP_FOOTER_LINKS: %s", body)
	}
}

func TestFamilySwitcherListsEveryToolWithStatusDropCurrent(t *testing.T) {
	r := chromeRouter(t, true)
	body := getBody(t, r, "/", nil)

	for _, want := range []string{
		`<button type="button" class="kc-switcher-btn" popovertarget="kc-app-switcher" popovertargetaction="toggle" aria-controls="kc-app-switcher" aria-label="KaiCorp Labs apps"`,
		`<nav id="kc-app-switcher" class="kc-switcher-panel" popover="auto" aria-label="KaiCorp Labs apps">`,
		`<li><a href="/" class="kc-switcher-link" aria-current="page"><span class="kc-switcher-meta"><span>StatusDrop</span><span class="kc-switcher-desc">Service status</span></span><span class="kc-switcher-badge">Current</span></a></li>`,
		`<a href="https://account.kaicorplabs.com/" class="kc-switcher-link">Your account</a>`,
		`<a href="https://kaicorplabs.com/" class="kc-switcher-link">kaicorplabs.com</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("switcher is missing %q:\n%s", want, body)
		}
	}
	if n := strings.Count(body, `class="kc-switcher-link">`); n != 7+2 {
		t.Fatalf("switcher has %d plain links, want the 7 other tools and 2 in its foot", n)
	}
	for _, host := range familyHosts {
		if !strings.Contains(body, `<li><a href="`+host+`" class="kc-switcher-link">`) {
			t.Fatalf("switcher is missing %s", host)
		}
	}
	// No script: the browser itself exposes the popover's state.
	if strings.Contains(body, "aria-expanded") || strings.Contains(body, "<script") {
		t.Fatalf("the switcher must work without script: %s", body)
	}
}

func TestFamilyFooterLinksTheOtherTools(t *testing.T) {
	r := chromeRouter(t, true)
	body := getBody(t, r, "/", nil)
	if !strings.Contains(body, `<nav class="ftr-nav" aria-label="KaiCorp Labs services">`) {
		t.Fatalf("footer nav missing: %s", body)
	}
	for _, host := range familyHosts {
		if !strings.Contains(body, `<a href="`+host+`">`) {
			t.Fatalf("footer is missing %s", host)
		}
	}
	for _, want := range []string{
		`<span class="ftr-current" aria-current="page">StatusDrop</span>`,
		`<a href="https://account.kaicorplabs.com/">Account</a>`,
		`<a href="https://kaicorplabs.com/privacy/">Privacy</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("footer is missing %q: %s", want, body)
		}
	}
}

func TestSwitcherAsksForSSOOnlyWithASession(t *testing.T) {
	r := chromeRouter(t, true)

	anon := getBody(t, r, "/", nil)
	if strings.Contains(anon, "?sso=1") {
		t.Fatalf("an anonymous visitor must not be sent to SSO: %s", anon)
	}

	signedIn := getBody(t, r, "/", &http.Cookie{Name: auth.SessionCookieName, Value: "opaque"})
	for _, host := range familyHosts {
		if !strings.Contains(signedIn, `<li><a href="`+host+`/?sso=1" class="kc-switcher-link">`) {
			t.Fatalf("with a session, the switcher should open %s signed in: %s", host, signedIn)
		}
	}
	// The footer stays plain: it is the same for everyone.
	if strings.Contains(signedIn, `<a href="https://tabup.kaicorplabs.com/?sso=1">`) {
		t.Fatalf("footer links must not carry sso: %s", signedIn)
	}

	empty := getBody(t, r, "/", &http.Cookie{Name: auth.SessionCookieName, Value: ""})
	if strings.Contains(empty, "?sso=1") {
		t.Fatalf("an empty session cookie is no session: %s", empty)
	}
}

func TestAdminHeaderCarriesTheFamilyLinks(t *testing.T) {
	r := chromeRouter(t, true)
	body := getBody(t, r, "/admin", nil)
	for _, want := range []string{
		`<a href="https://account.kaicorplabs.com/">Your tools</a>`,
		`<form class="inline" method="POST" action="/auth/logout"><button type="submit">Sign out</button></form>`,
		`<li><a href="https://trippanel.kaicorplabs.com/?sso=1" class="kc-switcher-link">`,
		`<html lang="en">`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/admin is missing %q: %s", want, body)
		}
	}
}

func TestKaiCorpMarkIsServedFromTheBinary(t *testing.T) {
	r := chromeRouter(t, false)
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(method, "/static/kaicorp-mark.png", nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("%s mark = %d %q, want 200 image/png", method, rec.Code, rec.Header().Get("Content-Type"))
		}
		if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "img-src 'self'") {
			t.Fatalf("CSP %q would block the mark", csp)
		}
		if method == http.MethodGet && !bytes.HasPrefix(rec.Body.Bytes(), []byte("\x89PNG\r\n\x1a\n")) {
			t.Fatalf("mark body is not a PNG")
		}
		if method == http.MethodHead && rec.Body.Len() != 0 {
			t.Fatalf("HEAD returned a body")
		}
	}
}

func TestKaiCorpFooterLinksIsReadFromTheEnvironment(t *testing.T) {
	t.Setenv("KAICORP_FOOTER_LINKS", "")
	if config.Load().FooterLinks {
		t.Fatal("FooterLinks on with an empty KAICORP_FOOTER_LINKS")
	}
	t.Setenv("KAICORP_FOOTER_LINKS", "1")
	if !config.Load().FooterLinks {
		t.Fatal("FooterLinks off with KAICORP_FOOTER_LINKS=1")
	}
}
