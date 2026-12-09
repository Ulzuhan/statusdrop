package tests

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
)

// sealWithKey encrypts plaintext with AES-GCM under SHA256(key), matching auth.seal.
func sealWithKey(plaintext, key []byte) (string, error) {
	sum := sha256.Sum256(key)
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(gcm.Seal(nonce, nonce, plaintext, nil)), nil
}

// ----------------------------------------------------------------------------
// Challenge 1: Logout CSRF Rejection
// ----------------------------------------------------------------------------

func TestAdversarialLogoutCSRF(t *testing.T) {
	fp := newFakeProvider(t)
	r, _, _ := oidcRouter(t, fp, "ops-admins", "")
	cookie := loginFlow(t, r, fp)

	// Verify active session works on protected endpoint
	if rec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); rec.Code != http.StatusOK {
		t.Fatalf("setup: session should be valid, got status %d", rec.Code)
	}

	// 1. Assert non-POST HTTP methods to /auth/logout are rejected with 405 Method Not Allowed
	nonPostMethods := []string{
		http.MethodGet,
		http.MethodHead,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
	}

	for _, method := range nonPostMethods {
		req := httptest.NewRequest(method, "/auth/logout", nil)
		req.Header.Set("Cookie", cookie)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s /auth/logout returned %d, want 405 Method Not Allowed (Logout CSRF vulnerability!)",
				method, rec.Code)
		}

		// Verify that rejected requests DID NOT revoke the session
		if verifyRec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); verifyRec.Code != http.StatusOK {
			t.Fatalf("session was revoked after %s /auth/logout (should remain intact): got %d",
				method, verifyRec.Code)
		}
	}

	// 2. Assert POST /auth/logout functions properly
	postReq := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	postReq.Header.Set("Cookie", cookie)
	postRec := httptest.NewRecorder()
	r.ServeHTTP(postRec, postReq)

	if postRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /auth/logout returned %d, want 303 See Other", postRec.Code)
	}
	if loc := postRec.Header().Get("Location"); loc != "/" {
		t.Fatalf("POST /auth/logout Location = %q, want %q", loc, "/")
	}

	// Verify cookies were cleared
	var sessionCleared, stateCleared bool
	for _, c := range postRec.Result().Cookies() {
		if c.Name == auth.SessionCookieName && (c.MaxAge < 0 || c.Value == "") {
			sessionCleared = true
		}
		if c.Name == auth.StateCookieName && (c.MaxAge < 0 || c.Value == "") {
			stateCleared = true
		}
	}
	if !sessionCleared {
		t.Fatalf("POST /auth/logout did not clear %s cookie", auth.SessionCookieName)
	}
	if !stateCleared {
		t.Fatalf("POST /auth/logout did not clear %s cookie", auth.StateCookieName)
	}

	// Verify server-side session revocation: accessing protected endpoint now returns 401
	if afterRec := authed(t, r, http.MethodGet, "/admin/monitors", cookie); afterRec.Code != http.StatusUnauthorized {
		t.Fatalf("accessing /admin/monitors after POST /auth/logout returned %d, want 401 Unauthorized",
			afterRec.Code)
	}

	// 3. Unauthenticated POST /auth/logout should gracefully redirect without crashing
	unauthReq := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	unauthRec := httptest.NewRecorder()
	r.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusSeeOther {
		t.Fatalf("unauthenticated POST /auth/logout returned %d, want 303", unauthRec.Code)
	}
}

// ----------------------------------------------------------------------------
// Challenge 2: Content-Type Enforcement
// ----------------------------------------------------------------------------

