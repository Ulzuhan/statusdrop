package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/database"
)

var adminUINotices = map[string]string{
	"monitor_created": "Monitor creado correctamente.",
	"monitor_updated": "Monitor actualizado correctamente.",
	"monitor_deleted": "Monitor eliminado.",
	"incident_opened": "Incidencia abierta.",
	"incident_closed": "Incidencia cerrada.",
	"note_added":      "Nota añadida a la incidencia.",
	"invalid_input":   "Datos inválidos. Revisa los campos del formulario.",
	"incident_exists": "Ya existe una incidencia abierta para ese monitor.",
	"not_found":       "Recurso no encontrado.",
	"internal_error":  "Error interno al procesar la operación.",
}

func redirectAdminUI(w http.ResponseWriter, r *http.Request, queryKey, code string) {
	http.Redirect(w, r, "/admin?"+queryKey+"="+code, http.StatusSeeOther)
}

func formatLatestCheck(c *database.Check) string {
	if c == nil {
		return "sin checks"
	}
	if c.OK {
		if c.Code > 0 {
			return fmt.Sprintf("OK %d · %dms", c.Code, c.LatencyMS)
		}
		return fmt.Sprintf("OK · %dms", c.LatencyMS)
	}
	if c.Code > 0 {
		return fmt.Sprintf("FAIL %d · %s", c.Code, database.TruncateUTF8(c.Err, 60))
	}
	if c.Err != "" {
		return fmt.Sprintf("FAIL · %s", database.TruncateUTF8(c.Err, 60))
	}
	return "FAIL"
}

