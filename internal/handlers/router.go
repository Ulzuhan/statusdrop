package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
)

type Handler struct {
	cfg  *config.Config
	db   *database.DB
	auth *auth.AuthService
}

func NewRouter(cfg *config.Config, db *database.DB, authService *auth.AuthService) http.Handler {
	h := &Handler{cfg: cfg, db: db, auth: authService}
	ah := NewAuthHandler(cfg, authService)
	r := chi.NewRouter()
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})
	r.Use(middleware.Recoverer)
	r.Use(h.securityHeaders)

	authLimiter := NewIPRateLimiter(1.0, 60.0)
	authRateLimit := RateLimitMiddleware(authLimiter)

	r.Get("/healthz", h.healthz)
	r.Head("/healthz", h.healthz)
	r.Get("/robots.txt", h.robotsTXT)
	r.Head("/robots.txt", h.robotsTXT)
	r.Get("/", h.index)
	r.Head("/", h.index)
	r.Get("/api/status.json", h.statusJSON)
	r.Head("/api/status.json", h.statusJSON)
	r.Options("/api/status.json", h.optionsCORS)
	r.Get("/badge/{id}.svg", h.badge)
	r.Head("/badge/{id}.svg", h.badge)
	r.Options("/badge/{id}.svg", h.optionsCORS)
	r.Get("/api/monitors/{id}/uptime", h.uptime)
	r.Head("/api/monitors/{id}/uptime", h.uptime)
	r.Options("/api/monitors/{id}/uptime", h.optionsCORS)

	r.With(authRateLimit).Get("/auth/login", ah.Login)
	r.With(authRateLimit).Get("/auth/callback", ah.Callback)
	r.Post("/auth/logout", ah.Logout)
	r.Get("/auth/me", ah.Me)

	r.Route("/admin", func(r chi.Router) {
		r.Use(h.requireAdmin)
		r.Get("/monitors", h.adminListMonitors)
		r.Get("/monitors/{id}", h.adminGetMonitor)
		r.Post("/monitors", h.adminCreateMonitor)
		r.Put("/monitors/{id}", h.adminUpdateMonitor)
		r.Delete("/monitors/{id}", h.adminDeleteMonitor)
		r.Get("/incidents", h.adminListIncidents)
		r.Get("/incidents/{id}", h.adminGetIncident)
		r.Post("/incidents", h.adminOpenIncident)
		r.Post("/incidents/{id}/close", h.adminCloseIncident)
		r.Post("/incidents/{id}/updates", h.adminAddIncidentUpdate)
	})

	r.With(authRateLimit).Post("/api/auth/backchannel-logout", ah.BackchannelLogout)

	return r
}

func (h *Handler) optionsCORS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "*")
	w.Header().Set("Access-Control-Max-Age", "86400")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) robotsTXT(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte("User-agent: *\nAllow: /\nDisallow: /admin/\nDisallow: /auth/\nDisallow: /api/auth/\n"))
	}
}

func (h *Handler) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.cfg != nil && !h.cfg.DevMode {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("X-DNS-Prefetch-Control", "off")
		w.Header().Set("Permissions-Policy", "accelerometer=(), camera=(), geolocation=(), gyroscope=(), magnetometer=(), microphone=(), payment=(), usb=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self';")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	if err := h.db.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "db_unhealthy", "database unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "statusdrop"})
	}
}
