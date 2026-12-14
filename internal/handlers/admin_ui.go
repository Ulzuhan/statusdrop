package handlers

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"html"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/database"
)

func redirectAdminUI(w http.ResponseWriter, r *http.Request, queryKey, code string) {
	p := navigationPreferences(r)
	q := url.Values{queryKey: {code}}
	if p.language != "en" {
		q.Set("lang", p.language)
	}
	if p.mode != "system" {
		q.Set("kc_theme", p.mode)
	}
	if p.filter != "" {
		q.Set("visibility", p.filter)
	}
	if r.URL.Query().Get("tab") == "incidents" {
		q.Set("tab", "incidents")
	}
	http.Redirect(w, r, "/admin?"+q.Encode(), http.StatusSeeOther)
}

//go:embed assets/admin.html
var basicAdminHTML string

var basicAdmin = template.Must(template.New("admin").Funcs(template.FuncMap{
	"notes": func(raw string) []database.IncidentUpdate {
		var notes []database.IncidentUpdate
		_ = json.Unmarshal([]byte(raw), &notes)
		return notes
	},
	"date": func(t int64) string { return time.Unix(t, 0).UTC().Format("2006-01-02 15:04 UTC") },
}).Parse(basicAdminHTML))

func (h *Handler) adminDashboard(w http.ResponseWriter, r *http.Request) {
	monitors, err := database.ListMonitors(h.db)
	if err != nil {
		writeError(w, 500, "internal", "could not list monitors")
		return
	}
	open, err := database.ListOpenIncidents(h.db)
	if err != nil {
		writeError(w, 500, "internal", "could not list incidents")
		return
	}
	checks, err := database.LatestChecksAll(h.db)
	if err != nil {
		writeError(w, 500, "internal", "could not read checks")
		return
	}
	recent, err := database.ListAllIncidents(h.db, 20)
	if err != nil {
		writeError(w, 500, "internal", "could not list incidents")
		return
	}
	prefs := navigationPreferences(r)
	t := messages[prefs.language]
	names := map[string]string{}
	var visible []*database.Monitor
	var closed []*database.Incident
	for _, m := range monitors {
		names[m.ID] = m.Name
		if prefs.filter == "public" && m.Public != 1 || prefs.filter == "internal" && m.Public == 1 {
			continue
		}
		visible = append(visible, m)
	}
	for _, inc := range recent {
		if inc.ClosedAt != nil && len(closed) < 10 {
			closed = append(closed, inc)
		}
	}
	var notice string
	bad := false
	switch k := r.URL.Query().Get("err"); k {
	case "invalid_input", "incident_exists", "not_found", "internal_error":
		notice = t[k]
		bad = true
	default:
		switch k := r.URL.Query().Get("msg"); k {
		case "monitor_created", "monitor_updated", "monitor_deleted", "incident_opened", "incident_closed", "note_added":
			notice = t[k]
		}
	}
	username := "admin"
	if sess, ok := r.Context().Value(sessionKey{}).(*auth.Session); ok && sess != nil && sess.Username != "" {
		username = sess.Username
	}
	var b strings.Builder
	var actions strings.Builder
	actions.WriteString(`<details name="kn" class="profile"><summary aria-label="` + prefs.text["account"] + `"><svg class="kn-icon" aria-hidden="true"><use href="/static/kc/icons-v1.svg#user"></use></svg></summary><div class="kn-pop"><strong>` + html.EscapeString(username) + `</strong>`)
	if h.cfg.FooterLinks {
		actions.WriteString(`<a href="` + kcAccountURL + `">` + prefs.text["tools"] + `</a>`)
	}
	if isAllowedURL(h.cfg.AccountURL) {
		actions.WriteString(`<a href="` + html.EscapeString(h.cfg.AccountURL) + `" rel="noopener noreferrer">` + prefs.text["account"] + `</a>`)
	}
	actions.WriteString(`<form class="inline" method="POST" action="/auth/logout"><button type="submit">` + prefs.text["logout"] + `</button></form></div></details>`)

	interval := h.cfg.CheckIntervalS
	h.startPage(&b, prefs, t["manage"]+" — "+h.cfg.Title, "⚙", actions.String(), true, true, map[string]any{
		"admin": true, "monitors": monitors, "checks": checks, "open": open, "closed": closed, "interval": interval, "notice": notice, "error": bad,
	})
	query := html.UnescapeString(prefs.query(prefs.language, prefs.mode))
	err = basicAdmin.Execute(&b, map[string]any{"t": t, "query": query, "filters": html.UnescapeString(prefs.path("/admin")), "visible": visible, "monitors": monitors, "names": names, "open": open, "closed": closed, "checks": checks, "interval": interval, "notice": notice, "bad": bad})
	if err != nil {
		writeError(w, 500, "internal", "could not render monitors")
		return
	}
	h.finishPage(w, r, &b, prefs, true)
}
func (h *Handler) adminUICreateMonitor(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	}
	interval := h.cfg.CheckIntervalS
	if raw := strings.TrimSpace(r.PostFormValue("interval_s")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			redirectAdminUI(w, r, "err", "invalid_input")
			return
		}
		interval = v
	}
	pub := 0
	if rawPub := strings.TrimSpace(r.PostFormValue("public")); rawPub != "" {
		v, err := strconv.Atoi(rawPub)
		if err != nil || (v != 0 && v != 1) {
			redirectAdminUI(w, r, "err", "invalid_input")
			return
		}
		pub = v
	}
	if _, err := database.CreateMonitorWithVisibility(h.db, r.PostFormValue("name"), r.PostFormValue("kind"), r.PostFormValue("target"), interval, pub); err != nil {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	}
	redirectAdminUI(w, r, "msg", "monitor_created")
}

