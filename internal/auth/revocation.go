package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var errAccessRevoked = errors.New("OIDC access is no longer authorized")

func (a *AuthService) currentProvider() (*oidc.Provider, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.provider == nil {
		if err := a.reinitProvider(); err != nil {
			return nil, err
		}
	}
	return a.provider, nil
}

// authorizeWithProvider makes live UserInfo the authorization source. No
// refresh, no cached-claims fallback: an expired credential means signing
// in again, and a user dropped from the required group is denied here.
func (a *AuthService) authorizeWithProvider(ctx context.Context, provider *oidc.Provider, token *oauth2.Token, session *Session) error {
	if !token.Valid() {
		return errAccessRevoked
	}
	info, err := provider.UserInfo(ctx, oauth2.StaticTokenSource(token))
	if err != nil {
		// Never forward a provider error body: it can carry credentials.
		return errors.New("could not verify current OIDC authorization")
	}
	if info.Subject == "" || info.Subject != session.UserID {
		return errAccessRevoked
	}
	var rawClaims map[string]json.RawMessage
	if err := info.Claims(&rawClaims); err != nil {
		return errAccessRevoked
	}

	// Only a verified address can claim an invitation. Ownership always uses sub.
	if _, ok := rawClaims["email"]; ok {
		session.Email = info.Email
		session.EmailVerified = info.EmailVerified
	}
	var groups []string
	if _, hasGroupsInUserInfo := rawClaims["groups"]; hasGroupsInUserInfo {
		var claims struct {
			Groups []string `json:"groups"`
		}
		if err := info.Claims(&claims); err != nil {
			return errAccessRevoked
		}
		groups = claims.Groups
	} else if strings.Count(token.AccessToken, ".") == 2 {
		// Providers such as Supabase GoTrue return only `sub` from UserInfo
		// and carry `groups` in the signed JWT access_token.
		atVerifier := provider.Verifier(&oidc.Config{
			SkipClientIDCheck:    true,
			SkipIssuerCheck:      a.cfg.OIDCInternalBase != "",
			SupportedSigningAlgs: []string{oidc.ES256, oidc.RS256},
		})
		at, err := atVerifier.Verify(ctx, token.AccessToken)
		if err != nil || !isValidIssuer(at.Issuer, a.cfg.OIDCIssuerURL, a.cfg.OIDCInternalBase) {
			return errAccessRevoked
		}
		if at.Subject != "" && at.Subject != session.UserID {
			return errAccessRevoked
		}
		var atClaims struct {
			Groups []string `json:"groups"`
		}
		if err := at.Claims(&atClaims); err != nil {
			return errAccessRevoked
		}
		groups = atClaims.Groups
	}

	if a.cfg.RequiredGroup != "" {
		hasRequired := false
		for _, g := range groups {
			if strings.EqualFold(strings.TrimSpace(g), a.cfg.RequiredGroup) {
				hasRequired = true
				break
			}
		}
		if !hasRequired {
			return errAccessRevoked
		}
	}
	session.Groups = groups
	return nil
}

// saveOIDCSession binds the cookie session to the access token lifetime.
// Plaintext tokens never touch SQLite: only the sealed proof is stored.
func (a *AuthService) saveOIDCSession(ctx context.Context, session *Session, sid string, token *oauth2.Token) error {
	if a.db == nil || session.UserID == "" || token.AccessToken == "" || !token.Valid() {
		return errors.New("cannot establish a verifiable OIDC session")
	}
	ttlSec := int64(a.sessionTTL() / time.Second)
	tokenExpiry := session.CreatedAt + ttlSec
	if !token.Expiry.IsZero() {
		tokenExpiry = token.Expiry.Unix()
	}
	expires := min(tokenExpiry, session.CreatedAt+ttlSec)
	sealed, err := seal([]byte(token.AccessToken), a.cfg.SessionSecret)
	if err != nil {
		return err
	}
	session.SessionID = randomKey(32)
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM oidc_sessions WHERE expires_at <= ?`, time.Now().Unix()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO oidc_sessions (id, subject, sid, username, access_token, expires_at)
		VALUES (?, ?, ?, ?, ?, ?)`, session.SessionID, session.UserID, sid, session.Username, sealed, expires); err != nil {
		return err
	}
	return tx.Commit()
}

