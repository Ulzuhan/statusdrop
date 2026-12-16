package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const (
	SessionCookieName = "statusdrop_session"
	StateCookieName   = "statusdrop_oidc_state"
	// Enforced server-side as well as in the browser: 12h, no sliding renewal.
	SessionTTL = 12 * time.Hour
)

type AuthService struct {
	mu           sync.Mutex // protects lazy provider initialization
	db           *database.DB
	cfg          *config.Config
	oauth2Config *oauth2.Config
	verifier     *oidc.IDTokenVerifier
	provider     *oidc.Provider
}

func NewAuthService(cfg *config.Config, db *database.DB) *AuthService {
	as := &AuthService{cfg: cfg, db: db}
	if !cfg.IsOIDCConfigured() {
		log.Println("[AUTH] OIDC not configured; admin needs DEV_MODE on loopback.")
		return as
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	provider, err := discoverProvider(ctx, cfg.OIDCIssuerURL, cfg.OIDCInternalBase)
	if err != nil {
		log.Printf("[AUTH] OIDC discovery at %s failed: %v (will retry on login)", cfg.OIDCIssuerURL, err)
		return as
	}
	as.useProvider(provider)
	log.Printf("[AUTH] OIDC provider configured for %s", cfg.OIDCIssuerURL)
	return as
}

func (a *AuthService) sessionTTL() time.Duration {
	if a.cfg != nil && a.cfg.SessionTTLHours > 0 {
		return time.Duration(a.cfg.SessionTTLHours) * time.Hour
	}
	return SessionTTL
}

func (a *AuthService) useProvider(provider *oidc.Provider) {
	endpoint := provider.Endpoint()
	if mapped, err := publicAuthEndpoint(endpoint, a.cfg.OIDCIssuerURL); err == nil {
		endpoint = mapped
	} else {
		log.Printf("[AUTH] Could not map the authorization endpoint to the public origin: %v", err)
	}
	endpoint.AuthStyle = oauth2.AuthStyleInParams
	a.provider = provider
	a.verifier = provider.Verifier(&oidc.Config{
		ClientID: a.cfg.OIDCClientID,
		// Issuer checked by hand in HandleCallback against isValidIssuer:
		// with an internal base there are two legitimate issuers.
		SkipIssuerCheck:      a.cfg.OIDCInternalBase != "",
		SupportedSigningAlgs: []string{oidc.ES256, oidc.RS256},
	})
	a.oauth2Config = &oauth2.Config{
		ClientID:     a.cfg.OIDCClientID,
		ClientSecret: a.cfg.OIDCClientSecret,
		RedirectURL:  a.cfg.OIDCRedirectURI,
		Endpoint:     endpoint,
		// No "groups" scope on purpose: providers carry membership in the
		// profile claims, and asking for an undefined scope fails the whole
		// sign-in with invalid_scope for a claim we already get.
		Scopes: []string{oidc.ScopeOpenID, "profile", "email"},
	}
}

// GetAuthURL starts the code flow: CSRF state plus nonce and PKCE verifier
// sealed in a short-lived cookie, authorization URL for the browser.
func (a *AuthService) GetAuthURL(w http.ResponseWriter) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.oauth2Config == nil {
		if err := a.reinitProvider(); err != nil {
			return "", fmt.Errorf("OIDC is not available: %w", err)
		}
	}
	state := randomKey(16)
	nonce := randomKey(16)
	verifier, challenge, err := generatePKCE()
	if err != nil {
		return "", fmt.Errorf("failed to generate PKCE challenge: %w", err)
	}

	payload := state + ":" + nonce + ":" + verifier
	sealed, err := a.seal([]byte(payload))
	if err != nil {
		return "", fmt.Errorf("failed to seal state cookie: %w", err)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     StateCookieName,
		Value:    sealed,
		Path:     "/",
		MaxAge:   300,
		Expires:  time.Now().Add(300 * time.Second),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   !a.cfg.DevMode,
	})
	return a.oauth2Config.AuthCodeURL(state,
		oidc.Nonce(nonce),
		oauth2.SetAuthURLParam("code_challenge", challenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
	), nil
}

