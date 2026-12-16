package spaces

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/google/uuid"
)

func incident(tx *sql.Tx, action string, c Change, now int64) error {
	if action != "resolve" && !valid(c.Name, 200) {
		return ErrInput
	}
	if action == "incident" {
		issueID := uuid.NewString()
		result, err := tx.Exec("INSERT OR IGNORE INTO incident(id,monitor_id,opened_at,title) VALUES(?,?,?,?)", issueID, c.ID, now, c.Name)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return ErrConflict
		}
		_, err = tx.Exec("INSERT INTO manual_issue(incident_id) VALUES(?)", issueID)
		return err
	}
	var id, raw string
	if err := tx.QueryRow("SELECT id,updates FROM incident WHERE monitor_id=? AND closed_at IS NULL", c.ID).Scan(&id, &raw); err != nil {
		return ErrConflict
	}
	if action == "resolve" {
		_, err := tx.Exec("UPDATE incident SET closed_at=? WHERE id=?", now, id)
		return err
	}
	var entries []database.IncidentUpdate
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		return err
	}
	if len(entries) >= 100 {
		return ErrLimit
	}
	entries = append(entries, database.IncidentUpdate{TS: now, Message: c.Name})
	payload, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE incident SET updates=? WHERE id=?", string(payload), id)
	return err
}

type Board struct {
	Design        *Design   `json:"design,omitempty"`
	Windows       []Slot    `json:"windows,omitempty"`
	Subscriptions bool      `json:"subscriptions,omitempty"`
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Title         string    `json:"title,omitempty"`
	Now           int64     `json:"now"`
	Days          int       `json:"days"`
	Start         int64     `json:"start"`
	Step          int64     `json:"step"`
	Monitors      []Service `json:"monitors"`
	Settings      *Settings `json:"settings,omitempty"`
}
type Settings struct {
	DomainContact string   `json:"domainContact,omitempty"`
	DomainHost    string   `json:"domainHost,omitempty"`
	Alerts        *Alerts  `json:"alerts,omitempty"`
	Revision      int      `json:"revision"`
	PublicTitle   string   `json:"publicTitle"`
	TeamTitle     string   `json:"teamTitle"`
	Public        []string `json:"public"`
	Team          []string `json:"team"`
	Members       []Member `json:"members"`
}
type Service struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Active   bool     `json:"active"`
	Target   string   `json:"target,omitempty"`
	Interval int      `json:"interval,omitempty"`
	Last     int64    `json:"last"`
	Stale    bool     `json:"stale,omitempty"`
	P95      int      `json:"p95"`
	Up       int      `json:"up"`
	Down     int      `json:"down"`
	Points   []Point  `json:"points"`
	Issues   []Issue  `json:"issues"`
	Checks   []Sample `json:"checks,omitempty"`
}
type Sample struct {
	At   int64 `json:"at"`
	OK   bool  `json:"ok"`
	Code int   `json:"code"`
	MS   int   `json:"ms"`
}
type Point struct {
	Up   int `json:"up"`
	Down int `json:"down"`
	MS   int `json:"ms"`
}
type Issue struct {
	Title   string                    `json:"title"`
	Opened  int64                     `json:"opened"`
	Closed  int64                     `json:"closed"`
	Updates []database.IncidentUpdate `json:"updates"`
}

