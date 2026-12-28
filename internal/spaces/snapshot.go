package spaces

import (
	"context"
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
	return s.SnapshotContext(context.Background(), u, id, audience, days)
}

// SnapshotContext bounds concurrent work before acquiring a connection.
// Readers use WAL snapshots. They never hold the write lock during a scan.
func (s *Store) SnapshotContext(ctx context.Context, u User, id, audience string, days int) (*Board, error) {
	if days != 1 && days != 7 && days != 30 && days != 90 && !(audience == "public" && days == 0) {
		return nil, ErrInput
	}
	select {
	case s.readers <- struct{}{}:
		defer func() { <-s.readers }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	b := &Board{Now: time.Now().Unix(), Monitors: []Service{}}
	var owner string
	cfg := Settings{Members: []Member{}, Public: []string{}, Team: []string{}}
	// Keep permissions, raw checks, compacted history and incident state
	// in one read-only transaction, including across a concurrent prune.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if audience == "public" && ValidSlug(id) {
		if err = tx.QueryRowContext(ctx, "SELECT space_id FROM page_design WHERE slug=?", id).Scan(&id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrDenied
			}
			return nil, err
		}
	}
	b.ID = id
	if err = tx.QueryRowContext(ctx, "SELECT owner,name,public_title,team_title,revision FROM space WHERE id=?", id).Scan(&owner, &b.Name, &cfg.PublicTitle, &cfg.TeamTitle, &cfg.Revision); err != nil {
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
		rows, e := tx.QueryContext(ctx, "SELECT id,email,subject IS NULL FROM reader WHERE space_id=? AND (subject IS NOT NULL OR expires>?) ORDER BY rowid", id, b.Now)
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
			if err = tx.QueryRowContext(ctx, "SELECT 1 FROM reader WHERE space_id=? AND subject=?", id, u.ID).Scan(&one); err != nil {
				if !errors.Is(err, sql.ErrNoRows) {
					return nil, err
				}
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
	rows, err := tx.QueryContext(ctx, `SELECT m.id,m.name,m.active,m.target,m.interval_s,s.published,s.shared FROM scope s JOIN monitor m ON s.monitor_id=m.id WHERE s.space_id=?`+filter+" ORDER BY m.created_at,m.rowid", id)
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
	if audience == "public" && len(b.Monitors) == 0 {
		return nil, ErrDenied
	}
	rangeSum, err := tx.PrepareContext(ctx, sampleRange)
	if err != nil {
		return nil, err
	}
	defer rangeSum.Close()
	for i := range b.Monitors {
		m := &b.Monitors[i]
		if err = history(ctx, tx, rangeSum, m, b); err != nil {
			return nil, err
		}
		checks, err := database.ListChecksForMonitorContext(ctx, tx, m.ID, 3)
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
		_, _, m.P95, err = database.UptimeWindowContext(ctx, tx, m.ID, b.Now-86400, b.Now)
		if err != nil {
			return nil, err
		}
		issues, err := database.ListIncidentsForMonitorContext(ctx, tx, m.ID, 15)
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
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if audience == "public" {
		b.projectPublic()
	}
	return b, nil
}

// GROUP BY a computed slot sorts every raw check in a temporary B-tree.
// Each indexed range below aggregates at most one slot without that sort.
const sampleRange = `SELECT coalesce(sum(ok),0), count(*)-coalesce(sum(ok),0),
 coalesce(sum(latency_ms*ok),0) FROM check_
 WHERE monitor_id=? AND ts BETWEEN ? AND ?`

func history(ctx context.Context, tx *sql.Tx, ranges *sql.Stmt, m *Service, b *Board) error {
	for i := range m.Points {
		p := &m.Points[i]
		start := b.Start + int64(i)*b.Step
		var ms int64
		if err := ranges.QueryRowContext(ctx, m.ID, start, min(b.Now, start+b.Step-1)).Scan(&p.Up, &p.Down, &ms); err != nil {
			return err
		}
		if p.Up > 0 {
			p.MS = int(ms / int64(p.Up))
		}
		m.Up += p.Up
		m.Down += p.Down
	}
	// Daily rollups do not contain a latency sum. Only raw successes
	// contribute to the mean, as before. Half-hour bins use raw data only.
	if b.Step != 86400 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT (unixepoch(day)-?1)/86400,up,down FROM day_rollup
 WHERE monitor_id=?2 AND day BETWEEN date(?1,'unixepoch') AND date(?3,'unixepoch')`, b.Start, m.ID, b.Now)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var i, up, down int
		if err = rows.Scan(&i, &up, &down); err != nil {
			return err
		}
		if i < 0 || i >= len(m.Points) {
			continue
		}
		m.Points[i].Up += up
		m.Points[i].Down += down
		m.Up += up
		m.Down += down
	}
	return rows.Err()
}
