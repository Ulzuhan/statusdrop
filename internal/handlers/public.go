package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

type monitorStatus struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Kind          string             `json:"kind"`
	Active        bool               `json:"active"`
	Up            bool               `json:"up"`
	Status        string             `json:"status"`
	Up24h         int                `json:"up_24h"`
	Down24h       int                `json:"down_24h"`
	UptimePct     *float64           `json:"uptime_pct_24h"`
	LatencyP9524h int                `json:"latency_p95_24h"`
	Incident      *database.Incident `json:"incident"`
}

const uptimeCacheTTL = 5 * time.Second

func (h *Handler) cachedUptime24h(now int64) (map[string]database.UptimeStats, error) {
	ver := h.db.CheckVersion()
	h.uptimeMu.Lock()
	defer h.uptimeMu.Unlock()

	if h.uptimeCache != nil && h.uptimeCacheVer == ver && time.Since(h.uptimeCacheAt) < uptimeCacheTTL {
		return h.uptimeCache, nil
	}
	stats, err := database.UptimeWindowAll(h.db, now-86400, now)
	if err != nil {
		return nil, err
	}
	h.uptimeCache = stats
	h.uptimeCacheVer = ver
	h.uptimeCacheAt = time.Now()
	return stats, nil
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("sso") == "1" {
		if sess, err := h.auth.GetSession(r); err == nil && sess != nil {
			if sess.IsAdmin {
				http.Redirect(w, r, "/admin", http.StatusFound)
			} else {
				http.Redirect(w, r, "/", http.StatusFound)
			}
			return
		}
		if h.cfg.IsOIDCConfigured() {
			http.Redirect(w, r, "/auth/login", http.StatusFound)
			return
		}
	}

	monitors, err := database.ListPublicMonitors(h.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list monitors")
		return
	}
	open, err := database.ListPublicOpenIncidents(h.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list incidents")
		return
	}
	hasOpenIncident := make(map[string]bool, len(open))
	monByID := make(map[string]*database.Monitor, len(monitors))
	for _, m := range monitors {
		monByID[m.ID] = m
	}
	for _, inc := range open {
		hasOpenIncident[inc.MonitorID] = true
	}

	now := time.Now().Unix()
	pageTitle := html.EscapeString(h.cfg.Title)
	favIcon := "🟢"
	if len(open) > 0 {
		pageTitle = "🔴 Incidencia activa — " + pageTitle
		favIcon = "🔴"
	}
	favIconURL := fmt.Sprintf("data:image/svg+xml;charset=utf-8,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'><text y='.9em' font-size='90'>%s</text></svg>", favIcon)

	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="es"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<meta name="color-scheme" content="light dark">` +
		`<meta name="theme-color" content="#ffffff" media="(prefers-color-scheme: light)">` +
		`<meta name="theme-color" content="#121212" media="(prefers-color-scheme: dark)">` +
		`<meta name="description" content="Estado y disponibilidad de servicios en tiempo real">` +
		`<meta http-equiv="refresh" content="60">` +
		`<title>` + pageTitle + `</title>` +
		`<link rel="icon" href="` + favIconURL + `">` +
		`<style>` +
		`:root{color-scheme:light dark}` +
		`body{font-family:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;max-width:860px;margin:2rem auto;padding:0 1rem;color:#222;background:#fff;line-height:1.5}` +
		`h1{font-size:1.6rem;margin-bottom:1.5rem}` +
		`table{width:100%;border-collapse:collapse;margin-top:1rem;font-variant-numeric:tabular-nums}` +
		`.table-wrap{overflow-x:auto;-webkit-overflow-scrolling:touch}` +
		`.table-wrap:focus-visible{outline:2px solid #2563eb;outline-offset:2px;border-radius:4px}` +
		`th,td{text-align:left;padding:0.6rem 0.75rem;border-bottom:1px solid #eee}` +
		`thead th{font-size:0.85rem;text-transform:uppercase;letter-spacing:0.05em;color:#666}` +
		`tbody th{font-weight:600;color:inherit;text-align:left}` +
		`.incidents{background:#fff5f5;border:1px solid #fed7d7;border-radius:6px;padding:1rem 1.25rem;margin-bottom:1.5rem}` +
		`.incidents h2{font-size:1.1rem;color:#c53030;margin:0 0 0.5rem 0}` +
		`.incidents ul{margin:0;padding-left:1.25rem}` +
		`footer{margin-top:2.5rem;padding-top:1rem;border-top:1px solid #eee;font-size:0.85rem;color:#666;display:flex;justify-content:space-between}` +
		`footer a{color:#555;text-decoration:none}` +
		`footer a:hover{text-decoration:underline}` +
		`footer a:focus-visible{outline:2px solid #2563eb;outline-offset:2px;border-radius:2px}` +
		`@media(prefers-color-scheme:dark){` +
		`body{background:#121212;color:#e0e0e0}` +
		`th,td{border-bottom:1px solid #333}` +
		`thead th{color:#aaa}` +
		`tbody th{color:#e0e0e0}` +
		`.incidents{background:#2d1515;border-color:#6b2121}` +
		`.incidents h2{color:#f87171}` +
		`footer{border-top:1px solid #333;color:#999}` +
		`footer a{color:#aaa}` +
		`}` +
		`</style></head><body><h1>` + html.EscapeString(h.cfg.Title) + `</h1>`)
	if len(open) > 0 {
		b.WriteString(`<div class="incidents" role="region" aria-label="Incidencias activas"><h2>Incidencias activas</h2><ul>`)
		for _, inc := range open {
			srvName := inc.MonitorID
			if m := monByID[inc.MonitorID]; m != nil {
				srvName = m.Name
			}
			sinceTime := time.Unix(inc.OpenedAt, 0).UTC()
			sinceStr := sinceTime.Format("2006-01-02 15:04 UTC")
			sinceISO := sinceTime.Format(time.RFC3339)
			var latestNote string
			var updates []database.IncidentUpdate
			if err := json.Unmarshal([]byte(inc.Updates), &updates); err == nil && len(updates) > 0 {
				latest := updates[len(updates)-1]
				noteTime := time.Unix(latest.TS, 0).UTC().Format("15:04 UTC")
				noteISO := time.Unix(latest.TS, 0).UTC().Format(time.RFC3339)
				latestNote = fmt.Sprintf(` — [<time datetime="%s">%s</time>] %s`, noteISO, noteTime, html.EscapeString(latest.Message))
			}
			fmt.Fprintf(&b, `<li><strong>%s:</strong> %s (abierta: <time datetime="%s">%s</time>)%s</li>`,
				html.EscapeString(srvName), html.EscapeString(inc.Title), sinceISO, sinceStr, latestNote)
		}
		b.WriteString(`</ul></div>`)
	}
	if len(monitors) == 0 {
		b.WriteString(`<p>Sin monitores todavía.</p>`)
	} else {
		uptimeByMon, err := h.cachedUptime24h(now)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "could not read checks")
			return
		}
		b.WriteString(`<div class="table-wrap" role="region" aria-label="Servicios monitoreados" tabindex="0"><table><thead><tr><th scope="col">Servicio</th><th scope="col">Estado</th><th scope="col">Uptime 24h</th><th scope="col">p95</th></tr></thead><tbody>`)
		for _, m := range monitors {
			stats, ok := uptimeByMon[m.ID]
			up, down, p95 := 0, 0, -1
			if ok {
				up, down, p95 = stats.Up, stats.Down, stats.P95
			}
			pct := database.Pct(up, down)
			state, dot := "sin datos", "⚪"
			if hasOpenIncident[m.ID] {
				state, dot = "incidencia", "🔴"
			} else if pct != nil {
				state, dot = "operativo", "🟢"
			}
			if m.Active != 1 {
				state, dot = "pausado", "⏸️"
			}
			pctStr := "—"
			if pct != nil {
				pctStr = fmt.Sprintf("%.2f%%", *pct)
			}
			p95Str := "—"
			if p95 >= 0 {
				p95Str = fmt.Sprintf("%d ms", p95)
			}
			fmt.Fprintf(&b, `<tr><th scope="row">%s</th><td><span aria-hidden="true">%s</span> %s</td><td>%s</td><td>%s</td></tr>`,
				html.EscapeString(m.Name), dot, html.EscapeString(state), pctStr, p95Str)
		}
		b.WriteString(`</tbody></table></div>`)
	}
	b.WriteString(`<footer><span>` + html.EscapeString(h.cfg.Title) + ` &bull; <a href="/api/status.json">API</a>`)
	if isAllowedURL(h.cfg.AccountURL) {
		fmt.Fprintf(&b, ` &bull; <a href="%s" rel="noopener noreferrer">Cuenta</a>`, html.EscapeString(h.cfg.AccountURL))
	}
	if isAllowedURL(h.cfg.EnrollURL) {
		fmt.Fprintf(&b, ` &bull; <a href="%s" rel="noopener noreferrer">Registro</a>`, html.EscapeString(h.cfg.EnrollURL))
	}
	b.WriteString(`</span><span><a href="/admin">Admin</a></span></footer>`)
	b.WriteString(`</body></html>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(b.String()))
	}
}

func (h *Handler) statusJSON(w http.ResponseWriter, r *http.Request) {
	monitors, err := database.ListPublicMonitors(h.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list monitors")
		return
	}
	open, err := database.ListPublicOpenIncidents(h.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list incidents")
		return
	}
	byMonitor := map[string]*database.Incident{}
	for _, inc := range open {
		byMonitor[inc.MonitorID] = inc
	}
	now := time.Now().Unix()
	uptimeByMon, err := h.cachedUptime24h(now)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read checks")
		return
	}
	out := make([]monitorStatus, 0, len(monitors))
	for _, m := range monitors {
		stats, ok := uptimeByMon[m.ID]
		up, down, p95 := 0, 0, -1
		if ok {
			up, down, p95 = stats.Up, stats.Down, stats.P95
		}
		inc := byMonitor[m.ID]
		status := "no_data"
		if m.Active != 1 {
			status = "paused"
		} else if inc != nil {
			status = "incident"
		} else if up+down > 0 {
			status = "operational"
		}
		out = append(out, monitorStatus{
			ID: m.ID, Name: m.Name, Kind: m.Kind,
			Active:        m.Active == 1,
			Up:            m.Active == 1 && (up+down) > 0 && inc == nil,
			Status:        status,
			Up24h:         up,
			Down24h:       down,
			UptimePct:     database.Pct(up, down),
			LatencyP9524h: p95,
			Incident:      inc,
		})
	}
	if out == nil {
		out = []monitorStatus{}
	}
	if open == nil {
		open = []*database.Incident{}
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Cache-Control", "public, max-age=15")
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"monitors": out, "incidents": open})
}

func parseDaysQuery(r *http.Request) int {
	days := 30
	if q := r.URL.Query().Get("days"); q != "" {
		if d, err := strconv.Atoi(q); err == nil {
			days = d
		}
	}
	if days < 1 {
		days = 1
	}
	if days > 90 {
		days = 90
	}
	return days
}

func (h *Handler) uptime(w http.ResponseWriter, r *http.Request) {
	m, err := database.GetMonitor(h.db, chi.URLParam(r, "id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read monitor")
		return
	}
	if m.Public != 1 {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	}
	days := parseDaysQuery(r)
	series, err := database.DaySeries(h.db, m.ID, days, time.Now().Unix())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read history")
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Cache-Control", "public, max-age=60")
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"monitor_id": m.ID, "days": series})
}

func (h *Handler) badge(w http.ResponseWriter, r *http.Request) {
	m, err := database.GetMonitor(h.db, chi.URLParam(r, "id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read monitor")
		return
	}
	if m.Public != 1 {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	}
	days := parseDaysQuery(r)
	series, err := database.DaySeries(h.db, m.ID, days, time.Now().Unix())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read history")
		return
	}
	up, down := 0, 0
	for _, d := range series {
		up += d.Up
		down += d.Down
	}
	label, color := badgeFor(up, down)
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="118" height="20" role="img" aria-label="uptime %s">`+
		`<title>uptime: %s</title>`+
		`<rect width="118" height="20" rx="3" fill="#555"/>`+
		`<rect x="58" width="60" height="20" rx="3" fill="%s"/>`+
		`<rect x="58" width="4" height="20" fill="%s"/>`+
		`<text x="29" y="14" fill="#fff" font-family="Verdana,sans-serif" font-size="11" text-anchor="middle">uptime</text>`+
		`<text x="88" y="14" fill="#fff" font-family="Verdana,sans-serif" font-size="11" text-anchor="middle">%s</text></svg>`,
		html.EscapeString(label), html.EscapeString(label), color, color, html.EscapeString(label))
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(svg))
	}
}

func badgeFor(up, down int) (string, string) {
	total := up + down
	if total == 0 {
		return "unknown", "#9f9f9f"
	}
	pct := float64(up) * 100.0 / float64(total)
	label := fmt.Sprintf("%.1f%%", pct)
	switch {
	case pct >= 99.9:
		return label, "#4c1"
	case pct >= 99:
		return label, "#97ca00"
	case pct >= 95:
		return label, "#dfb317"
	default:
		return label, "#e05d44"
	}
}

func isAllowedURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return (scheme == "http" || scheme == "https") && u.Host != ""
}
