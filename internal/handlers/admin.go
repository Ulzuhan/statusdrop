package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/services"
)

type sessionKey struct{}

// requireAdmin enforces a live OIDC session plus administration rights.
// Unauthenticated browsers go to /auth/login; API callers get 401 JSON.
// Administration means the provider's admin group, or the admin users when
// there is no group. A deployment with OIDC and neither does not start
// (config.Load), so a signed-in stranger is never an administrator.
func (h *Handler) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := h.auth.GetSession(r)
		if err != nil || session == nil {
			if strings.Contains(r.Header.Get("Accept"), "text/html") {
				login := "/auth/login"
				if h.spaces != nil {
					login += "?next=/admin"
				}
				http.Redirect(w, r, login, http.StatusSeeOther)
				return
			}
			writeError(w, http.StatusUnauthorized, "unauthorized", "sign in at /auth/login")
			return
		}
		if !h.cfg.IsAdmin(session.Username, session.Groups) {
			writeError(w, http.StatusForbidden, "forbidden", "administration requires the admin group")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, session)))
	})
}

type monitorInput struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Target    string `json:"target"`
	IntervalS int    `json:"interval_s"`
	Active    *int   `json:"active"`
	Public    *int   `json:"public"`
}

func (h *Handler) adminListMonitors(w http.ResponseWriter, _ *http.Request) {
	monitors, err := database.ListMonitors(h.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list monitors")
		return
	}
	if monitors == nil {
		monitors = []*database.Monitor{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"monitors": monitors})
}

func (h *Handler) adminGetMonitor(w http.ResponseWriter, r *http.Request) {
	m, err := database.GetMonitor(h.db, chi.URLParam(r, "id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read monitor")
		return
	}
	writeJSON(w, http.StatusOK, m)
}

var ErrUnsupportedMediaType = errors.New("Content-Type must be application/json")

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if !strings.HasPrefix(ct, "application/json") {
		return ErrUnsupportedMediaType
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("unexpected trailing data after JSON body")
	}
	return nil
}

func (h *Handler) adminCreateMonitor(w http.ResponseWriter, r *http.Request) {
	var in monitorInput
	if err := decodeJSON(w, r, &in); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
			return
		}
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if in.IntervalS == 0 {
		in.IntervalS = h.cfg.CheckIntervalS
	}
	// Private unless the caller says public: a monitor shows up on the
	// public page only by an explicit choice.
	pubVal := 0
	if in.Public != nil {
		pubVal = *in.Public
	}
	m, err := database.CreateMonitorWithVisibility(h.db, in.Name, in.Kind, in.Target, in.IntervalS, pubVal)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (h *Handler) adminUpdateMonitor(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var in monitorInput
	if err := decodeJSON(w, r, &in); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
			return
		}
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	activeVal := -1
	if in.Active != nil {
		activeVal = *in.Active
	}
	pubVal := -1
	if in.Public != nil {
		pubVal = *in.Public
	}
	m, err := database.UpdateMonitorFull(h.db, id, in.Name, in.Kind, in.Target, in.IntervalS, activeVal, pubVal)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (h *Handler) adminListMonitorChecks(w http.ResponseWriter, r *http.Request) {
	m, err := database.GetMonitor(h.db, chi.URLParam(r, "id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read monitor")
		return
	}
	limit := 50
	if q := r.URL.Query().Get("limit"); q != "" {
		if l, err := strconv.Atoi(q); err == nil && l > 0 {
			limit = l
		}
	}
	checks, err := database.ListChecksForMonitor(h.db, m.ID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list checks")
		return
	}
	if checks == nil {
		checks = []*database.Check{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"monitor_id": m.ID, "checks": checks})
}

func (h *Handler) adminDeleteMonitor(w http.ResponseWriter, r *http.Request) {
	if err := database.DeleteMonitor(h.db, chi.URLParam(r, "id")); err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not delete monitor")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type incidentInput struct {
	MonitorID string `json:"monitor_id"`
	Title     string `json:"title"`
}

