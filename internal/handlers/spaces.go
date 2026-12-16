package handlers

import (
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/spaces"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func afterLogin(next string, p preferences) string {
	path := "/app"
	if next == "/admin" {
		path = next
	}
	if id, ok := strings.CutPrefix(next, "/team/"); ok {
		if key, err := uuid.Parse(id); err == nil {
			path = "/team/" + key.String()
		}
	}
	return html.UnescapeString(p.path(path))
}

func (h *Handler) mountSpaces(r chi.Router, csrf *http.CrossOriginProtection) {
	r.Get("/app", h.workspaceShell)
	r.Get("/team/{id}", h.workspaceShell)
	r.Get("/s/{id}", h.workspaceShell)
	apiLimit := RateLimitMiddleware(NewIPRateLimiterWithConfig(6, 120, 10000, h.cfg.TrustedProxies))
	r.With(apiLimit).Get("/s/{id}/feed.xml", h.workspaceFeed)
	r.Route("/api/spaces", func(r chi.Router) {
		r.Use(csrf.Handler, apiLimit)
		r.Get("/", h.workspaceList)
		r.Post("/", h.workspaceList)
		r.Get("/{id}", h.workspaceBoard)
		r.Post("/{id}/{action}", h.workspaceChange)
	})
	r.With(apiLimit).Get("/api/boards/{audience}/{id}", h.workspaceBoard)
}

func (h *Handler) workspaceShell(w http.ResponseWriter, r *http.Request) {
	p := navigationPreferences(r)
	app := r.URL.Path == "/app"
	if app {
		if _, err := h.auth.GetSession(r); err != nil {
			http.Redirect(w, r, html.UnescapeString(p.path("/auth/login")), http.StatusSeeOther)
			return
		}
	} else if uuid.Validate(chi.URLParam(r, "id")) != nil {
		http.NotFound(w, r)
		return
	}
	var b strings.Builder
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	fmt.Fprintf(&b, `<!doctype html><html lang="%s" data-theme="%s"><head><meta charset="utf-8"><meta name="robots" content="noindex,nofollow"><meta name="viewport" content="width=device-width,initial-scale=1"><title>StatusDrop</title><link rel="icon" href="/static/kaicorp-mark.png"><link rel="stylesheet" href="/static/kc/nav.css"><link rel="stylesheet" href="/static/ui/spaces.css"><script type="module" src="/static/ui/spaces.js"></script></head><body>`, p.language, p.mode)
	if app {
		h.writeHeader(&b, p, true, `<span id="profile"></span>`)
	}
	fmt.Fprintf(&b, `<div id="app" data-account="%s"><noscript>%s</noscript></div></body></html>`, html.EscapeString(h.cfg.AccountURL), map[string]string{"es": "Activa JavaScript para ver el panel.", "en": "Enable JavaScript to view the dashboard.", "fr": "Activez JavaScript pour afficher le tableau de bord.", "de": "Zum Anzeigen JavaScript aktivieren."}[p.language])
	_, _ = io.WriteString(w, b.String())
}

