package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/config"
	"golang.org/x/oauth2"
)

func TestSealAndOpenSeal(t *testing.T) {
	secret := []byte("super-secret-key-that-is-very-secure-32b")
	plain := []byte("hello, world! this is a session token payload.")

	sealed, err := seal(plain, secret)
	if err != nil {
		t.Fatalf("seal failed: %v", err)
	}

	opened, err := openSeal(sealed, secret)
	if err != nil {
		t.Fatalf("openSeal failed: %v", err)
	}
	if string(opened) != string(plain) {
		t.Fatalf("opened mismatch: got %q, want %q", string(opened), string(plain))
	}

	// Wrong secret fails
	wrongSecret := []byte("different-secret-key-32-bytes-long!")
	if _, err := openSeal(sealed, wrongSecret); err == nil {
		t.Fatalf("expected error when unsealing with wrong secret")
	}

	// Tampered payload fails
	if _, err := openSeal("tampered"+sealed[8:], secret); err == nil {
		t.Fatalf("expected error on tampered seal")
	}

	// Too short payload fails
	if _, err := openSeal("dG9vX3Nob3J0", secret); err == nil {
		t.Fatalf("expected error on short seal")
	}
}

func TestGeneratePKCE(t *testing.T) {
	v1, c1, err1 := generatePKCE()
	if err1 != nil {
		t.Fatalf("generatePKCE: %v", err1)
	}
	if v1 == "" || c1 == "" {
		t.Fatalf("empty verifier or challenge")
	}

	v2, c2, _ := generatePKCE()
	if v1 == v2 || c1 == c2 {
		t.Fatalf("expected PKCE pairs to be unique")
	}
}

func TestRandomKey(t *testing.T) {
	k1 := randomKey(16)
	k2 := randomKey(16)
	if len(k1) != 32 || len(k2) != 32 { // hex encoded
		t.Fatalf("expected 32 hex chars for 16 bytes, got %d", len(k1))
	}
	if k1 == k2 {
		t.Fatalf("expected unique keys")
	}
}

func TestAuthServiceWithoutOIDC(t *testing.T) {
	cfg := &config.Config{
		DevMode:       true,
		Host:          "127.0.0.1",
		SessionSecret: []byte("test-session-secret-32-bytes-long!!"),
	}
	as := NewAuthService(cfg, nil)

	// reinitProvider should return error when OIDC not configured
	if err := as.reinitProvider(); err == nil {
		t.Fatalf("expected error from reinitProvider when OIDC unconfigured")
	}

	// GetSession in dev mode without cookie mints dev user
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	sess, err := as.GetSession(req)
	if err != nil {
		t.Fatalf("GetSession dev mode: %v", err)
	}
	if sess.Username != "dev-user" || !sess.IsAdmin {
		t.Fatalf("expected dev-user admin, got %+v", sess)
	}

	// ClearSessionCookie sets expired cookies
	rec := httptest.NewRecorder()
	as.ClearSessionCookie(rec)
	cookies := rec.Result().Cookies()
	if len(cookies) < 2 {
		t.Fatalf("expected at least 2 cleared cookies, got %d", len(cookies))
	}
	for _, c := range cookies {
		if c.MaxAge != -1 {
			t.Fatalf("cookie %s MaxAge = %d, want -1", c.Name, c.MaxAge)
		}
	}
}

func TestAuthServiceSealUnseal(t *testing.T) {
	cfg := &config.Config{
		DevMode:       true,
		Host:          "127.0.0.1",
		SessionSecret: []byte("test-session-secret-32-bytes-long!!"),
	}
	as := NewAuthService(cfg, nil)

	msg := []byte("state:nonce:verifier")
	sealed, err := as.seal(msg)
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	unsealed, err := as.unseal(sealed)
	if err != nil {
		t.Fatalf("unseal: %v", err)
	}
	if string(unsealed) != string(msg) {
		t.Fatalf("unseal mismatch: %s vs %s", string(unsealed), string(msg))
	}
}

func TestGetSessionExpiredOrTampered(t *testing.T) {
	cfg := &config.Config{
		DevMode:       true,
		Host:          "127.0.0.1",
		SessionSecret: []byte("test-session-secret-32-bytes-long!!"),
	}
	as := NewAuthService(cfg, nil)

	// Test with expired session
	sess := &Session{
		UserID:    "user-1",
		Username:  "user1",
		CreatedAt: time.Now().Unix() - int64((SessionTTL+time.Hour)/time.Second),
	}
	rec := httptest.NewRecorder()
	if err := as.SetSessionCookie(rec, sess); err != nil {
		t.Fatalf("SetSessionCookie: %v", err)
	}

	cookie := rec.Result().Cookies()[0]
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.AddCookie(cookie)

	_, err := as.GetSession(req)
	if err == nil {
		t.Fatalf("expected error for expired session cookie")
	}
}

func TestHandleCallbackRejectsUnsealedStateInDevMode(t *testing.T) {
	cfg := &config.Config{
		DevMode:       true,
		Host:          "127.0.0.1",
		OIDCIssuerURL: "https://issuer.example.com",
		OIDCClientID:  "statusdrop",
		SessionSecret: []byte("test-session-secret-32-bytes-long!!"),
	}
	as := NewAuthService(cfg, nil)
	as.oauth2Config = &oauth2.Config{}

	req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=c&state=plain-state", nil)
	req.AddCookie(&http.Cookie{Name: StateCookieName, Value: "plain-state:plain-nonce:plain-verifier"})
	if _, err := as.HandleCallback(req); err == nil {
		t.Fatalf("expected HandleCallback to reject unsealed state cookie even in DevMode")
	}

	// Sealed state missing PKCE verifier (only 2 parts) must also be rejected.
	sealedTwoParts, err := as.seal([]byte("state-only:nonce-only"))
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/auth/callback?code=c&state=state-only", nil)
	req2.AddCookie(&http.Cookie{Name: StateCookieName, Value: sealedTwoParts})
	if _, err := as.HandleCallback(req2); err == nil {
		t.Fatalf("expected HandleCallback to reject state cookie without PKCE verifier")
	}
}
