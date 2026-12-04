package tests

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
)

func oidcRouter(t *testing.T, fp *fakeProvider, adminGroup, requiredGroup string) (http.Handler, *config.Config, *database.DB) {
	t.Helper()
	cfg := config.Load()
	cfg.DevMode = false
	cfg.OIDCIssuerURL = fp.url()
	cfg.OIDCClientID = "test-client"
	cfg.OIDCClientSecret = "test-secret"
	cfg.OIDCRedirectURI = "http://localhost:3468/auth/callback"
	cfg.AdminGroup = adminGroup
	cfg.RequiredGroup = requiredGroup
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db)), cfg, db
}

// loginFlow drives the real code flow against the fake provider and
// returns a session cookie. Anything it cannot do is the bug.
func loginFlow(t *testing.T, r http.Handler, fp *fakeProvider) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	login := httptest.NewRecorder()
	r.ServeHTTP(login, req)
	if login.Code != http.StatusSeeOther {
		t.Fatalf("login = %d, want 303 to the provider", login.Code)
	}
	var stateCookie *http.Cookie
	for _, c := range login.Result().Cookies() {
		if c.Name == "statusdrop_oidc_state" {
			stateCookie = c
		}
	}
	if stateCookie == nil {
		t.Fatalf("login set no state cookie")
	}
	loc := login.Header().Get("Location")
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("parse location: %v", err)
	}
	state := u.Query().Get("state")
	nonce := u.Query().Get("nonce")
	if state == "" || nonce == "" {
		t.Fatalf("missing state or nonce in redirect: %s", loc)
	}
	fp.mu.Lock()
	fp.accessToken = "access-1"
	fp.idToken = fp.mintIDToken(nonce, fp.sub)
	fp.mu.Unlock()

	cb := httptest.NewRequest(http.MethodGet, "/auth/callback?code=any-code&state="+state, nil)
	cb.AddCookie(stateCookie)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, cb)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("callback = %d, want 303: %s", rec.Code, rec.Body.String())
	}
	clearedState := false
	for _, c := range rec.Result().Cookies() {
		if c.Name == "statusdrop_oidc_state" && (c.MaxAge < 0 || c.Value == "") {
			clearedState = true
		}
	}
	if !clearedState {
		t.Fatalf("callback did not clear state cookie")
	}

	for _, c := range rec.Result().Cookies() {
		if c.Name == "statusdrop_session" && c.Value != "" {
			return c.Name + "=" + c.Value
		}
	}
	t.Fatalf("callback set no session cookie")
	return ""
}

func authed(t *testing.T, r http.Handler, method, path, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestOIDCLoginFlowGrantsAdmin(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusOK {
		t.Fatalf("admin with group = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if rec := authed(t, r, http.MethodGet, "/auth/me", cookie); rec.Code != http.StatusOK {
		t.Fatalf("me = %d, want 200", rec.Code)
	} else if !strings.Contains(rec.Body.String(), `"username":"ada"`) {
		t.Fatalf("me should name the user: %s", rec.Body.String())
	}
}

func TestOIDCNonAdminForbidden(t *testing.T) {
	fp := newFakeProvider(t)
	fp.groups = []string{"viewer"}
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusForbidden {
		t.Fatalf("admin without group = %d, want 403", rec.Code)
	}
	// Public surface is unaffected by any of this.
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("public healthz = %d, want 200", rec.Code)
	}
}

func TestRequiredGroupEnforcedAtLogin(t *testing.T) {
	fp := newFakeProvider(t)
	fp.groups = []string{"other"}
	r, _, _ := oidcRouter(t, fp, "", "statusdrop")

	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	login := httptest.NewRecorder()
	r.ServeHTTP(login, req)
	var stateCookie *http.Cookie
	for _, c := range login.Result().Cookies() {
		if c.Name == "statusdrop_oidc_state" {
			stateCookie = c
		}
	}
	loc := login.Header().Get("Location")
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("parse location: %v", err)
	}
	state := u.Query().Get("state")
	nonce := u.Query().Get("nonce")
	fp.mu.Lock()
	fp.accessToken = "access-1"
	fp.idToken = fp.mintIDToken(nonce, fp.sub)
	fp.mu.Unlock()

	cb := httptest.NewRequest(http.MethodGet, "/auth/callback?code=x&state="+state, nil)
	cb.AddCookie(stateCookie)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, cb)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("login outside the required group = %d, want 400", rec.Code)
	}
}