func (h *Handler) notifyIncident(event string, inc *database.Incident, message string) {
	if h.notifier == nil || inc == nil {
		return
	}
	monName := inc.MonitorID
	isPublic := true
	if m, err := database.GetMonitor(h.db, inc.MonitorID); err == nil && m != nil {
		monName = m.Name
		isPublic = m.Public == 1
	}
	h.notifier.Notify(services.WebhookEvent{
		Event:       event,
		Timestamp:   time.Now().Unix(),
		MonitorID:   inc.MonitorID,
		MonitorName: monName,
		Public:      isPublic,
		IncidentID:  inc.ID,
		Title:       inc.Title,
		Message:     message,
	})
}

func (h *Handler) adminOpenIncident(w http.ResponseWriter, r *http.Request) {
	var in incidentInput
	if err := decodeJSON(w, r, &in); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
			return
		}
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if strings.TrimSpace(in.Title) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "title is required")
		return
	}
	if _, err := database.GetMonitor(h.db, in.MonitorID); err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such monitor")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read monitor")
		return
	}
	if open, err := database.OpenIncidentForMonitor(h.db, in.MonitorID); err == nil && open != nil {
		writeError(w, http.StatusConflict, "incident_open", "an incident is already open for this monitor")
		return
	}
	inc, err := database.CreateIncidentStrict(h.db, in.MonitorID, in.Title, time.Now().Unix())
	if errors.Is(err, database.ErrIncidentAlreadyOpen) {
		writeError(w, http.StatusConflict, "incident_open", "an incident is already open for this monitor")
		return
	}
	if err != nil {
		if strings.Contains(err.Error(), "invalid control characters") {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "could not open incident")
		return
	}
	h.notifyIncident("incident.opened", inc, "")
	writeJSON(w, http.StatusCreated, inc)
}

func (h *Handler) adminCloseIncident(w http.ResponseWriter, r *http.Request) {
	inc, err := database.CloseIncident(h.db, chi.URLParam(r, "id"), time.Now().Unix())
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such open incident")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not close incident")
		return
	}
	h.notifyIncident("incident.closed", inc, "")
	writeJSON(w, http.StatusOK, inc)
}

func (h *Handler) adminListIncidents(w http.ResponseWriter, r *http.Request) {
	var incidents []*database.Incident
	var err error
	if r.URL.Query().Get("open") == "true" {
		if monID := r.URL.Query().Get("monitor_id"); monID != "" {
			var inc *database.Incident
			inc, err = database.OpenIncidentForMonitor(h.db, monID)
			if err == sql.ErrNoRows {
				err = nil
				incidents = []*database.Incident{}
			} else if err == nil && inc != nil {
				incidents = []*database.Incident{inc}
			} else {
				incidents = []*database.Incident{}
			}
		} else {
			incidents, err = database.ListOpenIncidents(h.db)
		}
	} else {
		limit := 100
		if q := r.URL.Query().Get("limit"); q != "" {
			if l, err := strconv.Atoi(q); err == nil && l > 0 {
				limit = l
				if limit > 500 {
					limit = 500
				}
			}
		}
		if monID := r.URL.Query().Get("monitor_id"); monID != "" {
			incidents, err = database.ListIncidentsForMonitor(h.db, monID, limit)
		} else {
			incidents, err = database.ListAllIncidents(h.db, limit)
		}
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list incidents")
		return
	}
	if incidents == nil {
		incidents = []*database.Incident{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"incidents": incidents})
}

func (h *Handler) adminGetIncident(w http.ResponseWriter, r *http.Request) {
	inc, err := database.GetIncident(h.db, chi.URLParam(r, "id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such incident")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read incident")
		return
	}
	writeJSON(w, http.StatusOK, inc)
}

type incidentUpdateInput struct {
	Message string `json:"message"`
}

func (h *Handler) adminAddIncidentUpdate(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var in incidentUpdateInput
	if err := decodeJSON(w, r, &in); err != nil {
		if errors.Is(err, ErrUnsupportedMediaType) {
			writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
			return
		}
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if strings.TrimSpace(in.Message) == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "message is required")
		return
	}
	inc, err := database.AddIncidentUpdate(h.db, id, in.Message, time.Now().Unix())
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "not_found", "no such incident")
		return
	}
	if err != nil {
		if strings.Contains(err.Error(), "invalid control characters") {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "could not add incident update")
		return
	}
	h.notifyIncident("incident.updated", inc, in.Message)
	writeJSON(w, http.StatusOK, inc)
}
