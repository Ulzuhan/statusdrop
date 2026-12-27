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
	if body := getBody(t, r, "/admin", nil); strings.Contains(body, ">My tools<") {
		t.Fatalf("My tools shown without KAICORP_FOOTER_LINKS: %s", body)
	}
}

func TestFamilySwitcherListsEveryToolWithStatusDropCurrent(t *testing.T) {
	r := chromeRouter(t, true)
	body := getBody(t, r, "/", nil)

	for _, want := range []string{
		`class="kn-trigger" popoverTarget="kc-app-switcher"`,
		`<nav id="kc-app-switcher" popover="auto" class="kn-pop" aria-label="Switch apps">`,
		`<a href="https://games.kaicorplabs.com/?lang=en&amp;kc_theme=system" class="kc-switcher-link">`,
		`<a href="https://oneleft.kaicorplabs.com/?lang=en&amp;kc_theme=system" class="kc-switcher-link">`,
		`<a href="https://status.kaicorplabs.com/app" class="kc-switcher-link" aria-current="page">`,
		`<a href="/"><svg`,
		`</svg>System status</a>`,
		`href="/" class="kn-brand"`,
		`<div class="kn-foot"><a href="https://kaicorplabs.com/">`,
		`<a href="https://account.kaicorplabs.com/">`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("switcher is missing %q:\n%s", want, body)
		}
	}
	if n := strings.Count(body, `class="kc-switcher-link">`); n != 9 {
		t.Fatalf("switcher has %d plain links, want the 9 other tools", n)
	}
	for _, host := range familyHosts {
		if !strings.Contains(body, `<li><a href="`+host+`" class="kc-switcher-link">`) {
			t.Fatalf("switcher is missing %s", host)
		}
	}
	// The native popover exposes its own state, regardless of React.
	if strings.Contains(body, "aria-expanded") || unexpectedScript(body) {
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
	withTheme := getBody(t, r, "/?lang=fr&kc_theme=light&visibility=internal", &http.Cookie{Name: auth.SessionCookieName, Value: "opaque"})
	if !strings.Contains(withTheme, `href="https://oneleft.kaicorplabs.com/?lang=fr&amp;kc_theme=light"`) {
		t.Error("OneLeft must receive only the selected language and appearance")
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
		`<a href="https://account.kaicorplabs.com/">My tools</a>`,
		`<form class="inline" method="POST" action="/auth/logout"><button type="submit">Sign out</button></form>`,
		`<li><a href="https://trippanel.kaicorplabs.com/?sso=1" class="kc-switcher-link">`,
		`<html lang="en" data-theme="system">`,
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

func TestNavigationPreferences(t *testing.T) {
	r := chromeRouter(t, true)
	for _, language := range []string{"es", "de", "fr", "en"} {
		for _, mode := range []string{"system", "light", "dark"} {
			body := getBody(t, r, "/?lang="+language+"&kc_theme="+mode+"&unrelated=ignored", nil)
			want := `href="https://oneleft.kaicorplabs.com/?lang=` + language + `&amp;kc_theme=` + mode + `"`
			if strings.Count(body, want) != 1 {
				t.Errorf("expected one OneLeft link with %s/%s", language, mode)
			}
			hint := "?kc_theme=" + mode + "&amp;lang=" + language
			for _, prefix := range []string{"https://status.kaicorplabs.com/app", "/", "https://docdrop.kaicorplabs.com/"} {
				if !strings.Contains(body, `href="`+prefix+hint+`"`) {
					t.Errorf("missing explicit preferences on %s with %s/%s", prefix, language, mode)
				}
			}
			if !strings.Contains(body, `class="kn" lang="`+language+`"`) || !strings.Contains(body, `data-theme="`+mode+`"`) || strings.Contains(body, "@@") || strings.Contains(body, "unrelated") || unexpectedScript(body) {
				t.Errorf("unexpected native header for %s/%s", language, mode)
			}
		}
	}
	body := getBody(t, r, "/?lang=bogus&kc_theme=invalid", nil)
	if !strings.Contains(body, `class="kn" lang="en"`) || !strings.Contains(body, `data-theme="system"`) || !strings.Contains(body, `href="https://oneleft.kaicorplabs.com/?lang=en&amp;kc_theme=system"`) {
		t.Error("invalid preference did not fall back")
	}
}

// The dashboard can load its own local module. The header has no script
// dependency and the document must never include inline or remote code.
func unexpectedScript(body string) bool {
	return strings.Contains(strings.Replace(body, `<script type="module" src="/static/ui/app.js"></script>`, "", 1), "<script")
}