// The stable key is scoped to the issuer. Display names and email addresses
// never identify owners. A verified email only binds a pending invitation.
func (h *Handler) spaceUser(w http.ResponseWriter, r *http.Request) (spaces.User, bool) {
	session, err := h.auth.GetSession(r)
	if err != nil || session == nil || session.UserID == "" || !h.cfg.IsOIDCConfigured() {
		writeError(w, 401, "login", "Sign in")
		return spaces.User{}, false
	}
	user := spaces.User{ID: fmt.Sprintf("%x", sha256.Sum256([]byte(h.cfg.OIDCIssuerURL+"\x00"+session.UserID)))}
	if session.EmailVerified {
		user.Email = strings.ToLower(strings.TrimSpace(session.Email))
	}
	return user, true
}
func spaceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, spaces.ErrDenied):
		writeError(w, 404, "denied", "Unavailable")
	case errors.Is(err, spaces.ErrConflict):
		writeError(w, 409, "conflict", "Refresh and retry")
	case errors.Is(err, spaces.ErrInput), errors.Is(err, spaces.ErrPublish), errors.Is(err, spaces.ErrLimit):
		writeError(w, 422, err.Error(), "Invalid request")
	default:
		writeError(w, 500, "failure", "Unavailable")
	}
}
func spaceJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" || r.Header.Get("X-StatusDrop") != "1" {
		writeError(w, 415, "invalid", "Expected JSON")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || dec.Decode(&struct{}{}) != io.EOF {
		spaceError(w, spaces.ErrInput)
		return false
	}
	return true
}
func (h *Handler) workspaceList(w http.ResponseWriter, r *http.Request) {
	user, ok := h.spaceUser(w, r)
	if !ok {
		return
	}
	created := ""
	if r.Method == "POST" {
		var c struct {
			Name     string `json:"name"`
			Personal bool   `json:"personal"`
		}
		if !spaceJSON(w, r, &c) {
			return
		}
		var err error
		created, err = h.spaces.Create(user, c.Name, c.Personal)
		if err != nil {
			spaceError(w, err)
			return
		}
	}
	list, err := h.spaces.List(user)
	if err != nil {
		spaceError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"spaces": list, "created": created, "email": user.Email})
}
func (h *Handler) workspaceBoard(w http.ResponseWriter, r *http.Request) {
	var user spaces.User
	audience := chi.URLParam(r, "audience")
	if audience == "" {
		audience = "owner"
	} else if audience != "team" && audience != "public" {
		spaceError(w, spaces.ErrDenied)
		return
	}
	if audience != "public" {
		var ok bool
		user, ok = h.spaceUser(w, r)
		if !ok {
			return
		}
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days == 0 {
		days = 30
	}
	b, err := h.spaces.Snapshot(user, chi.URLParam(r, "id"), audience, days)
	if err != nil {
		spaceError(w, err)
		return
	}
	writeJSON(w, 200, b)
}
func (h *Handler) workspaceChange(w http.ResponseWriter, r *http.Request) {
	user, ok := h.spaceUser(w, r)
	if !ok {
		return
	}
	var c spaces.Change
	if !spaceJSON(w, r, &c) {
		return
	}
	if err := h.spaces.Change(user, chi.URLParam(r, "id"), chi.URLParam(r, "action"), c); err != nil {
		spaceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type feedItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Date        string `xml:"pubDate"`
	Description string `xml:"description"`
}

func (h *Handler) workspaceFeed(w http.ResponseWriter, r *http.Request) {
	b, err := h.spaces.Snapshot(spaces.User{}, chi.URLParam(r, "id"), "public", 1)
	if err != nil {
		spaceError(w, err)
		return
	}
	var rss struct {
		XMLName     xml.Name   `xml:"rss"`
		Version     string     `xml:"version,attr"`
		Title       string     `xml:"channel>title"`
		Link        string     `xml:"channel>link"`
		Description string     `xml:"channel>description"`
		Items       []feedItem `xml:"channel>item"`
	}
	rss.Version = "2.0"
	rss.Title = b.Name
	rss.Description = b.Title
	rss.Link = h.cfg.PublicURL + "/s/" + b.ID
	for _, m := range b.Monitors {
		for _, i := range m.Issues {
			item := feedItem{Title: m.Name + " · " + i.Title, Link: rss.Link, Date: time.Unix(i.Opened, 0).UTC().Format(time.RFC1123Z), Description: i.Title}
			rss.Items = append(rss.Items, item)
			for _, update := range i.Updates {
				item.Description = update.Message
				item.Date = time.Unix(update.TS, 0).UTC().Format(time.RFC1123Z)
				rss.Items = append(rss.Items, item)
			}
			if i.Closed > 0 {
				item.Title = "✓ " + item.Title
				item.Description = item.Title
				item.Date = time.Unix(i.Closed, 0).UTC().Format(time.RFC1123Z)
				rss.Items = append(rss.Items, item)
			}
		}
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	_ = xml.NewEncoder(w).Encode(rss)
}
