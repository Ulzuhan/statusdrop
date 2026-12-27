package handlers

import (
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

// The messages and CSS are always present. A Go-only build serves the
// complete HTML fallback even when the optional React bundle is absent.
//
//go:embed assets/ui assets/messages.json
var interfaceFiles embed.FS

var messages = func() map[string]map[string]string {
	raw, err := interfaceFiles.ReadFile("assets/messages.json")
	if err != nil {
		panic(err)
	}
	var all map[string]map[string]string
	if err = json.Unmarshal(raw, &all); err != nil {
		panic(err)
	}
	return all
}()

func uiFiles() http.Handler {
	root, err := fs.Sub(interfaceFiles, "assets/ui")
	if err != nil {
		panic(err)
	}
	return http.StripPrefix("/static/ui/", http.FileServer(http.FS(root)))
}

func (p preferences) path(path string) string {
	if !p.explicit && p.language == "en" && p.mode == "system" {
		return path
	}
	q := url.Values{"lang": {p.language}, "kc_theme": {p.mode}}
	return path + "?" + html.EscapeString(q.Encode())
}

// A display snapshot is scoped to this response. Public pages only receive
// monitorStatus values, never database.Monitor (which includes the target).
func (h *Handler) startPage(b *strings.Builder, p preferences, title, icon, actions string, signed, admin bool, snapshot any) {
	t := messages[p.language]
	fmt.Fprintf(b, `<!doctype html><html lang="%s" data-theme="%s"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light dark"><meta name="theme-color" content="#ffffff" media="(prefers-color-scheme: light)"><meta name="theme-color" content="#121212" media="(prefers-color-scheme: dark)"><meta name="description" content="%s"><title>%s</title>`, p.language, p.mode, html.EscapeString(t["description"]), html.EscapeString(title))
	if !admin {
		if _, err := fs.Stat(interfaceFiles, "assets/ui/app.js"); err == nil {
			b.WriteString(`<noscript><meta http-equiv="refresh" content="60"></noscript>`)
		} else {
			b.WriteString(`<meta http-equiv="refresh" content="60">`)
		}
	} else {
		b.WriteString(`<meta name="robots" content="noindex,nofollow">`)
	}
	fmt.Fprintf(b, `<link rel="icon" href="data:image/svg+xml;charset=utf-8,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'><text y='.9em' font-size='90'>%s</text></svg>">`, icon)
	b.WriteString(`<link rel="stylesheet" href="/static/kc/nav.css"><style>` + p.themeCSS(chromeCSS) + `body{font-family:system-ui,sans-serif}tbody th{font-weight:600}table{width:100%;font-variant-numeric:tabular-nums}.table-wrap:focus-visible{outline:2px solid var(--accent);outline-offset:2px;border-radius:4px}</style><link rel="stylesheet" href="/static/ui/site.css">`)
	if _, err := fs.Stat(interfaceFiles, "assets/ui/app.js"); err == nil {
		b.WriteString(`<script type="module" src="/static/ui/app.js"></script>`)
	}
	b.WriteString(`</head><body>`)
	h.writeHeader(b, p, signed, actions)
	raw, err := json.Marshal(snapshot)
	if err != nil {
		panic(err)
	}
	fmt.Fprintf(b, `<main class="sd" id="app" data-snapshot="%s"><div class="basic">`, html.EscapeString(string(raw)))
}

func (h *Handler) finishPage(w http.ResponseWriter, r *http.Request, b *strings.Builder, p preferences, admin bool) {
	t := messages[p.language]
	b.WriteString(`</div></main><nav class="page-links" aria-label="StatusDrop">`)
	if admin {
		b.WriteString(`<a class="basic-only" href="` + p.path("/") + `">` + t["publicPage"] + `</a>`)
	}
	b.WriteString(`<a href="/api/status.json"><span aria-hidden="true">{ }</span> ` + t["api"] + `</a>`)
	if !admin {
		if isAllowedURL(h.cfg.AccountURL) {
			fmt.Fprintf(b, `<a href="%s" rel="noopener noreferrer">%s</a>`, html.EscapeString(h.cfg.AccountURL), t["accountLink"])
		}
		if isAllowedURL(h.cfg.EnrollURL) {
			fmt.Fprintf(b, `<a href="%s" rel="noopener noreferrer">%s</a>`, html.EscapeString(h.cfg.EnrollURL), t["signUp"])
		}
	}
	b.WriteString(`</nav>`)
	h.writeFooter(b, p)
	b.WriteString(`</body></html>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(b.String()))
	}
}

func stamp(ts int64, layout string) string {
	d := time.Unix(ts, 0).UTC()
	return fmt.Sprintf(`<time datetime="%s">%s</time>`, d.Format(time.RFC3339), d.Format(layout))
}

func (m monitorStatus) missingRecentChecks() bool {
	return m.Status == "no_data" && m.Up24h+m.Down24h > 0
}

func summary(ms []monitorStatus, open int) (string, string) {
	if open > 1 {
		return "titleIssues", "🔴"
	}
	if open > 0 {
		return "titleIssue", "🔴"
	}
	if len(ms) == 0 {
		return "titleEmpty", "⚪"
	}
	count, paused := 0, 0
	missingRecent := false
	for _, m := range ms {
		if m.missingRecentChecks() {
			missingRecent = true
		}
		if m.Status == "operational" {
			count++
		}
		if !m.Active {
			paused++
		}
	}
	if paused == len(ms) {
		return "titlePaused", "⚪"
	}
	if count == 0 && missingRecent {
		return "noRecent", "⚪"
	}
	if count == 0 {
		return "titleNone", "⚪"
	}
	if count < len(ms) {
		return "titlePartial", "⚪"
	}
	return "titleGood", "🟢"
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	p := navigationPreferences(r)
	if r.URL.Query().Get("sso") == "1" {
		path := "/admin"
		if h.spaces != nil {
			path = "/app"
		}
		http.Redirect(w, r, html.UnescapeString(p.path(path)), http.StatusFound)
		return
	}
	now := time.Now().Unix()
	monitors, open, err := h.publicSnapshot(now)
	if err != nil {
		writeError(w, 500, "internal", err.Error())
		return
	}
	t := messages[p.language]
	heading, icon := summary(monitors, len(open))
	title := h.cfg.Title
	if len(open) > 0 {
		title = "🔴 " + t["titleIssue"] + " — " + title
	}
	var b strings.Builder
	actions := `<a class="admin" href="` + p.path("/admin") + `" aria-label="` + p.text["admin"] + `"><svg aria-hidden="true" class="kn-icon"><use href="/static/kc/icons-v1.svg#user"></use></svg><span>` + p.text["admin"] + `</span></a>`
	if h.spaces != nil {
		label := map[string]string{"es": "Mi panel", "fr": "Mon tableau", "de": "Mein Dashboard", "en": "My dashboard"}[p.language]
		actions = strings.ReplaceAll(strings.ReplaceAll(actions, "/admin", "/app"), p.text["admin"], label)
	}
	h.startPage(&b, p, title, icon, actions, hasSessionCookie(r), false, map[string]any{"monitors": monitors, "incidents": open, "time": now, "title": h.cfg.Title})
	fmt.Fprintf(&b, `<h1 class="brand">%s</h1><p class="summary">%s</p>`, html.EscapeString(h.cfg.Title), t[heading])
	if len(open) > 0 {
		names := map[string]string{}
		for _, m := range monitors {
			names[m.ID] = m.Name
		}
		fmt.Fprintf(&b, `<div class="incidents" role="region" aria-label="%s"><h2>%s</h2><ul>`, t["activeIssues"], t["activeIssues"])
		for _, inc := range open {
			fmt.Fprintf(&b, `<li><strong>%s:</strong> %s (%s %s)`, html.EscapeString(names[inc.MonitorID]), html.EscapeString(inc.Title), t["opened"], stamp(inc.OpenedAt, "2006-01-02 15:04 UTC"))
			var updates []database.IncidentUpdate
			if json.Unmarshal([]byte(inc.Updates), &updates) == nil && len(updates) > 0 {
				u := updates[len(updates)-1]
				fmt.Fprintf(&b, ` — [%s] %s`, stamp(u.TS, "15:04 UTC"), html.EscapeString(u.Message))
			}
			b.WriteString("</li>")
		}
		b.WriteString("</ul></div>")
	}
	if len(monitors) == 0 {
		fmt.Fprintf(&b, "<p>%s</p>", t["empty"])
	} else {
		fmt.Fprintf(&b, `<div class="table-wrap" role="region" aria-label="%s" tabindex="0"><table><thead><tr><th scope="col">%s</th><th scope="col">%s</th><th scope="col">%s</th><th scope="col">p95</th></tr></thead><tbody>`, t["monitored"], t["service"], t["state"], t["uptimeDay"])
		for _, m := range monitors {
			dot := map[string]string{"incident": "🔴", "paused": "⏸️", "no_data": "⚪", "operational": "🟢"}[m.Status]
			label := t[m.Status]
			if m.missingRecentChecks() {
				label = t["noRecent"]
			}
			if p.language == "en" {
				label = strings.ToLower(label)
			}
			pct, latency := "—", "—"
			if m.UptimePct != nil {
				pct = fmt.Sprintf("%.2f%%", *m.UptimePct)
				if p.language != "en" {
					pct = strings.Replace(pct, ".", ",", 1)
				}
			}
			if m.LatencyP9524h >= 0 {
				latency = fmt.Sprintf("%d ms", m.LatencyP9524h)
			}
			fmt.Fprintf(&b, `<tr><th scope="row">%s</th><td><span aria-hidden="true">%s</span> %s</td><td>%s</td><td>%s</td></tr>`, html.EscapeString(m.Name), dot, label, pct, latency)
		}
		b.WriteString("</tbody></table></div>")
	}
	h.finishPage(w, r, &b, p, false)
}