// HandleCallback verifies state, nonce, issuer and signature, loads live
// groups from UserInfo (the authorization source, not the token snapshot)
// and persists a server-side session bound to the access token lifetime.
func (a *AuthService) HandleCallback(r *http.Request) (*Session, error) {
	a.mu.Lock()
	if a.oauth2Config == nil {
		if err := a.reinitProvider(); err != nil {
			a.mu.Unlock()
			return nil, errors.New("OIDC is not configured")
		}
	}
	oauth2Config := a.oauth2Config
	verifier := a.verifier
	provider := a.provider
	a.mu.Unlock()

	stateCookie, err := r.Cookie(StateCookieName)
	if err != nil {
		return nil, errors.New("missing OIDC state cookie")
	}
	unsealed, err := a.unseal(stateCookie.Value)
	if err != nil {
		return nil, errors.New("invalid or unsealed OIDC state cookie")
	}
	parts := strings.Split(string(unsealed), ":")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return nil, errors.New("invalid state cookie format")
	}
	if q := r.URL.Query().Get("state"); q == "" || subtle.ConstantTimeCompare([]byte(q), []byte(parts[0])) != 1 {
		return nil, errors.New("invalid or mismatched OIDC state (possible CSRF)")
	}

	if errParam := r.URL.Query().Get("error"); errParam != "" {
		errDesc := r.URL.Query().Get("error_description")
		if errDesc != "" {
			return nil, fmt.Errorf("OIDC provider returned error %q: %s", errParam, errDesc)
		}
		return nil, fmt.Errorf("OIDC provider returned error %q", errParam)
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		return nil, errors.New("missing authorization code in callback")
	}

	exchangeOpts := []oauth2.AuthCodeOption{
		oauth2.SetAuthURLParam("code_verifier", parts[2]),
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	oauth2Token, err := oauth2Config.Exchange(ctx, code, exchangeOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange token: %w", err)
	}
	rawIDToken, ok := oauth2Token.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("missing id_token in token response")
	}
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("failed to verify ID token: %w", err)
	}
	if !isValidIssuer(idToken.Issuer, a.cfg.OIDCIssuerURL, a.cfg.OIDCInternalBase) {
		return nil, fmt.Errorf("ID token issued by an unexpected provider: %q", idToken.Issuer)
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(parts[1])) != 1 {
		return nil, errors.New("ID token nonce does not match")
	}

	var claims struct {
		Subject           string   `json:"sub"`
		EmailVerified     bool     `json:"email_verified"`
		PreferredUsername string   `json:"preferred_username"`
		Email             string   `json:"email"`
		Name              string   `json:"name"`
		Groups            []string `json:"groups"`
		SID               string   `json:"sid"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("failed to parse token claims: %w", err)
	}
	username := claims.PreferredUsername
	if username == "" {
		username = claims.Email
	}
	if username == "" {
		username = claims.Subject
	}
	session := &Session{
		UserID:        claims.Subject,
		EmailVerified: claims.EmailVerified,
		Username:      username,
		Email:         claims.Email,
		Groups:        claims.Groups,
		CreatedAt:     time.Now().Unix(),
	}
	if err := a.authorizeWithProvider(ctx, provider, oauth2Token, session); err != nil {
		return nil, err
	}
	session.IsAdmin = a.cfg.IsAdmin(session.Username, session.Groups)
	if err := a.saveOIDCSession(ctx, session, claims.SID, oauth2Token); err != nil {
		return nil, err
	}
	return session, nil
}

// SetSessionCookie seals the session into an HttpOnly cookie. The cookie
// carries identity; the access token it is bound to stays server-side.
func (a *AuthService) SetSessionCookie(w http.ResponseWriter, session *Session) error {
	issued := *session
	if issued.CreatedAt == 0 {
		issued.CreatedAt = time.Now().Unix()
	}
	data, err := json.Marshal(issued)
	if err != nil {
		return err
	}
	sealed, err := seal(data, a.cfg.SessionSecret)
	if err != nil {
		return err
	}
	ttl := a.sessionTTL()
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    sealed,
		Path:     "/",
		MaxAge:   int(ttl / time.Second),
		Expires:  time.Now().Add(ttl),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   !a.cfg.DevMode,
	})
	return nil
}

func (a *AuthService) ClearSessionCookie(w http.ResponseWriter) {
	for _, name := range []string{SessionCookieName, StateCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Expires:  time.Unix(1, 0),
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   !a.cfg.DevMode,
		})
	}
}

// GetSession opens the cookie and re-authorizes against live UserInfo.
// A forged cookie fails the seal; an expired or revoked one fails the
// store or the provider. There is no cached-groups fallback: when the
// provider cannot be reached, access is denied, not granted on stale data.
func (a *AuthService) GetSession(r *http.Request) (*Session, error) {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil || cookie.Value == "" {
		if a.cfg.DevMode && !a.cfg.IsOIDCConfigured() {
			return &Session{
				UserID: "dev-user-id", Username: "dev-user",
				Email: "dev@localhost", IsAdmin: true, CreatedAt: time.Now().Unix(),
			}, nil
		}
		return nil, errors.New("no session cookie found")
	}
	raw, err := openSeal(cookie.Value, a.cfg.SessionSecret)
	if err != nil {
		return nil, err
	}
	var session Session
	if err := json.Unmarshal(raw, &session); err != nil {
		return nil, err
	}
	now := time.Now().Unix()
	if session.CreatedAt <= 0 || session.CreatedAt > now+60 || now-session.CreatedAt >= int64(a.sessionTTL()/time.Second) {
		return nil, errors.New("expired or invalid session timestamp")
	}
	if a.cfg.IsOIDCConfigured() {
		if err := a.authorizeSession(r.Context(), &session); err != nil {
			return nil, err
		}
	}
	session.IsAdmin = a.cfg.IsAdmin(session.Username, session.Groups) ||
		(a.cfg.DevMode && !a.cfg.IsOIDCConfigured() && session.Username == "dev-user")
	return &session, nil
}

func (a *AuthService) reinitProvider() error {
	if !a.cfg.IsOIDCConfigured() {
		return errors.New("OIDC configuration is missing (issuer and client ID)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	provider, err := discoverProvider(ctx, a.cfg.OIDCIssuerURL, a.cfg.OIDCInternalBase)
	if err != nil {
		return err
	}
	a.useProvider(provider)
	return nil
}

func randomKey(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (a *AuthService) seal(plaintext []byte) (string, error) {
	return seal(plaintext, a.cfg.SessionSecret)
}

func (a *AuthService) unseal(encoded string) ([]byte, error) {
	return openSeal(encoded, a.cfg.SessionSecret)
}

func generatePKCE() (verifier, challenge string, err error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(h[:])
	return verifier, challenge, nil
}