func TestGroupRemovalRevokesLive(t *testing.T) {
	fp := newFakeProvider(t)
	fp.groups = []string{"statusdrop", "ops-admins"}
	r, _, _ := oidcRouter(t, fp, "ops-admins", "statusdrop")
	cookie := loginFlow(t, r, fp)
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusOK {
		t.Fatalf("admin before removal = %d, want 200", rec.Code)
	}
	// The operator is dropped from every group at the provider. No
	// back-channel, no expiry: the next request must still refuse.
	fp.mu.Lock()
	fp.groups = []string{}
	fp.mu.Unlock()
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("admin after removal = %d, want 401 from live UserInfo", rec.Code)
	}
}

func TestBackchannelLogoutKillsSession(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)

	postLogout := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/backchannel-logout",
			strings.NewReader("logout_token="+token))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	logout := fp.mintLogoutToken(fp.key, fp.sub, "sid-1", "jti-1", time.Now().Unix())
	if rec := postLogout(logout); rec.Code != http.StatusOK {
		t.Fatalf("backchannel = %d, want 200", rec.Code)
	} else {
		if pragma := rec.Header().Get("Pragma"); pragma != "no-cache" {
			t.Fatalf("backchannel Pragma = %q, want %q", pragma, "no-cache")
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
			t.Fatalf("backchannel Cache-Control = %q, want no-store", cc)
		}
	}
	// Replay of the same jti is rejected.
	if rec := postLogout(logout); rec.Code != http.StatusBadRequest {
		t.Fatalf("backchannel replay = %d, want 400", rec.Code)
	}
	// The session the token named is gone.
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("admin after backchannel = %d, want 401", rec.Code)
	}
}

func TestBackchannelLogoutOnlySID(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)

	logout := fp.mintLogoutToken(fp.key, "", "sid-1", "jti-sid-only", time.Now().Unix())
	req := httptest.NewRequest(http.MethodPost, "/api/auth/backchannel-logout",
		strings.NewReader("logout_token="+logout))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("backchannel sid-only = %d, want 200", rec.Code)
	}

	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("admin after sid-only backchannel = %d, want 401", rec.Code)
	}
}

func TestBackchannelRejectsForgedAndEmpty(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	_ = loginFlow(t, r, fp)

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	forged := fp.mintLogoutToken(otherKey, fp.sub, "sid-1", "jti-x", time.Now().Unix())
	req := httptest.NewRequest(http.MethodPost, "/api/auth/backchannel-logout",
		strings.NewReader("logout_token="+forged))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("forged logout = %d, want 400", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/auth/backchannel-logout",
		strings.NewReader("logout_token="))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty logout = %d, want 400", rec.Code)
	}

	// Invalid or missing Content-Type is rejected (OIDC Back-Channel Logout 1.0 Sec 2.5).
	logoutValid := fp.mintLogoutToken(fp.key, fp.sub, "sid-1", "jti-ct-test", time.Now().Unix())
	req = httptest.NewRequest(http.MethodPost, "/api/auth/backchannel-logout",
		strings.NewReader("logout_token="+logoutValid))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("json content-type logout = %d, want 400", rec.Code)
	}
}

func TestCallbackRejectsCSRFAndEmptyCode(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")

	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	login := httptest.NewRecorder()
	r.ServeHTTP(login, req)
	var stateCookie *http.Cookie
	for _, c := range login.Result().Cookies() {
		if c.Name == "statusdrop_oidc_state" {
			stateCookie = c
		}
	}
	// Wrong state: possible CSRF.
	cb := httptest.NewRequest(http.MethodGet, "/auth/callback?code=x&state=wrong", nil)
	cb.AddCookie(stateCookie)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, cb)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("wrong state = %d, want 400", rec.Code)
	}
	// Right state, no code.
	loc := login.Header().Get("Location")
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("parse location: %v", err)
	}
	state := u.Query().Get("state")
	cb = httptest.NewRequest(http.MethodGet, "/auth/callback?state="+state, nil)
	cb.AddCookie(stateCookie)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, cb)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing code = %d, want 400", rec.Code)
	}
}