func (h *Handler) adminUIToggleMonitor(w http.ResponseWriter, r *http.Request) {
	m, err := database.GetMonitor(h.db, chi.URLParam(r, "id"))
	if errors.Is(err, sql.ErrNoRows) {
		redirectAdminUI(w, r, "err", "not_found")
		return
	}
	if err != nil {
		redirectAdminUI(w, r, "err", "internal_error")
		return
	}
	nextActive := 1
	if m.Active == 1 {
		nextActive = 0
	}
	if _, err := database.UpdateMonitor(h.db, m.ID, m.Name, m.Kind, m.Target, m.IntervalS, nextActive); err != nil {
		redirectAdminUI(w, r, "err", "internal_error")
		return
	}
	redirectAdminUI(w, r, "msg", "monitor_updated")
}

func (h *Handler) adminUIToggleMonitorVisibility(w http.ResponseWriter, r *http.Request) {
	m, err := database.GetMonitor(h.db, chi.URLParam(r, "id"))
	if errors.Is(err, sql.ErrNoRows) {
		redirectAdminUI(w, r, "err", "not_found")
		return
	}
	if err != nil {
		redirectAdminUI(w, r, "err", "internal_error")
		return
	}
	nextPublic := 1
	if m.Public == 1 {
		nextPublic = 0
	}
	if _, err := database.UpdateMonitorFull(h.db, m.ID, m.Name, m.Kind, m.Target, m.IntervalS, -1, nextPublic); err != nil {
		redirectAdminUI(w, r, "err", "internal_error")
		return
	}
	redirectAdminUI(w, r, "msg", "monitor_updated")
}

func (h *Handler) adminUIEditMonitor(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	}
	interval := 0
	if raw := strings.TrimSpace(r.PostFormValue("interval_s")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			redirectAdminUI(w, r, "err", "invalid_input")
			return
		}
		interval = v
	}
	pub := -1
	if rawPub := strings.TrimSpace(r.PostFormValue("public")); rawPub != "" {
		v, err := strconv.Atoi(rawPub)
		if err != nil || (v != 0 && v != 1) {
			redirectAdminUI(w, r, "err", "invalid_input")
			return
		}
		pub = v
	}
	if _, err := database.UpdateMonitorFull(h.db, chi.URLParam(r, "id"), r.PostFormValue("name"), r.PostFormValue("kind"), r.PostFormValue("target"), interval, -1, pub); errors.Is(err, sql.ErrNoRows) {
		redirectAdminUI(w, r, "err", "not_found")
		return
	} else if err != nil {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	}
	redirectAdminUI(w, r, "msg", "monitor_updated")
}

func (h *Handler) adminUIDeleteMonitor(w http.ResponseWriter, r *http.Request) {
	if err := database.DeleteMonitor(h.db, chi.URLParam(r, "id")); errors.Is(err, sql.ErrNoRows) {
		redirectAdminUI(w, r, "err", "not_found")
		return
	} else if err != nil {
		redirectAdminUI(w, r, "err", "internal_error")
		return
	}
	redirectAdminUI(w, r, "msg", "monitor_deleted")
}

func (h *Handler) adminUIOpenIncident(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	}
	monID := strings.TrimSpace(r.PostFormValue("monitor_id"))
	title := strings.TrimSpace(r.PostFormValue("title"))
	if monID == "" || title == "" {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	}
	if _, err := database.GetMonitor(h.db, monID); errors.Is(err, sql.ErrNoRows) {
		redirectAdminUI(w, r, "err", "not_found")
		return
	} else if err != nil {
		redirectAdminUI(w, r, "err", "internal_error")
		return
	}
	if inc, err := database.CreateIncidentStrict(h.db, monID, title, time.Now().Unix()); errors.Is(err, database.ErrIncidentAlreadyOpen) {
		redirectAdminUI(w, r, "err", "incident_exists")
		return
	} else if err != nil {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	} else {
		h.notifyIncident("incident.opened", inc, "")
	}
	redirectAdminUI(w, r, "msg", "incident_opened")
}

func (h *Handler) adminUICloseIncident(w http.ResponseWriter, r *http.Request) {
	if inc, err := database.CloseIncident(h.db, chi.URLParam(r, "id"), time.Now().Unix()); errors.Is(err, sql.ErrNoRows) {
		redirectAdminUI(w, r, "err", "not_found")
		return
	} else if err != nil {
		redirectAdminUI(w, r, "err", "internal_error")
		return
	} else {
		h.notifyIncident("incident.closed", inc, "")
	}
	redirectAdminUI(w, r, "msg", "incident_closed")
}

func (h *Handler) adminUIAddIncidentUpdate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	}
	msg := r.PostFormValue("message")
	if inc, err := database.AddIncidentUpdate(h.db, chi.URLParam(r, "id"), msg, time.Now().Unix()); errors.Is(err, sql.ErrNoRows) {
		redirectAdminUI(w, r, "err", "not_found")
		return
	} else if err != nil {
		redirectAdminUI(w, r, "err", "invalid_input")
		return
	} else {
		h.notifyIncident("incident.updated", inc, msg)
	}
	redirectAdminUI(w, r, "msg", "note_added")
}
