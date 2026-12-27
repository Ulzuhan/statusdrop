package handlers

import (
	"database/sql"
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

// publicSnapshot is shared by the initial document and the public polling API.
func (h *Handler) publicSnapshot(now int64) ([]monitorStatus, []*database.Incident, error) {
	monitors, err := database.ListPublicMonitors(h.db)
	if err != nil {
		return nil, nil, fmt.Errorf("could not list monitors")
	}
	open, err := database.ListPublicOpenIncidents(h.db)
	if err != nil {
		return nil, nil, fmt.Errorf("could not list incidents")
	}
	byMonitor := map[string]*database.Incident{}
	for _, inc := range open {
		byMonitor[inc.MonitorID] = inc
	}
	uptimeByMon, err := h.cachedUptime24h(now)
	if err != nil {
		return nil, nil, fmt.Errorf("could not read checks")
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
		} else if up+down > 0 && !database.CheckStale(now, stats.Last, m.IntervalS) {
			status = "operational"
		}
		out = append(out, monitorStatus{
			ID: m.ID, Name: m.Name, Kind: m.Kind,
			Active:        m.Active == 1,
			Up:            status == "operational",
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
	return out, open, nil
}
func (h *Handler) statusJSON(w http.ResponseWriter, r *http.Request) {
	out, open, err := h.publicSnapshot(time.Now().Unix())
	if err != nil {
		writeError(w, 500, "internal", err.Error())
		return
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
	series, err := database.DaySeriesContext(r.Context(), h.db, m.ID, days, time.Now().Unix())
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
	series, err := database.DaySeriesContext(r.Context(), h.db, m.ID, days, time.Now().Unix())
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