func TestAdversarialContentTypeEnforcement(t *testing.T) {
	r, _, db := testRouterDev(t)

	// Seed a monitor and incident for PUT / update tests
	m, err := database.CreateMonitor(db, "ct-test-monitor", "http", "https://example.com", 30)
	if err != nil {
		t.Fatalf("seed monitor: %v", err)
	}
	inc, err := database.OpenIncident(db, m.ID, "ct incident", time.Now().Unix())
	if err != nil {
		t.Fatalf("seed incident: %v", err)
	}

	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/admin/monitors", `{"name":"new-mon","kind":"http","target":"https://example.com","interval_s":30}`},
		{http.MethodPut, "/admin/monitors/" + m.ID, `{"name":"upd-mon","kind":"http","target":"https://example.com","interval_s":30,"active":1}`},
		{http.MethodPost, "/admin/incidents", fmt.Sprintf(`{"monitor_id":%q,"title":"incident 2"}`, m.ID)},
		{http.MethodPost, "/admin/incidents/" + inc.ID + "/updates", `{"message":"investigating issue"}`},
	}

	// Generate a valid multipart payload to test multipart/form-data specifically
	var mpBuf bytes.Buffer
	mpWriter := multipart.NewWriter(&mpBuf)
	_ = mpWriter.WriteField("name", "multipart-test")
	_ = mpWriter.Close()
	multipartCT := mpWriter.FormDataContentType()

	nonJSONContentTypes := []struct {
		name string
		ct   string
		body string
	}{
		{"text/plain", "text/plain", "name=test&kind=http"},
		{"application/x-www-form-urlencoded", "application/x-www-form-urlencoded", "name=test&kind=http"},
		{"multipart/form-data with boundary", multipartCT, mpBuf.String()},
		{"multipart/form-data raw", "multipart/form-data", "--boundary\r\nContent-Disposition: form-data; name=\"x\"\r\n\r\nval\r\n--boundary--"},
		{"text/html", "text/html", "<html><body>test</body></html>"},
		{"application/xml", "application/xml", "<xml><name>test</name></xml>"},
		{"text/xml", "text/xml", "<xml><name>test</name></xml>"},
		{"application/octet-stream", "application/octet-stream", "\x00\x01\x02\x03"},
		{"image/svg+xml", "image/svg+xml", "<svg></svg>"},
		{"application/javascript", "application/javascript", "var x = 1;"},
		{"text/javascript", "text/javascript", "var x = 1;"},
		{"text/json", "text/json", `{"name":"test"}`},
		{"empty Content-Type", "", `{"name":"test"}`},
		{"whitespace Content-Type", "   ", `{"name":"test"}`},
	}

	for _, ep := range endpoints {
		for _, tc := range nonJSONContentTypes {
			reqBody := tc.body
			if reqBody == "" {
				reqBody = ep.body
			}
			req := httptest.NewRequest(ep.method, ep.path, strings.NewReader(reqBody))
			if tc.ct != "" {
				req.Header.Set("Content-Type", tc.ct)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnsupportedMediaType {
				t.Fatalf("%s %s with Content-Type %q [%s] returned %d, want 415 StatusUnsupportedMediaType. Body: %s",
					ep.method, ep.path, tc.ct, tc.name, rec.Code, rec.Body.String())
			}

			// Verify response body has unsupported_media_type code
			var errResp map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
				t.Fatalf("expected JSON error response, got: %s", rec.Body.String())
			}
			if errResp["code"] != "unsupported_media_type" {
				t.Fatalf("expected error code 'unsupported_media_type', got %q", errResp["code"])
			}
		}
	}

	// Verify that valid JSON Content-Types ARE accepted (case insensitive, with charset)
	validContentTypes := []string{
		"application/json",
		"application/json; charset=utf-8",
		"application/json; charset=UTF-8",
		"APPLICATION/JSON",
		"Application/Json; Charset=utf-8",
		"application/json;charset=utf-8",
	}

	for _, ct := range validContentTypes {
		req := httptest.NewRequest(http.MethodPost, "/admin/monitors",
			strings.NewReader(`{"name":"valid-ct-mon","kind":"http","target":"https://example.com","interval_s":30}`))
		req.Header.Set("Content-Type", ct)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("POST /admin/monitors with valid Content-Type %q returned %d, want 201 Created. Body: %s",
				ct, rec.Code, rec.Body.String())
		}
	}
}

// ----------------------------------------------------------------------------
// Challenge 3: Cookie Tampering & Expiry
// ----------------------------------------------------------------------------

