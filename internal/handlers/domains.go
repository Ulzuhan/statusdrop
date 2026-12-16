package handlers

import (
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/domains"
	"github.com/Ulzuhan/statusdrop/internal/spaces"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"io"
	"net/http"
)

func (h *Handler) workspaceDomain(w http.ResponseWriter, r *http.Request) {
	user, ok := h.spaceUser(w, r)
	if !ok {
		return
	}
	if h.domains == nil {
		http.NotFound(w, r)
		return
	}
	var cmd *domains.Command
	if r.Method == "POST" {
		cmd = &domains.Command{}
		if !spaceJSON(w, r, cmd) {
			return
		}
	}
	state, err := h.domains.Do(r.Context(), user.ID, chi.URLParam(r, "id"), cmd)
	if err == nil {
		writeJSON(w, 200, state)
		return
	}
	switch err {
	case domains.ErrDenied:
		spaceError(w, spaces.ErrDenied)
	case domains.ErrInput, domains.ErrPage, domains.ErrTaken:
		writeError(w, 422, err.Error(), "Invalid domain")
	case domains.ErrBusy, domains.ErrStale:
		writeError(w, 409, err.Error(), "Try again")
	default:
		spaceError(w, err)
	}
}

// NewPublicDomains is a separate listener. It never mounts the dashboard, identity,
// administration, private reader, subscription management or installation routes.
func NewPublicDomains(cfg *config.Config, store *spaces.Store, manager *domains.Manager) http.Handler {
	h := &Handler{cfg: cfg, spaces: store, domains: manager}
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, h.securityHeaders)
	r.Use(RateLimitMiddleware(NewIPRateLimiterWithConfig(8, 160, 10000, cfg.TrustedProxies)))
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !cfg.DevMode {
				w.Header().Set("Strict-Transport-Security", "max-age=86400")
			}
			w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
			w.Header().Set("Referrer-Policy", "no-referrer")
			r.Header.Del("Cookie")
			r.Header.Del("Authorization")
			probe := r.URL.Path == domains.ProbePath && r.Method == "GET"
			space, key, err := manager.Resolve(r.Host, probe)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			if probe {
				w.Header().Set("Content-Type", "text/plain")
				_, _ = io.WriteString(w, key)
				return
			}
			chi.RouteContext(r.Context()).URLParams.Add("id", space)
			next.ServeHTTP(w, r)
		})
	})
	root := func(w http.ResponseWriter, r *http.Request) {
		h.renderSpace(w, navigationPreferences(r), false, chi.URLParam(r, "id"))
	}
	r.Get("/", root)
	r.Head("/", root)
	r.Get("/feed.xml", h.workspaceFeed)
	r.Get("/static/kaicorp-mark.png", h.kaicorpMark)
	for _, f := range []string{"spaces.css", "spaces.js", "k-ribbon.svg"} {
		r.Handle("/static/ui/"+f, uiFiles())
	}
	for _, f := range []string{"nav.css", "sofia-sans-latin.woff2", "spacegrotesk-700.woff2"} {
		r.Handle("/static/kc/"+f, navigationFiles())
	}
	scoped := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if chi.URLParam(r, "requested") != chi.URLParam(r, "id") {
				http.NotFound(w, r)
				return
			}
			next(w, r)
		}
	}
	r.Get("/api/boards/public/{requested}", scoped(func(w http.ResponseWriter, r *http.Request) {
		chi.RouteContext(r.Context()).URLParams.Add("audience", "public")
		h.workspaceBoard(w, r)
	}))
	signup := RateLimitMiddleware(NewIPRateLimiterWithConfig(0.05, 8, 10000, cfg.TrustedProxies))
	r.With(http.NewCrossOriginProtection().Handler, signup).Post("/api/subscriptions/{requested}/subscribe", scoped(h.subscribe))
	return r
}