func TestLoginWithoutOIDC(t *testing.T) {
	r := testRouter(t) // DevMode off, OIDC unset
	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("login without IdP = %d, want 503, never a session", rec.Code)
	}
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous admin = %d, want 401", rec.Code)
	}
}

func TestOpenAdminBootstrapRule(t *testing.T) {
	// No admin group and no admin users configured: any authenticated
	// user administers, so a fresh install cannot lock out its first
	// operator. The rule closes itself the moment a group is set.
	fp := newFakeProvider(t)
	fp.groups = []string{}
	r, _, _ := oidcRouter(t, fp, "", "")
	cookie := loginFlow(t, r, fp)
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusOK {
		t.Fatalf("bootstrap admin = %d, want 200", rec.Code)
	}
	// /auth/me must report is_admin: true
	if rec := authed(t, r, http.MethodGet, "/auth/me", cookie); rec.Code != http.StatusOK {
		t.Fatalf("me = %d, want 200", rec.Code)
	} else if !strings.Contains(rec.Body.String(), `"is_admin":true`) {
		t.Fatalf("me in bootstrap mode must have is_admin: true, got: %s", rec.Body.String())
	}
}

func TestLoginWithoutExpiresIn(t *testing.T) {
	fp := newFakeProvider(t)
	fp.omitExpiresIn = true
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusOK {
		t.Fatalf("admin with omitted expires_in = %d, want 200", rec.Code)
	}
}

func TestLogoutRevokesSession(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)

	// GET /auth/logout must return 405 Method Not Allowed
	getReq := httptest.NewRequest(http.MethodGet, "/auth/logout", nil)
	getReq.Header.Set("Cookie", cookie)
	getRec := httptest.NewRecorder()
	r.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /auth/logout = %d, want 405", getRec.Code)
	}

	// POST /auth/logout revokes session
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.Header.Set("Cookie", cookie)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("logout = %d, want 303", rec.Code)
	}
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("admin after logout = %d, want 401", rec.Code)
	}
}

func TestRequiredGroupCaseInsensitive(t *testing.T) {
	fp := newFakeProvider(t)
	// IdP returns mixed-case group name
	fp.groups = []string{"StatusDrop-Team"}
	// Config has different casing
	r, _, _ := oidcRouter(t, fp, "", "statusdrop-team")
	cookie := loginFlow(t, r, fp)
	if rec := authed(t, r, http.MethodGet, "/auth/me", cookie); rec.Code != http.StatusOK {
		t.Fatalf("expected login to succeed with case-insensitive group match, got %d", rec.Code)
	}
}

func TestLogoutMethodNotAllowedAndPostSuccess(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)

	// Verify disallowance of GET, HEAD, PUT, DELETE on /auth/logout
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete} {
		req := httptest.NewRequest(method, "/auth/logout", nil)
		req.Header.Set("Cookie", cookie)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /auth/logout = %d, want 405 Method Not Allowed", method, rec.Code)
		}
	}

	// Verify POST /auth/logout succeeds and clears session
	postReq := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	postReq.Header.Set("Cookie", cookie)
	postRec := httptest.NewRecorder()
	r.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /auth/logout = %d, want 303 SeeOther", postRec.Code)
	}

	clearedSession := false
	for _, c := range postRec.Result().Cookies() {
		if c.Name == "statusdrop_session" && (c.MaxAge < 0 || c.Value == "") {
			clearedSession = true
		}
	}
	if !clearedSession {
		t.Fatalf("POST /auth/logout did not clear session cookie")
	}

	// Session is now revoked
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("accessing admin with revoked session = %d, want 401", rec.Code)
	}
}

func TestOIDCCallbackRFC6749ErrorHandling(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")

	req := httptest.NewRequest(http.MethodGet, "/auth/callback?error=access_denied&error_description=user_denied_consent", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("callback with error param = %d, want 400 Bad Request", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "access_denied") || !strings.Contains(body, "user_denied_consent") {
		t.Fatalf("expected error description in response body, got: %q", body)
	}
}