func TestAdversarialCookieTampering(t *testing.T) {
	fp := newFakeProvider(t)
	r, cfg, _ := oidcRouter(t, fp, "ops-admins", "")
	validCookieHeader := loginFlow(t, r, fp)

	// Extract the raw cookie value from "statusdrop_session=<value>"
	cookieParts := strings.SplitN(validCookieHeader, "=", 2)
	if len(cookieParts) != 2 {
		t.Fatalf("invalid cookie format: %s", validCookieHeader)
	}
	validCookieVal := cookieParts[1]

	// Decode valid cookie
	rawCiphertext, err := base64.URLEncoding.DecodeString(validCookieVal)
	if err != nil {
		t.Fatalf("decode valid cookie: %v", err)
	}

	t.Run("Tampered Ciphertext Inversion", func(t *testing.T) {
		// Flip bytes in the ciphertext portion
		tampered := make([]byte, len(rawCiphertext))
		copy(tampered, rawCiphertext)
		tampered[len(tampered)-1] ^= 0xFF
		tamperedCookie := base64.URLEncoding.EncodeToString(tampered)

		rec := authed(t, r, http.MethodGet, "/admin/monitors", auth.SessionCookieName+"="+tamperedCookie)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("tampered ciphertext cookie returned %d, want 401 Unauthorized", rec.Code)
		}
	})

	t.Run("Truncated Cookie Below Nonce Size", func(t *testing.T) {
		shortPayload := base64.URLEncoding.EncodeToString([]byte("short"))
		rec := authed(t, r, http.MethodGet, "/admin/monitors", auth.SessionCookieName+"="+shortPayload)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("truncated cookie returned %d, want 401 Unauthorized", rec.Code)
		}
	})

	t.Run("Malformed Base64 Cookie", func(t *testing.T) {
		rec := authed(t, r, http.MethodGet, "/admin/monitors", auth.SessionCookieName+"=!!!invalid-base64???")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("malformed base64 cookie returned %d, want 401 Unauthorized", rec.Code)
		}
	})

	t.Run("Cookie Sealed With Attacker Key", func(t *testing.T) {
		attackerKey := []byte("attacker-secret-key-32-bytes!!!")
		forgedSession := auth.Session{
			UserID:    "attacker-id",
			Username:  "attacker",
			Email:     "attacker@evil.com",
			Groups:    []string{"ops-admins"},
			IsAdmin:   true,
			CreatedAt: time.Now().Unix(),
		}
		sessionJSON, _ := json.Marshal(forgedSession)
		attackerCookie, err := sealWithKey(sessionJSON, attackerKey)
		if err != nil {
			t.Fatalf("seal attacker cookie: %v", err)
		}

		rec := authed(t, r, http.MethodGet, "/admin/monitors", auth.SessionCookieName+"="+attackerCookie)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attacker-key sealed cookie returned %d, want 401 Unauthorized", rec.Code)
		}
	})

	t.Run("Expired Session Timestamp (Over 12 Hours)", func(t *testing.T) {
		// Valid secret, but expired CreatedAt timestamp
		expiredSession := auth.Session{
			UserID:    "user-123",
			Username:  "ada",
			Email:     "ada@example.com",
			Groups:    []string{"ops-admins"},
			IsAdmin:   true,
			CreatedAt: time.Now().Unix() - int64(auth.SessionTTL/time.Second) - 100, // 100s past 12h
		}
		expiredJSON, _ := json.Marshal(expiredSession)
		expiredCookie, err := sealWithKey(expiredJSON, cfg.SessionSecret)
		if err != nil {
			t.Fatalf("seal expired cookie: %v", err)
		}

		rec := authed(t, r, http.MethodGet, "/admin/monitors", auth.SessionCookieName+"="+expiredCookie)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expired session cookie returned %d, want 401 Unauthorized", rec.Code)
		}
	})

	t.Run("Far Future Timestamp (> Now + 60s)", func(t *testing.T) {
		futureSession := auth.Session{
			UserID:    "user-123",
			Username:  "ada",
			CreatedAt: time.Now().Unix() + 3600, // 1h in future
		}
		futureJSON, _ := json.Marshal(futureSession)
		futureCookie, err := sealWithKey(futureJSON, cfg.SessionSecret)
		if err != nil {
			t.Fatalf("seal future cookie: %v", err)
		}

		rec := authed(t, r, http.MethodGet, "/admin/monitors", auth.SessionCookieName+"="+futureCookie)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("future timestamp cookie returned %d, want 401 Unauthorized", rec.Code)
		}
	})

	t.Run("Zero and Negative Timestamps", func(t *testing.T) {
		for _, ts := range []int64{0, -1, -99999} {
			zeroSession := auth.Session{
				UserID:    "user-123",
				Username:  "ada",
				CreatedAt: ts,
			}
			zeroJSON, _ := json.Marshal(zeroSession)
			zeroCookie, err := sealWithKey(zeroJSON, cfg.SessionSecret)
			if err != nil {
				t.Fatalf("seal zero cookie: %v", err)
			}
			rec := authed(t, r, http.MethodGet, "/admin/monitors", auth.SessionCookieName+"="+zeroCookie)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("timestamp %d cookie returned %d, want 401 Unauthorized", ts, rec.Code)
			}
		}
	})

	t.Run("Forged SessionID Not In SQLite", func(t *testing.T) {
		forgedSIDSession := auth.Session{
			UserID:    "user-123",
			Username:  "ada",
			SessionID: "non-existent-sid-1234567890abcdef",
			CreatedAt: time.Now().Unix(),
		}
		forgedJSON, _ := json.Marshal(forgedSIDSession)
		forgedCookie, err := sealWithKey(forgedJSON, cfg.SessionSecret)
		if err != nil {
			t.Fatalf("seal forged sid cookie: %v", err)
		}

		rec := authed(t, r, http.MethodGet, "/admin/monitors", auth.SessionCookieName+"="+forgedCookie)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("unregistered SessionID returned %d, want 401 Unauthorized", rec.Code)
		}
	})

	t.Run("OIDC State Cookie Tampering Against Callback", func(t *testing.T) {
		// Missing state cookie
		cbReq1 := httptest.NewRequest(http.MethodGet, "/auth/callback?code=valid-code&state=some-state", nil)
		rec1 := httptest.NewRecorder()
		r.ServeHTTP(rec1, cbReq1)
		if rec1.Code != http.StatusBadRequest {
			t.Fatalf("callback without state cookie returned %d, want 400 Bad Request", rec1.Code)
		}

		// Tampered / garbage state cookie
		cbReq2 := httptest.NewRequest(http.MethodGet, "/auth/callback?code=valid-code&state=some-state", nil)
		cbReq2.AddCookie(&http.Cookie{Name: auth.StateCookieName, Value: "garbage-state-data"})
		rec2 := httptest.NewRecorder()
		r.ServeHTTP(rec2, cbReq2)
		if rec2.Code != http.StatusBadRequest {
			t.Fatalf("callback with garbage state cookie returned %d, want 400 Bad Request", rec2.Code)
		}

		// State cookie with single component (no colons)
		cbReq3 := httptest.NewRequest(http.MethodGet, "/auth/callback?code=valid-code&state=singlepart", nil)
		cbReq3.AddCookie(&http.Cookie{Name: auth.StateCookieName, Value: "singlepart"})
		rec3 := httptest.NewRecorder()
		r.ServeHTTP(rec3, cbReq3)
		if rec3.Code != http.StatusBadRequest {
			t.Fatalf("callback with single-part state cookie returned %d, want 400 Bad Request", rec3.Code)
		}

		// Mismatched state in URL query vs cookie payload
		statePayload := "state-correct:nonce-xyz:verifier-123"
		sealedState, err := sealWithKey([]byte(statePayload), cfg.SessionSecret)
		if err != nil {
			t.Fatalf("seal state: %v", err)
		}
		cbReq4 := httptest.NewRequest(http.MethodGet, "/auth/callback?code=valid-code&state=state-wrong-attacker", nil)
		cbReq4.AddCookie(&http.Cookie{Name: auth.StateCookieName, Value: sealedState})
		rec4 := httptest.NewRecorder()
		r.ServeHTTP(rec4, cbReq4)
		if rec4.Code != http.StatusBadRequest {
			t.Fatalf("callback with mismatched state param returned %d, want 400 Bad Request", rec4.Code)
		}
	})
}