// Reader views share the same data projections, with neither targets nor
// check errors. All queries use the IDs selected by the authorised view.
func (s *Store) Snapshot(u User, id, audience string, days int) (*Board, error) {
	if days != 1 && days != 7 && days != 30 && days != 90 && !(audience == "public" && days == 0) {
		return nil, ErrInput
	}
	b := &Board{Now: time.Now().Unix(), Monitors: []Service{}}
	var owner string
	cfg := Settings{Members: []Member{}, Public: []string{}, Team: []string{}}
	// Keep the selection and ACL in one short transaction. History scans run
	// afterwards so they don't block the probe writer during large reads.
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if audience == "public" && ValidSlug(id) {
		if err = tx.QueryRow("SELECT space_id FROM page_design WHERE slug=?", id).Scan(&id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrDenied
			}
			return nil, err
		}
	}
	b.ID = id
	if err = tx.QueryRow("SELECT owner,name,public_title,team_title,revision FROM space WHERE id=?", id).Scan(&owner, &b.Name, &cfg.PublicTitle, &cfg.TeamTitle, &cfg.Revision); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDenied
		}
		return nil, err
	}
	filter := ""
	switch audience {
	case "owner":
		if owner != u.ID {
			return nil, ErrDenied
		}
		b.Settings = &cfg
		rows, e := tx.Query("SELECT id,email,subject IS NULL FROM reader WHERE space_id=? AND (subject IS NOT NULL OR expires>?) ORDER BY rowid", id, b.Now)
		if e != nil {
			return nil, e
		}
		for rows.Next() {
			var member Member
			if e = rows.Scan(&member.ID, &member.Email, &member.Pending); e != nil {
				rows.Close()
				return nil, e
			}
			cfg.Members = append(cfg.Members, member)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return nil, err
		}
	case "team":
		if u.ID == "" {
			return nil, ErrDenied
		}
		if owner != u.ID {
			var one int
			if err = tx.QueryRow("SELECT 1 FROM reader WHERE space_id=? AND subject=?", id, u.ID).Scan(&one); err != nil {
				return nil, ErrDenied
			}
		}
		filter = " AND s.shared=1"
		b.Title = cfg.TeamTitle
	case "public":
		filter = " AND s.published=1"
		b.Title = cfg.PublicTitle
	default:
		return nil, ErrInput
	}
	if audience != "team" {
		b.Design, err = loadDesign(tx, id)
		if err != nil {
			return nil, err
		}
	}
	if days == 0 {
		days = 30
		if b.Design != nil {
			days = b.Design.Days
		}
	}
	b.Days = days
	size := days
	if days == 1 {
		size = 48
		b.Step = 1800
		b.Start = b.Now - 86400 + 1
	} else {
		b.Step = 86400
		b.Start = (b.Now/86400 - int64(days) + 1) * 86400
	}
	rows, err := tx.Query(`SELECT m.id,m.name,m.active,m.target,m.interval_s,s.published,s.shared FROM scope s JOIN monitor m ON s.monitor_id=m.id WHERE s.space_id=?`+filter+" ORDER BY m.created_at,m.rowid", id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var m Service
		var published, shared bool
		if err = rows.Scan(&m.ID, &m.Name, &m.Active, &m.Target, &m.Interval, &published, &shared); err != nil {
			rows.Close()
			return nil, err
		}
		if audience != "owner" {
			m.Target = ""
		} else {
			if published {
				cfg.Public = append(cfg.Public, m.ID)
			}
			if shared {
				cfg.Team = append(cfg.Team, m.ID)
			}
		}
		m.Points = make([]Point, size)
		m.Issues = []Issue{}
		b.Monitors = append(b.Monitors, m)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = s.loadAlerts(tx, b, u, audience); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if audience == "public" && len(b.Monitors) == 0 {
		return nil, ErrDenied
	}
	for i := range b.Monitors {
		m := &b.Monitors[i]
		if err = s.history(m, b); err != nil {
			return nil, err
		}
		checks, err := database.ListChecksForMonitor(s.db, m.ID, 3)
		if err != nil {
			return nil, err
		}
		for _, c := range checks {
			if c.TS > m.Last {
				m.Last = c.TS
			}
			if audience == "owner" {
				m.Checks = append(m.Checks, Sample{c.TS, c.OK, c.Code, c.LatencyMS})
			}
		}
		// Evaluate before hiding the monitor's cadence from readers.
		m.Stale = m.Active && database.CheckStale(b.Now, m.Last, m.Interval)
		if audience != "owner" {
			m.Interval = 0
		}
		_, _, m.P95, err = database.UptimeWindow(s.db, m.ID, b.Now-86400, b.Now)
		if err != nil {
			return nil, err
		}
		issues, err := database.ListIncidentsForMonitor(s.db, m.ID, 15)
		if err != nil {
			return nil, err
		}
		for _, v := range issues {
			issue := Issue{Title: v.Title, Opened: v.OpenedAt}
			if v.ClosedAt != nil {
				issue.Closed = *v.ClosedAt
			}
			if err = json.Unmarshal([]byte(v.Updates), &issue.Updates); err != nil {
				return nil, err
			}
			m.Issues = append(m.Issues, issue)
		}
	}
	if audience == "public" {
		b.projectPublic()
	}
	return b, nil
}

func (s *Store) history(m *Service, b *Board) error {
	// Query raw samples and compacted buckets in one SQLite snapshot so
	// retention never makes a sample disappear or count twice.
	rows, err := s.db.Query(`SELECT (ts-?)/? AS slot,SUM(ok),SUM(1-ok),COALESCE(SUM(latency_ms*ok),0)
 FROM check_ WHERE monitor_id=? AND ts BETWEEN ? AND ? GROUP BY slot
 UNION ALL SELECT (unixepoch(day)-?)/86400,up,down,0 FROM day_rollup WHERE monitor_id=? AND ?=86400 AND day>=date(?,'unixepoch')`,
		b.Start, b.Step, m.ID, b.Start, b.Now, b.Start, m.ID, b.Step, b.Start)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var i, up, down, ms int
		if err = rows.Scan(&i, &up, &down, &ms); err != nil {
			return err
		}
		if i < 0 || i >= len(m.Points) {
			continue
		}
		p := &m.Points[i]
		p.Up += up
		p.Down += down
		m.Up += up
		m.Down += down
		if up > 0 && ms > 0 {
			p.MS = ms / up
		}
	}
	return rows.Err()
}