func (h *Handler) adminDashboard(w http.ResponseWriter, r *http.Request) {
	monitors, err := database.ListMonitors(h.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list monitors")
		return
	}
	open, err := database.ListOpenIncidents(h.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list incidents")
		return
	}
	latestChecks, _ := database.LatestChecksAll(h.db)
	allIncidents, _ := database.ListAllIncidents(h.db, 20)

	monByID := make(map[string]*database.Monitor, len(monitors))
	for _, m := range monitors {
		monByID[m.ID] = m
	}

	visFilter := r.URL.Query().Get("visibility")
	var visibleMonitors []*database.Monitor
	for _, m := range monitors {
		if visFilter == "public" && m.Public != 1 {
			continue
		}
		if visFilter == "internal" && m.Public == 1 {
			continue
		}
		visibleMonitors = append(visibleMonitors, m)
	}

	username := "admin"
	if sess, ok := r.Context().Value(sessionKey{}).(*auth.Session); ok && sess != nil && sess.Username != "" {
		username = sess.Username
	}

	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="es"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1">` +
		`<meta name="color-scheme" content="light dark">` +
		`<title>Admin — ` + html.EscapeString(h.cfg.Title) + `</title>` +
		`<style>` +
		`:root{color-scheme:light dark}` +
		`body{font-family:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;max-width:1040px;margin:2rem auto;padding:0 1rem;color:#222;background:#fff;line-height:1.5}` +
		`header{display:flex;justify-content:space-between;align-items:center;gap:1rem;flex-wrap:wrap;margin-bottom:1.5rem;padding-bottom:1rem;border-bottom:1px solid #eee}` +
		`h1{font-size:1.5rem;margin:0}h2{font-size:1.15rem;margin:2rem 0 0.75rem 0}` +
		`.userbar,.filters{display:flex;align-items:center;gap:0.75rem;font-size:0.9rem;flex-wrap:wrap}` +
		`.notice{padding:0.75rem 1rem;border-radius:6px;margin-bottom:1rem;background:#f0fdf4;border:1px solid #bbf7d0;color:#166534}` +
		`.notice.err{background:#fff5f5;border-color:#fed7d7;color:#c53030}` +
		`.badge{display:inline-block;padding:0.12rem 0.45rem;border-radius:4px;font-size:0.78rem;border:1px solid #d1d5db}` +
		`.badge.pub{background:#ecfdf5;border-color:#a7f3d0;color:#065f46}` +
		`.badge.priv{background:#eff6ff;border-color:#bfdbfe;color:#1e40af}` +
		`table{width:100%;border-collapse:collapse;margin-top:0.5rem}` +
		`.table-wrap{overflow-x:auto}` +
		`th,td{text-align:left;padding:0.55rem 0.65rem;border-bottom:1px solid #eee;vertical-align:middle}` +
		`thead th{font-size:0.8rem;text-transform:uppercase;letter-spacing:0.04em;color:#666}` +
		`form.inline{display:inline}` +
		`form.card{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:0.65rem;padding:1rem;border:1px solid #e5e7eb;border-radius:6px;margin-top:0.75rem;align-items:end}` +
		`label{display:flex;flex-direction:column;font-size:0.82rem;gap:0.25rem}` +
		`input,select,button{font:inherit;padding:0.4rem 0.6rem;border:1px solid #ccc;border-radius:4px;background:inherit;color:inherit}` +
		`button{cursor:pointer;background:#f5f5f5}` +
		`button.danger{color:#b91c1c;border-color:#fca5a5}` +
		`.inc-item{border:1px solid #fed7d7;background:#fff5f5;border-radius:6px;padding:0.85rem 1rem;margin-bottom:0.75rem}` +
		`.inc-closed{border:1px solid #e5e7eb;border-radius:6px;padding:0.65rem 1rem;margin-bottom:0.5rem;font-size:0.9rem}` +
		`.inc-forms{display:flex;gap:0.5rem;flex-wrap:wrap;margin-top:0.6rem}` +
		`details{display:inline-block;margin-left:0.25rem}details summary{cursor:pointer;font-size:0.85rem}` +
		`@media(prefers-color-scheme:dark){` +
		`body{background:#121212;color:#e0e0e0}` +
		`header,th,td,.inc-closed{border-color:#333}thead th{color:#aaa}` +
		`form.card{border-color:#333}input,select,button{border-color:#444;background:#1e1e1e}` +
		`button{background:#252525}.notice{background:#132a1c;border-color:#235334;color:#86efac}` +
		`.badge.pub{background:#132a1c;border-color:#235334;color:#86efac}` +
		`.badge.priv{background:#172554;border-color:#1d4ed8;color:#93c5fd}` +
		`.notice.err,.inc-item{background:#2d1515;border-color:#6b2121;color:#fca5a5}` +
		`}` +
		`</style></head><body>` +
		`<header><div><h1>Panel de administración</h1><small><a href="/">Volver a la página pública</a></small></div>` +
		`<div class="userbar"><span>Sesión: <strong>` + html.EscapeString(username) + `</strong></span>` +
		`<form class="inline" method="POST" action="/auth/logout"><button type="submit">Cerrar sesión</button></form></div></header>`)

	if msgCode := r.URL.Query().Get("msg"); msgCode != "" {
		if text, ok := adminUINotices[msgCode]; ok {
			fmt.Fprintf(&b, `<div class="notice" role="status">%s</div>`, html.EscapeString(text))
		}
	}
	if errCode := r.URL.Query().Get("err"); errCode != "" {
		if text, ok := adminUINotices[errCode]; ok {
			fmt.Fprintf(&b, `<div class="notice err" role="alert">%s</div>`, html.EscapeString(text))
		}
	}

	b.WriteString(`<section><h2>Monitores</h2>` +
		`<div class="filters"><span>Vista:</span>` +
		`<a href="/admin">Todos</a> · ` +
		`<a href="/admin?visibility=public">Públicos</a> · ` +
		`<a href="/admin?visibility=internal">Internos</a></div>`)

	if len(visibleMonitors) == 0 {
		b.WriteString(`<p>No hay monitores para esta vista.</p>`)
	} else {
		b.WriteString(`<div class="table-wrap"><table><thead><tr><th scope="col">Nombre</th><th scope="col">Visibilidad</th><th scope="col">Tipo</th><th scope="col">Objetivo</th><th scope="col">Último check</th><th scope="col">Estado</th><th scope="col">Acciones</th></tr></thead><tbody>`)
		for _, m := range visibleMonitors {
			stateLabel := "Activo"
			toggleLabel := "Pausar"
			if m.Active != 1 {
				stateLabel = "Pausado"
				toggleLabel = "Reanudar"
			}
			visBadge := `<span class="badge pub">Público</span>`
			visAction := "Hacer interno"
			if m.Public != 1 {
				visBadge = `<span class="badge priv">Interno</span>`
				visAction = "Hacer público"
			}
			lastCheckStr := formatLatestCheck(latestChecks[m.ID])
			pubSelected, privSelected := "", ""
			if m.Public == 1 {
				pubSelected = " selected"
			} else {
				privSelected = " selected"
			}
			httpSelected, tcpSelected := "", ""
			if m.Kind == "tcp" {
				tcpSelected = " selected"
			} else {
				httpSelected = " selected"
			}
			fmt.Fprintf(&b, `<tr><th scope="row">%s</th><td>%s</td><td>%s</td><td><code>%s</code></td><td>%s (<a href="/admin/monitors/%s/checks">historial</a>)</td><td>%s</td><td>`+
				`<form class="inline" method="POST" action="/admin/ui/monitors/%s/toggle"><button type="submit">%s</button></form> `+
				`<form class="inline" method="POST" action="/admin/ui/monitors/%s/visibility"><button type="submit">%s</button></form> `+
				`<form class="inline" method="POST" action="/admin/ui/monitors/%s/delete"><button class="danger" type="submit">Eliminar</button></form>`+
				`<details><summary>Editar</summary><form class="card" method="POST" action="/admin/ui/monitors/%s/edit">`+
				`<label>Nombre<input name="name" required maxlength="120" value="%s"></label>`+
				`<label>Tipo<select name="kind"><option value="http"%s>http</option><option value="tcp"%s>tcp</option></select></label>`+
				`<label>Objetivo<input name="target" required maxlength="2048" value="%s"></label>`+
				`<label>Intervalo (s)<input name="interval_s" type="number" min="10" max="3600" value="%d"></label>`+
				`<label>Visibilidad<select name="public"><option value="1"%s>Público</option><option value="0"%s>Interno</option></select></label>`+
				`<button type="submit">Guardar</button></form></details>`+
				`</td></tr>`,
				html.EscapeString(m.Name), visBadge, html.EscapeString(m.Kind), html.EscapeString(m.Target),
				html.EscapeString(lastCheckStr), html.EscapeString(m.ID), stateLabel,
				html.EscapeString(m.ID), toggleLabel,
				html.EscapeString(m.ID), visAction,
				html.EscapeString(m.ID),
				html.EscapeString(m.ID), html.EscapeString(m.Name), httpSelected, tcpSelected,
				html.EscapeString(m.Target), m.IntervalS, pubSelected, privSelected)
		}
		b.WriteString(`</tbody></table></div>`)
	}

	fmt.Fprintf(&b, `<form class="card" method="POST" action="/admin/ui/monitors">`+
		`<label>Nombre<input name="name" required maxlength="120" placeholder="API principal"></label>`+
		`<label>Tipo<select name="kind"><option value="http">http</option><option value="tcp">tcp</option></select></label>`+
		`<label>Objetivo<input name="target" required maxlength="2048" placeholder="https://example.com"></label>`+
		`<label>Intervalo (s)<input name="interval_s" type="number" min="10" max="3600" value="%d"></label>`+
		`<label>Visibilidad<select name="public"><option value="0" selected>Interno</option><option value="1">Público</option></select></label>`+
		`<button type="submit">Crear monitor</button></form></section>`, h.cfg.CheckIntervalS)

	b.WriteString(`<section><h2>Incidencias activas</h2>`)
	if len(open) == 0 {
		b.WriteString(`<p>Sin incidencias abiertas.</p>`)
	} else {
		for _, inc := range open {
			srvName := inc.MonitorID
			visTag := ""
			if m := monByID[inc.MonitorID]; m != nil {
				srvName = m.Name
				if m.Public == 1 {
					visTag = ` <span class="badge pub">Público</span>`
				} else {
					visTag = ` <span class="badge priv">Interno</span>`
				}
			}
			var updates []database.IncidentUpdate
			_ = json.Unmarshal([]byte(inc.Updates), &updates)
			var notesHTML strings.Builder
			if len(updates) > 0 {
				notesHTML.WriteString(`<ul>`)
				for _, u := range updates {
					ts := time.Unix(u.TS, 0).UTC().Format("2006-01-02 15:04 UTC")
					fmt.Fprintf(&notesHTML, `<li>[%s] %s</li>`, ts, html.EscapeString(u.Message))
				}
				notesHTML.WriteString(`</ul>`)
			}
			fmt.Fprintf(&b, `<div class="inc-item"><strong>%s:</strong> %s%s%s`+
				`<div class="inc-forms">`+
				`<form class="inline" method="POST" action="/admin/ui/incidents/%s/updates"><input name="message" required maxlength="500" placeholder="Nota de progreso"> <button type="submit">Añadir nota</button></form>`+
				`<form class="inline" method="POST" action="/admin/ui/incidents/%s/close"><button type="submit">Cerrar incidencia</button></form>`+
				`</div></div>`,
				html.EscapeString(srvName), html.EscapeString(inc.Title), visTag, notesHTML.String(),
				html.EscapeString(inc.ID), html.EscapeString(inc.ID))
		}
	}

	if len(monitors) > 0 {
		b.WriteString(`<form class="card" method="POST" action="/admin/ui/incidents"><label>Monitor<select name="monitor_id">`)
		for _, m := range monitors {
			fmt.Fprintf(&b, `<option value="%s">%s</option>`, html.EscapeString(m.ID), html.EscapeString(m.Name))
		}
		b.WriteString(`</select></label><label>Título<input name="title" required maxlength="200" placeholder="Degradación detectada"></label><button type="submit">Abrir incidencia</button></form>`)
	}
	b.WriteString(`</section>`)

	var closed []*database.Incident
	for _, inc := range allIncidents {
		if inc.ClosedAt != nil {
			closed = append(closed, inc)
			if len(closed) >= 10 {
				break
			}
		}
	}
	if len(closed) > 0 {
		b.WriteString(`<section><h2>Incidencias recientes cerradas</h2>`)
		for _, inc := range closed {
			srvName := inc.MonitorID
			if m := monByID[inc.MonitorID]; m != nil {
				srvName = m.Name
			}
			openedStr := time.Unix(inc.OpenedAt, 0).UTC().Format("2006-01-02 15:04 UTC")
			closedStr := time.Unix(*inc.ClosedAt, 0).UTC().Format("2006-01-02 15:04 UTC")
			fmt.Fprintf(&b, `<div class="inc-closed"><strong>%s:</strong> %s <small>(%s → %s)</small></div>`,
				html.EscapeString(srvName), html.EscapeString(inc.Title), openedStr, closedStr)
		}
		b.WriteString(`</section>`)
	}

	b.WriteString(`</body></html>`)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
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