// ----------------------------------------------------------------------------
// Challenge 4: URL Scheme Injection & Link Hardening
// ----------------------------------------------------------------------------

func TestAdversarialURLInjection(t *testing.T) {
	maliciousURLs := []struct {
		name string
		url  string
	}{
		{"javascript:alert(1)", "javascript:alert(1)"},
		{"javascript:alert(document.cookie)", "javascript:alert(document.cookie)"},
		{"javascript:void(0)", "javascript:void(0)"},
		{"data:text/html XSS", "data:text/html,<script>alert(1)</script>"},
		{"data:text/html base64", "data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg=="},
		{"vbscript:msgbox(1)", "vbscript:msgbox(1)"},
		{"file scheme", "file:///etc/passwd"},
		{"ftp scheme", "ftp://evil.com/payload"},
		{"protocol relative", "//evil.com/login"},
		{"bare scheme http://", "http://"},
		{"bare scheme https://", "https://"},
		{"control character prefix", "\x00javascript:alert(1)"},
		{"newline injected scheme", "java\nscript:alert(1)"},
		{"crlf injected url", "http://evil.com\r\nSet-Cookie: evil=1"},
	}

	r, cfg, _ := testRouterDev(t)

	for _, tc := range maliciousURLs {
		t.Run("Scheme_"+tc.name, func(t *testing.T) {
			// Force malicious URL onto config
			cfg.AccountURL = tc.url
			cfg.EnrollURL = tc.url

			// Request public status page
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("GET / returned %d, want 200", rec.Code)
			}

			body := rec.Body.String()

			// Must not render as link
			if strings.Contains(body, `<a href="javascript:`) {
				t.Fatalf("critical XSS: public page rendered <a href=\"javascript:...> link for %s", tc.url)
			}
			if strings.Contains(body, `<a href="data:`) {
				t.Fatalf("critical XSS: public page rendered <a href=\"data:...> link for %s", tc.url)
			}
			if strings.Contains(body, `<a href="vbscript:`) {
				t.Fatalf("critical XSS: public page rendered <a href=\"vbscript:...> link for %s", tc.url)
			}
			if strings.Contains(body, `<a href="file:`) {
				t.Fatalf("critical path traversal: public page rendered <a href=\"file:...> link for %s", tc.url)
			}
			if strings.Contains(body, "Cuenta") || strings.Contains(body, "Registro") {
				t.Fatalf("public footer rendered Cuenta/Registro links for disallowed URL %q", tc.url)
			}
		})
	}

	// Verify valid HTTP/HTTPS URLs ARE rendered and have rel="noopener noreferrer"
	t.Run("Valid URLs Rendered With rel Noopener", func(t *testing.T) {
		cfg.AccountURL = "https://auth.example.com/account"
		cfg.EnrollURL = "https://auth.example.com/enroll"

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET / returned %d, want 200", rec.Code)
		}

		body := rec.Body.String()
		expectedAccount := `<a href="https://auth.example.com/account" rel="noopener noreferrer">Cuenta</a>`
		expectedEnroll := `<a href="https://auth.example.com/enroll" rel="noopener noreferrer">Registro</a>`

		if !strings.Contains(body, expectedAccount) {
			t.Fatalf("expected account link %q in HTML, got:\n%s", expectedAccount, body)
		}
		if !strings.Contains(body, expectedEnroll) {
			t.Fatalf("expected enroll link %q in HTML, got:\n%s", expectedEnroll, body)
		}
	})
}

