package handlers

import (
	"html"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/config"
)

type AuthHandler struct {
	cfg  *config.Config
	auth *auth.AuthService
}

func NewAuthHandler(cfg *config.Config, authService *auth.AuthService) *AuthHandler {
	return &AuthHandler{cfg: cfg, auth: authService}
}

// Login starts the OIDC code flow, or mints a dev session on loopback.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if !h.cfg.IsOIDCConfigured() {
		if h.cfg.DevMode {
			_ = h.auth.SetSessionCookie(w, &auth.Session{
				UserID: "dev-user-id", Username: "dev-user",
				Email: "dev@localhost", IsAdmin: true,
			})
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
		http.Error(w, "OIDC authentication is not configured on this server.", http.StatusServiceUnavailable)
		return
	}
	if h.cfg.Workspaces {
		// Only local, reconstructed destinations can survive the OIDC round trip.
		dest := workspaceEntry(afterLogin(r.URL.Query().Get("next"), navigationPreferences(r)), r.URL.Query())
		http.SetCookie(w, &http.Cookie{Name: "statusdrop_return", Value: dest, Path: "/auth", MaxAge: 300, Secure: !h.cfg.DevMode, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	authURL, err := h.auth.GetAuthURL(w)
	if err != nil {
		log.Printf("[AUTH] Failed to initiate OIDC flow: %v", err)
		http.Error(w, "Authentication provider error", http.StatusInternalServerError)
		return
	}
	if h.cfg.Workspaces {
		if u, e := url.Parse(authURL); e == nil {
			q := u.Query()
			q.Set("ui_locales", navigationPreferences(r).language)
			u.RawQuery = q.Encode()
			authURL = u.String()
		}
	}
	http.Redirect(w, r, authURL, http.StatusSeeOther)
}

// Callback verifies the provider response and seals the session.
func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		errDesc := r.URL.Query().Get("error_description")
		log.Printf("[AUTH] OIDC provider returned error: %s (description: %s)", errParam, errDesc)
		http.SetCookie(w, &http.Cookie{
			Name:     auth.StateCookieName,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Expires:  time.Unix(1, 0),
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   !h.cfg.DevMode,
		})
		msg := "Authentication error: " + errParam
		if errDesc != "" {
			msg += " - " + errDesc
		}
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	session, err := h.auth.HandleCallback(r)
	if err != nil {
		log.Printf("[AUTH] OIDC callback verification failed: %v", err)
		http.Error(w, "Authentication failed.", http.StatusBadRequest)
		return
	}
	if err := h.auth.SetSessionCookie(w, session); err != nil {
		log.Printf("[AUTH] Failed to set session cookie: %v", err)
		http.Error(w, "Failed to establish session", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.StateCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   !h.cfg.DevMode,
	})
	log.Printf("[AUTH] User '%s' signed in via OIDC", session.Username)
	if h.cfg.Workspaces {
		dest := "/app"
		if c, err := r.Cookie("statusdrop_return"); err == nil {
			if u, e := url.Parse(c.Value); e == nil {
				dest = workspaceEntry(afterLogin(u.Path, navigationPreferences(&http.Request{URL: u})), u.Query())
			}
		}
		http.SetCookie(w, &http.Cookie{Name: "statusdrop_return", Path: "/auth", MaxAge: -1, Secure: !h.cfg.DevMode, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, dest, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// Logout revokes server-side and clears the browser cookies. It does not
// end the provider SSO session; that lives at the provider.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	if err := h.auth.RevokeSession(r); err != nil {
		http.Error(w, "Failed to revoke session", http.StatusServiceUnavailable)
		return
	}
	h.auth.ClearSessionCookie(w)
	dest := "/"
	if h.cfg.Workspaces {
		dest = html.UnescapeString(navigationPreferences(r).path("/"))
	}
	http.Redirect(w, r, dest, http.StatusSeeOther)
}

// BackchannelLogout accepts only a signed OIDC logout token, never a cookie.
func (h *AuthHandler) BackchannelLogout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		http.Error(w, "Invalid content type", http.StatusBadRequest)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil || len(r.PostForm["logout_token"]) != 1 {
		http.Error(w, "Invalid logout request", http.StatusBadRequest)
		return
	}
	if err := h.auth.BackchannelLogout(r.Context(), r.PostForm.Get("logout_token")); err != nil {
		http.Error(w, "Logout rejected", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Me reports who the caller is, or 401.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	session, err := h.auth.GetSession(r)
	if err != nil || session == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in at /auth/login")
		return
	}
	writeJSON(w, http.StatusOK, session)
}
