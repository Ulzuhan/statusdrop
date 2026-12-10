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
	if login.Code != http.StatusSeeOther {
		t.Fatalf("login = %d, want 303", login.Code)
	}
	var stateCookie *http.Cookie
	for _, c := range login.Result().Cookies() {
		if c.Name == "statusdrop_oidc_state" {
			stateCookie = c
		}
	}
	if stateCookie == nil {
		t.Fatalf("missing statusdrop_oidc_state cookie on /auth/login response")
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
	if login.Code != http.StatusSeeOther {
		t.Fatalf("login = %d, want 303", login.Code)
	}
	var stateCookie *http.Cookie
	for _, c := range login.Result().Cookies() {
		if c.Name == "statusdrop_oidc_state" {
			stateCookie = c
		}
	}
	if stateCookie == nil {
		t.Fatalf("missing statusdrop_oidc_state cookie on /auth/login response")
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

func TestNoAdminRuleMeansNoAdministrator(t *testing.T) {
	// No admin group and no admin users: config.Load refuses to start
	// such a deployment, and if one is built by hand anyway, a signed-in
	// user still does not administer.
	fp := newFakeProvider(t)
	fp.groups = []string{}
	r, _, _ := oidcRouter(t, fp, "", "")
	cookie := loginFlow(t, r, fp)
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusForbidden {
		t.Fatalf("admin without an admin rule = %d, want 403", rec.Code)
	}
	if rec := authed(t, r, http.MethodGet, "/auth/me", cookie); rec.Code != http.StatusOK {
		t.Fatalf("me = %d, want 200", rec.Code)
	} else if !strings.Contains(rec.Body.String(), `"is_admin":false`) {
		t.Fatalf("me without an admin rule must have is_admin: false, got: %s", rec.Body.String())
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

func TestES256GoTrueStyleAccessTokenGroupsAndSSOQuery(t *testing.T) {
	fp := newFakeES256Provider(t)
	fp.groups = []string{"statusdrop", "statusdrop-admins"}
	r, _, _ := oidcRouter(t, fp, "statusdrop-admins", "statusdrop")

	// ?sso=1 without session goes to /admin, which sends a browser to sign in
	ssoAnon := httptest.NewRecorder()
	r.ServeHTTP(ssoAnon, httptest.NewRequest(http.MethodGet, "/?sso=1", nil))
	if ssoAnon.Code != http.StatusFound || ssoAnon.Header().Get("Location") != "/admin" {
		t.Fatalf("GET /?sso=1 unauthenticated = %d loc=%q, want 302 -> /admin", ssoAnon.Code, ssoAnon.Header().Get("Location"))
	}
	adminAnon := httptest.NewRequest(http.MethodGet, "/admin", nil)
	adminAnon.Header.Set("Accept", "text/html")
	adminAnonRec := httptest.NewRecorder()
	r.ServeHTTP(adminAnonRec, adminAnon)
	if adminAnonRec.Code != http.StatusSeeOther || adminAnonRec.Header().Get("Location") != "/auth/login" {
		t.Fatalf("GET /admin from a browser without session = %d loc=%q, want 303 -> /auth/login", adminAnonRec.Code, adminAnonRec.Header().Get("Location"))
	}

	// Drive login with ES256 id_token + ES256 access_token carrying groups, UserInfo returning only sub
	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	login := httptest.NewRecorder()
	r.ServeHTTP(login, req)
	if login.Code != http.StatusSeeOther {
		t.Fatalf("login = %d, want 303", login.Code)
	}
	var stateCookie *http.Cookie
	for _, c := range login.Result().Cookies() {
		if c.Name == "statusdrop_oidc_state" {
			stateCookie = c
		}
	}
	u, err := url.Parse(login.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse location: %v", err)
	}
	fp.mu.Lock()
	fp.accessToken = fp.mintAccessToken()
	fp.idToken = fp.mintIDToken(u.Query().Get("nonce"), fp.sub)
	fp.mu.Unlock()

	cb := httptest.NewRequest(http.MethodGet, "/auth/callback?code=es256-code&state="+u.Query().Get("state"), nil)
	cb.AddCookie(stateCookie)
	cbRec := httptest.NewRecorder()
	r.ServeHTTP(cbRec, cb)
	if cbRec.Code != http.StatusSeeOther || cbRec.Header().Get("Location") != "/admin" {
		t.Fatalf("ES256 callback = %d loc=%q, want 303 -> /admin: %s", cbRec.Code, cbRec.Header().Get("Location"), cbRec.Body.String())
	}

	var sessionCookie string
	for _, c := range cbRec.Result().Cookies() {
		if c.Name == "statusdrop_session" {
			sessionCookie = c.Name + "=" + c.Value
		}
	}
	if sessionCookie == "" {
		t.Fatalf("missing session cookie after ES256 callback")
	}

	// Admin endpoint works with groups extracted from ES256 access_token
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", sessionCookie); rec.Code != http.StatusOK {
		t.Fatalf("admin monitors with ES256 access_token groups = %d, want 200", rec.Code)
	}

	// ?sso=1 with authenticated admin session redirects to /admin
	ssoAuthed := httptest.NewRecorder()
	ssoReq := httptest.NewRequest(http.MethodGet, "/?sso=1", nil)
	ssoReq.Header.Set("Cookie", sessionCookie)
	r.ServeHTTP(ssoAuthed, ssoReq)
	if ssoAuthed.Code != http.StatusFound || ssoAuthed.Header().Get("Location") != "/admin" {
		t.Fatalf("GET /?sso=1 authenticated = %d loc=%q, want 302 -> /admin", ssoAuthed.Code, ssoAuthed.Header().Get("Location"))
	}

	// ES256 back-channel logout revokes session
	logoutToken := fp.mintLogoutToken(nil, fp.sub, "sid-1", "es256-jti-1", time.Now().Unix())
	bcReq := httptest.NewRequest(http.MethodPost, "/api/auth/backchannel-logout", strings.NewReader("logout_token="+url.QueryEscape(logoutToken)))
	bcReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	bcRec := httptest.NewRecorder()
	r.ServeHTTP(bcRec, bcReq)
	if bcRec.Code != http.StatusOK {
		t.Fatalf("ES256 backchannel logout = %d, want 200", bcRec.Code)
	}

	if rec := authed(t, r, http.MethodGet, "/admin/monitors", sessionCookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after ES256 backchannel logout, got %d", rec.Code)
	}

	// User missing required group in access_token is rejected
	fp2 := newFakeES256Provider(t)
	fp2.groups = []string{"other-group"}
	r2, _, _ := oidcRouter(t, fp2, "statusdrop-admins", "statusdrop")
	l2 := httptest.NewRecorder()
	r2.ServeHTTP(l2, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
	var sc2 *http.Cookie
	for _, c := range l2.Result().Cookies() {
		if c.Name == "statusdrop_oidc_state" {
			sc2 = c
		}
	}
	u2, _ := url.Parse(l2.Header().Get("Location"))
	fp2.mu.Lock()
	fp2.accessToken = fp2.mintAccessToken()
	fp2.idToken = fp2.mintIDToken(u2.Query().Get("nonce"), fp2.sub)
	fp2.mu.Unlock()
	cb2 := httptest.NewRequest(http.MethodGet, "/auth/callback?code=x&state="+u2.Query().Get("state"), nil)
	cb2.AddCookie(sc2)
	cb2Rec := httptest.NewRecorder()
	r2.ServeHTTP(cb2Rec, cb2)
	if cb2Rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing required group in ES256 access_token, got %d", cb2Rec.Code)
	}
}

// The provider's origin is allowed as a form target: an /admin form posted
// after the session ended is redirected to /auth/login and on to the
// provider, and browsers check form-action on every hop of that redirect.
func TestCSPFormActionAllowsTheProvider(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)
	if rec := authed(t, r, http.MethodPost, "/auth/logout", cookie); rec.Code != http.StatusSeeOther {
		t.Fatalf("logout = %d, want 303", rec.Code)
	}

	form := httptest.NewRequest(http.MethodPost, "/admin/ui/monitors",
		strings.NewReader("name=api&kind=http&target=https%3A%2F%2Fexample.com%2F&interval_s=60"))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	form.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	form.Header.Set("Sec-Fetch-Site", "same-origin")
	form.Header.Set("Cookie", cookie)
	posted := httptest.NewRecorder()
	r.ServeHTTP(posted, form)
	if posted.Code != http.StatusSeeOther || posted.Header().Get("Location") != "/auth/login" {
		t.Fatalf("form posted with an ended session = %d loc=%q, want 303 -> /auth/login", posted.Code, posted.Header().Get("Location"))
	}
	csp := posted.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "form-action 'self' "+fp.url()+";") {
		t.Fatalf("CSP form-action does not name the provider %s: %q", fp.url(), csp)
	}
	if !strings.Contains(csp, "default-src 'self'") || !strings.Contains(csp, "base-uri 'none'") || !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("CSP lost its base: %q", csp)
	}

	login := httptest.NewRecorder()
	r.ServeHTTP(login, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
	if login.Code != http.StatusSeeOther {
		t.Fatalf("login = %d, want 303 to the provider", login.Code)
	}
	to, err := url.Parse(login.Header().Get("Location"))
	if err != nil || to.Scheme+"://"+to.Host != fp.url() {
		t.Fatalf("/auth/login sends the browser to %q, outside form-action in %q", login.Header().Get("Location"), csp)
	}

	// Without OIDC there is no provider to allow.
	dev, _, _ := testRouterDev(t)
	rec := httptest.NewRecorder()
	dev.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if devCSP := rec.Header().Get("Content-Security-Policy"); !strings.HasSuffix(devCSP, "form-action 'self';") {
		t.Fatalf("CSP without OIDC should allow only 'self' as a form target: %q", devCSP)
	}
}