func (a *AuthService) authorizeSession(ctx context.Context, session *Session) error {
	if a.db == nil || session.SessionID == "" {
		// Also rejects every legacy cookie from before server sessions.
		return errAccessRevoked
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var sealed, subject, username string
	var expires int64
	if err := a.db.QueryRowContext(ctx, `SELECT subject, username, access_token, expires_at
		FROM oidc_sessions WHERE id = ?`, session.SessionID).
		Scan(&subject, &username, &sealed, &expires); err != nil {
		return errAccessRevoked
	}
	if subject != session.UserID || username != session.Username || expires <= time.Now().Unix() {
		return errAccessRevoked
	}
	raw, err := openSeal(sealed, a.cfg.SessionSecret)
	if err != nil {
		return errAccessRevoked
	}
	provider, err := a.currentProvider()
	if err != nil {
		return errors.New("OIDC provider unavailable")
	}
	err = a.authorizeWithProvider(ctx, provider,
		&oauth2.Token{AccessToken: string(raw), TokenType: "Bearer", Expiry: time.Unix(expires, 0)}, session)
	if err != nil {
		if errors.Is(err, errAccessRevoked) {
			_, _ = a.db.ExecContext(ctx, `DELETE FROM oidc_sessions WHERE id = ?`, session.SessionID)
		}
		return err
	}
	// A concurrent back-channel or local logout must not resurrect the row.
	var present int
	if err := a.db.QueryRowContext(ctx, `SELECT 1 FROM oidc_sessions WHERE id = ? AND expires_at > ?`,
		session.SessionID, time.Now().Unix()).Scan(&present); err != nil {
		return errAccessRevoked
	}
	return nil
}

// RevokeSession deletes the server-side row so a copied cookie dies too,
// without depending on UserInfo being reachable.
func (a *AuthService) RevokeSession(r *http.Request) error {
	if !a.cfg.IsOIDCConfigured() {
		return nil
	}
	if a.db == nil {
		return errors.New("session store unavailable")
	}
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		return nil
	}
	raw, err := openSeal(cookie.Value, a.cfg.SessionSecret)
	if err != nil {
		return nil
	}
	var session Session
	if json.Unmarshal(raw, &session) != nil || session.SessionID == "" {
		return nil
	}
	_, err = a.db.ExecContext(r.Context(), `DELETE FROM oidc_sessions WHERE id = ?`, session.SessionID)
	return err
}

// BackchannelLogout implements OIDC Back-Channel Logout 1.0: a signed
// logout_token (never a browser cookie) carrying sub and/or sid, with
// jti anti-replay. UserInfo stays the authorization guarantee when the
// provider never delivers this event.
func (a *AuthService) BackchannelLogout(ctx context.Context, raw string) error {
	if a.db == nil || raw == "" {
		return errAccessRevoked
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	provider, err := a.currentProvider()
	if err != nil {
		return err
	}
	// exp is optional on logout tokens; checked by hand below when present.
	verifier := provider.Verifier(&oidc.Config{
		ClientID:             a.cfg.OIDCClientID,
		SkipIssuerCheck:      a.cfg.OIDCInternalBase != "",
		SkipExpiryCheck:      true,
		SupportedSigningAlgs: []string{oidc.ES256, oidc.RS256},
	})
	token, err := verifier.Verify(ctx, raw)
	if err != nil || !isValidIssuer(token.Issuer, a.cfg.OIDCIssuerURL, a.cfg.OIDCInternalBase) {
		return errAccessRevoked
	}
	var claims struct {
		SID    string                     `json:"sid"`
		JTI    string                     `json:"jti"`
		IAT    int64                      `json:"iat"`
		EXP    *int64                     `json:"exp"`
		Events map[string]json.RawMessage `json:"events"`
	}
	var all map[string]json.RawMessage
	if token.Claims(&claims) != nil || token.Claims(&all) != nil {
		return errAccessRevoked
	}
	now := time.Now().Unix()
	_, nonce := all["nonce"]
	var event map[string]json.RawMessage
	if nonce || claims.JTI == "" || claims.IAT <= 0 || claims.IAT > now+60 || claims.IAT < now-300 ||
		(claims.EXP != nil && *claims.EXP <= now) || (token.Subject == "" && claims.SID == "") ||
		json.Unmarshal(claims.Events["http://schemas.openid.net/event/backchannel-logout"], &event) != nil || event == nil {
		return errAccessRevoked
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `DELETE FROM oidc_logout_jtis WHERE expires_at <= ?`, now); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO oidc_logout_jtis (jti, expires_at) VALUES (?, ?)`, claims.JTI, now+600); err != nil {
		return err
	}
	var delErr error
	if token.Subject != "" && claims.SID != "" {
		_, delErr = tx.ExecContext(ctx, `DELETE FROM oidc_sessions WHERE subject = ? AND sid = ?`, token.Subject, claims.SID)
	} else if token.Subject != "" {
		_, delErr = tx.ExecContext(ctx, `DELETE FROM oidc_sessions WHERE subject = ?`, token.Subject)
	} else {
		_, delErr = tx.ExecContext(ctx, `DELETE FROM oidc_sessions WHERE sid = ?`, claims.SID)
	}
	if delErr != nil {
		return delErr
	}
	return tx.Commit()
}