// ----------------------------------------------------------------------------
// Challenge 5: IP Rate Limiting & Retry-After
// ----------------------------------------------------------------------------

func TestAdversarialIPRateLimiting(t *testing.T) {
	t.Run("IP Rate Limiter Burst Exhaustion and Retry-After", func(t *testing.T) {
		limiter := handlers.NewIPRateLimiter(1.0, 5.0) // 1 token/sec, burst 5
		middleware := handlers.RateLimitMiddleware(limiter)
		dummyHandler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		attackerIP := "203.0.113.50"

		// First 5 requests should pass under burst limit
		for i := 1; i <= 5; i++ {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.RemoteAddr = attackerIP + ":12345"
			rec := httptest.NewRecorder()
			dummyHandler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("request %d from %s returned %d, want 200 OK", i, attackerIP, rec.Code)
			}
		}

		// 6th request immediately after must be blocked with 429 Too Many Requests
		req6 := httptest.NewRequest(http.MethodGet, "/test", nil)
		req6.RemoteAddr = attackerIP + ":12345"
		rec6 := httptest.NewRecorder()
		dummyHandler.ServeHTTP(rec6, req6)

		if rec6.Code != http.StatusTooManyRequests {
			t.Fatalf("6th request returned %d, want 429 Too Many Requests", rec6.Code)
		}
		if retryAfter := rec6.Header().Get("Retry-After"); retryAfter != "60" {
			t.Fatalf("Retry-After header = %q, want '60'", retryAfter)
		}

		// Different IP should NOT be blocked (per-IP token bucket isolation)
		legitimateIP := "203.0.113.51"
		reqLegit := httptest.NewRequest(http.MethodGet, "/test", nil)
		reqLegit.RemoteAddr = legitimateIP + ":12345"
		recLegit := httptest.NewRecorder()
		dummyHandler.ServeHTTP(recLegit, reqLegit)

		if recLegit.Code != http.StatusOK {
			t.Fatalf("request from separate IP %s returned %d, want 200 OK (IP isolation failed)",
				legitimateIP, recLegit.Code)
		}
	})

	t.Run("Full Router Auth Rate Limiting on /auth/login", func(t *testing.T) {
		fp := newFakeProvider(t)
		r, _, _ := oidcRouter(t, fp, "ops-admins", "")

		clientIP := "198.51.100.77"

		// Router has burst capacity 60.0 on auth endpoints.
		// Send 60 requests: all should be accepted by rate limiter (resulting in 303 redirect to IdP).
		for i := 1; i <= 60; i++ {
			req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
			req.RemoteAddr = clientIP + ":12345"
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code == http.StatusTooManyRequests {
				t.Fatalf("unexpected 429 on request %d (under burst capacity 60)", i)
			}
			if rec.Code != http.StatusSeeOther {
				t.Fatalf("request %d returned %d, want 303 See Other", i, rec.Code)
			}
		}

		// 61st request must trigger rate limit: 429 Too Many Requests with Retry-After: 60
		req61 := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
		req61.RemoteAddr = clientIP + ":12345"
		rec61 := httptest.NewRecorder()
		r.ServeHTTP(rec61, req61)

		if rec61.Code != http.StatusTooManyRequests {
			t.Fatalf("61st request returned %d, want 429 Too Many Requests", rec61.Code)
		}
		if retryAfter := rec61.Header().Get("Retry-After"); retryAfter != "60" {
			t.Fatalf("expected Retry-After: 60, got %q", retryAfter)
		}

		// Different client IP is still permitted
		otherClientIP := "198.51.100.78"
		reqOther := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
		reqOther.RemoteAddr = otherClientIP + ":12345"
		recOther := httptest.NewRecorder()
		r.ServeHTTP(recOther, reqOther)

		if recOther.Code != http.StatusSeeOther {
			t.Fatalf("request from unthrottled IP %s returned %d, want 303 See Other",
				otherClientIP, recOther.Code)
		}
	})

	t.Run("X-Forwarded-For Spoofing Cannot Bypass Rate Limiter", func(t *testing.T) {
		fp := newFakeProvider(t)
		r, _, _ := oidcRouter(t, fp, "ops-admins", "")

		attackerRemote := "198.51.100.200:54321"
		for i := 1; i <= 60; i++ {
			req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
			req.RemoteAddr = attackerRemote
			req.Header.Set("X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusSeeOther {
				t.Fatalf("request %d returned %d, want 303 See Other", i, rec.Code)
			}
		}

		req61 := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
		req61.RemoteAddr = attackerRemote
		req61.Header.Set("X-Forwarded-For", "203.0.113.250")
		rec61 := httptest.NewRecorder()
		r.ServeHTTP(rec61, req61)
		if rec61.Code != http.StatusTooManyRequests {
			t.Fatalf("61st spoofed-XFF request returned %d, want 429 Too Many Requests", rec61.Code)
		}
	})

	t.Run("Full Router Auth Rate Limiting on /auth/callback", func(t *testing.T) {
		fp := newFakeProvider(t)
		r, _, _ := oidcRouter(t, fp, "ops-admins", "")

		clientIP := "198.51.100.88"

		// Send 60 requests to /auth/callback
		for i := 1; i <= 60; i++ {
			req := httptest.NewRequest(http.MethodGet, "/auth/callback?code=x&state=y", nil)
			req.RemoteAddr = clientIP + ":12345"
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code == http.StatusTooManyRequests {
				t.Fatalf("unexpected 429 on request %d", i)
			}
		}

		// 61st request must be 429
		req61 := httptest.NewRequest(http.MethodGet, "/auth/callback?code=x&state=y", nil)
		req61.RemoteAddr = clientIP + ":12345"
		rec61 := httptest.NewRecorder()
		r.ServeHTTP(rec61, req61)

		if rec61.Code != http.StatusTooManyRequests {
			t.Fatalf("61st request to /auth/callback returned %d, want 429 Too Many Requests", rec61.Code)
		}
		if retryAfter := rec61.Header().Get("Retry-After"); retryAfter != "60" {
			t.Fatalf("Retry-After = %q, want '60'", retryAfter)
		}
	})

	t.Run("Full Router Auth Rate Limiting on /api/auth/backchannel-logout", func(t *testing.T) {
		fp := newFakeProvider(t)
		r, _, _ := oidcRouter(t, fp, "ops-admins", "")

		clientIP := "198.51.100.99"

		// Send 60 requests to /api/auth/backchannel-logout
		for i := 1; i <= 60; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/backchannel-logout", strings.NewReader("logout_token=dummy"))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.RemoteAddr = clientIP + ":12345"
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code == http.StatusTooManyRequests {
				t.Fatalf("unexpected 429 on request %d", i)
			}
		}

		// 61st request must be 429
		req61 := httptest.NewRequest(http.MethodPost, "/api/auth/backchannel-logout", strings.NewReader("logout_token=dummy"))
		req61.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req61.RemoteAddr = clientIP + ":12345"
		rec61 := httptest.NewRecorder()
		r.ServeHTTP(rec61, req61)

		if rec61.Code != http.StatusTooManyRequests {
			t.Fatalf("61st request to /api/auth/backchannel-logout returned %d, want 429 Too Many Requests", rec61.Code)
		}
		if retryAfter := rec61.Header().Get("Retry-After"); retryAfter != "60" {
			t.Fatalf("Retry-After = %q, want '60'", retryAfter)
		}
	})

	t.Run("Public Endpoints Are Not Throttled by Auth Rate Limiter", func(t *testing.T) {
		fp := newFakeProvider(t)
		r, _, _ := oidcRouter(t, fp, "ops-admins", "")

		spamIP := "198.51.100.123"

		// Test public endpoints: /, /healthz, /api/status.json
		publicPaths := []string{"/", "/healthz", "/api/status.json"}
		for _, path := range publicPaths {
			for i := 1; i <= 65; i++ {
				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.RemoteAddr = spamIP + ":12345"
				rec := httptest.NewRecorder()
				r.ServeHTTP(rec, req)

				if rec.Code == http.StatusTooManyRequests {
					t.Fatalf("public path %s throttled with 429 on request %d; public paths should NOT be subject to auth rate limit",
						path, i)
				}
				if rec.Code != http.StatusOK {
					t.Fatalf("public path %s returned status %d on request %d", path, rec.Code, i)
				}
			}
		}
	})
}
