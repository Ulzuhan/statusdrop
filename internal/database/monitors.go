package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type Monitor struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Target    string `json:"target"`
	IntervalS int    `json:"interval_s"`
	Active    int    `json:"active"`
	Public    int    `json:"public"`
	CreatedAt int64  `json:"created_at"`
}

type Check struct {
	ID        int64  `json:"id"`
	MonitorID string `json:"monitor_id"`
	TS        int64  `json:"ts"`
	OK        bool   `json:"ok"`
	LatencyMS int    `json:"latency_ms"`
	Code      int    `json:"code"`
	Err       string `json:"err"`
}

type Incident struct {
	ID        string `json:"id"`
	MonitorID string `json:"monitor_id"`
	OpenedAt  int64  `json:"opened_at"`
	ClosedAt  *int64 `json:"closed_at"`
	Title     string `json:"title"`
	Updates   string `json:"updates"`
}

type IncidentUpdate struct {
	TS      int64  `json:"ts"`
	Message string `json:"message"`
}

type DayPoint struct {
	Day       string   `json:"day"`
	Up        int      `json:"up"`
	Down      int      `json:"down"`
	UptimePct *float64 `json:"uptime_pct"`
}

// ValidateMonitor checks kind/target shape (scheme, host, port range, control chars).
// SSRF protection against private, loopback, and link-local IP addresses is enforced
// at dial time in the prober unless STATUSDROP_ALLOW_PRIVATE_TARGETS=true.
func ValidateMonitor(kind, target string, intervalS int) error {
	target = strings.TrimSpace(target)
	if len(target) > 2048 {
		return fmt.Errorf("target must be 2048 characters or fewer")
	}
	for i := 0; i < len(target); i++ {
		if target[i] < 0x20 || target[i] == 0x7f {
			return fmt.Errorf("target contains invalid control characters")
		}
	}
	switch kind {
	case "http":
		u, err := url.Parse(target)
		if err != nil || u.Host == "" {
			return fmt.Errorf("http target must be an absolute URL with a host")
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			return fmt.Errorf("http target scheme must be http or https")
		}
		if strings.Contains(u.Host, " ") {
			return fmt.Errorf("http target host must not contain spaces")
		}
	case "tcp":
		host, port, err := net.SplitHostPort(target)
		if err != nil || host == "" {
			return fmt.Errorf("tcp target must be host:port")
		}
		if strings.Contains(host, " ") {
			return fmt.Errorf("tcp target host must not contain spaces")
		}
		p, err := strconv.Atoi(port)
		if err != nil || p < 1 || p > 65535 {
			return fmt.Errorf("tcp target port must be 1-65535")
		}
	default:
		return fmt.Errorf("kind must be http or tcp")
	}
	if intervalS < 10 || intervalS > 3600 {
		return fmt.Errorf("interval_s must be 10-3600")
	}
	return nil
}

// CreateMonitor creates a public monitor. The API and the admin form create
// private ones unless told otherwise; they call CreateMonitorWithVisibility.
func CreateMonitor(db *DB, name, kind, target string, intervalS int) (*Monitor, error) {
	return CreateMonitorWithVisibility(db, name, kind, target, intervalS, 1)
}

func CreateMonitorWithVisibility(db *DB, name, kind, target string, intervalS, public int) (*Monitor, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if len(name) > 120 {
		return nil, fmt.Errorf("name must be 120 characters or fewer")
	}
	for i := 0; i < len(name); i++ {
		if name[i] < 0x20 || name[i] == 0x7f {
			return nil, fmt.Errorf("name contains invalid control characters")
		}
	}
	if public != 0 && public != 1 {
		return nil, fmt.Errorf("public must be 0 or 1")
	}
	if err := ValidateMonitor(kind, target, intervalS); err != nil {
		return nil, err
	}
	m := &Monitor{
		ID:        uuid.NewString(),
		Name:      name,
		Kind:      kind,
		Target:    strings.TrimSpace(target),
		IntervalS: intervalS,
		Active:    1,
		Public:    public,
		CreatedAt: time.Now().Unix(),
	}
	_, err := db.Exec(`INSERT INTO monitor(id, name, kind, target, interval_s, active, public, created_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.Name, m.Kind, m.Target, m.IntervalS, m.Active, m.Public, m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func scanMonitors(rows *sql.Rows) ([]*Monitor, error) {
	var out []*Monitor
	for rows.Next() {
		var m Monitor
		if err := rows.Scan(&m.ID, &m.Name, &m.Kind, &m.Target, &m.IntervalS, &m.Active, &m.Public, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &m)
	}
	return out, rows.Err()
}

func ListMonitors(db *DB) ([]*Monitor, error) {
	rows, err := db.Query(`SELECT id, name, kind, target, interval_s, active, public, created_at
		FROM monitor ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMonitors(rows)
}

func ListPublicMonitors(db *DB) ([]*Monitor, error) {
	rows, err := db.Query(`SELECT id, name, kind, target, interval_s, active, public, created_at
		FROM monitor WHERE public = 1 ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMonitors(rows)
}

func GetMonitor(db *DB, id string) (*Monitor, error) {
	var m Monitor
	err := db.QueryRow(`SELECT id, name, kind, target, interval_s, active, public, created_at
		FROM monitor WHERE id = ?`, id).
		Scan(&m.ID, &m.Name, &m.Kind, &m.Target, &m.IntervalS, &m.Active, &m.Public, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func UpdateMonitor(db *DB, id, name, kind, target string, intervalS, active int) (*Monitor, error) {
	return UpdateMonitorFull(db, id, name, kind, target, intervalS, active, -1)
}

func UpdateMonitorFull(db *DB, id, name, kind, target string, intervalS, active, public int) (*Monitor, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if len(name) > 120 {
		return nil, fmt.Errorf("name must be 120 characters or fewer")
	}
	for i := 0; i < len(name); i++ {
		if name[i] < 0x20 || name[i] == 0x7f {
			return nil, fmt.Errorf("name contains invalid control characters")
		}
	}
	checkInterval := intervalS
	if checkInterval <= 0 {
		checkInterval = 30
	}
	if err := ValidateMonitor(kind, target, checkInterval); err != nil {
		return nil, err
	}
	if active != -1 && active != 0 && active != 1 {
		return nil, fmt.Errorf("active must be 0 or 1")
	}
	if public != -1 && public != 0 && public != 1 {
		return nil, fmt.Errorf("public must be 0 or 1")
	}
	res, err := db.Exec(`UPDATE monitor SET
		name = ?, kind = ?, target = ?,
		interval_s = CASE WHEN ? > 0 THEN ? ELSE interval_s END,
		active = CASE WHEN ? >= 0 THEN ? ELSE active END,
		public = CASE WHEN ? >= 0 THEN ? ELSE public END
		WHERE id = ?`,
		name, kind, strings.TrimSpace(target), intervalS, intervalS, active, active, public, public, id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, sql.ErrNoRows
	}
	return GetMonitor(db, id)
}

func DeleteMonitor(db *DB, id string) error {
	res, err := db.Exec(`DELETE FROM monitor WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	db.bumpCheckVersion()
	return nil
}

// TruncateUTF8 safely truncates s to at most maxBytes, never slicing across
// a multi-byte UTF-8 rune boundary.
func TruncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	if maxBytes <= 0 {
		return ""
	}
	for maxBytes > 0 && !utf8.RuneStart(s[maxBytes]) {
		maxBytes--
	}
	return s[:maxBytes]
}

func RecordCheck(db *DB, monitorID string, ts int64, ok bool, latencyMS, code int, errStr string) error {
	okInt := 0
	if ok {
		okInt = 1
	}
	if latencyMS < 0 {
		latencyMS = 0
	}
	if code < 0 || code > 999 {
		code = 0
	}
	errStr = TruncateUTF8(errStr, 500)
	_, err := db.Exec(`INSERT INTO check_(monitor_id, ts, ok, latency_ms, code, err)
		VALUES(?, ?, ?, ?, ?, ?)`, monitorID, ts, okInt, latencyMS, code, errStr)
	if err == nil {
		db.bumpCheckVersion()
	}
	return err
}

// Both the connection pool and a pinned read transaction can serve these
// queries. A workspace board uses one read snapshot for the entire response.
type queryReader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func ListChecksForMonitor(db *DB, monitorID string, limit int) ([]*Check, error) {
	return ListChecksForMonitorContext(context.Background(), db, monitorID, limit)
}

func ListChecksForMonitorContext(ctx context.Context, db queryReader, monitorID string, limit int) ([]*Check, error) {
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}
	rows, err := db.QueryContext(ctx, `SELECT id, monitor_id, ts, ok, latency_ms, code, err
		FROM check_ WHERE monitor_id = ? ORDER BY ts DESC, id DESC LIMIT ?`, monitorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Check
	for rows.Next() {
		var c Check
		var okInt int
		if err := rows.Scan(&c.ID, &c.MonitorID, &c.TS, &okInt, &c.LatencyMS, &c.Code, &c.Err); err != nil {
			return nil, err
		}
		c.OK = okInt == 1
		out = append(out, &c)
	}
	return out, rows.Err()
}

func LatestChecksAll(db *DB) (map[string]*Check, error) {
	rows, err := db.Query(`SELECT c.id, c.monitor_id, c.ts, c.ok, c.latency_ms, c.code, c.err
		FROM check_ c
		INNER JOIN (SELECT monitor_id, MAX(id) AS max_id FROM check_ GROUP BY monitor_id) latest
		ON c.id = latest.max_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]*Check)
	for rows.Next() {
		var c Check
		var okInt int
		if err := rows.Scan(&c.ID, &c.MonitorID, &c.TS, &okInt, &c.LatencyMS, &c.Code, &c.Err); err != nil {
			return nil, err
		}
		c.OK = okInt == 1
		out[c.MonitorID] = &c
	}
	return out, rows.Err()
}

var ErrIncidentAlreadyOpen = errors.New("an incident is already open for this monitor")

// CreateIncidentStrict attempts to insert an open incident. If an incident
// is already open for this monitor (enforced by the unique index
// idx_open_incident_per_monitor), it returns ErrIncidentAlreadyOpen.
func CreateIncidentStrict(db *DB, monitorID, title string, now int64) (*Incident, error) {
	if open, err := OpenIncidentForMonitor(db, monitorID); err == nil && open != nil {
		return nil, ErrIncidentAlreadyOpen
	}
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		title = "Monitor failing"
	}
	for i := 0; i < len(title); i++ {
		if title[i] < 0x20 || title[i] == 0x7f {
			return nil, fmt.Errorf("title contains invalid control characters")
		}
	}
	title = TruncateUTF8(title, 200)
	inc := &Incident{
		ID:        uuid.NewString(),
		MonitorID: monitorID,
		OpenedAt:  now,
		Title:     title,
		Updates:   "[]",
	}
	_, err := db.Exec(`INSERT INTO incident(id, monitor_id, opened_at, closed_at, title, updates)
		VALUES(?, ?, ?, NULL, ?, ?)`, inc.ID, inc.MonitorID, inc.OpenedAt, inc.Title, inc.Updates)
	if err != nil {
		if open, openErr := OpenIncidentForMonitor(db, monitorID); openErr == nil && open != nil {
			return nil, ErrIncidentAlreadyOpen
		}
		return nil, err
	}
	return inc, nil
}

// OpenIncident creates an incident unless one is already open for the
// monitor, in which case the existing one is returned. Auto-open (prober)
// uses this so a flapping monitor never stacks incidents.
func OpenIncident(db *DB, monitorID, title string, now int64) (*Incident, error) {
	inc, err := CreateIncidentStrict(db, monitorID, title, now)
	if errors.Is(err, ErrIncidentAlreadyOpen) {
		return OpenIncidentForMonitor(db, monitorID)
	}
	return inc, err
}

func OpenIncidentForMonitor(db *DB, monitorID string) (*Incident, error) {
	var inc Incident
	var closedAt sql.NullInt64
	err := db.QueryRow(`SELECT id, monitor_id, opened_at, closed_at, title, updates
		FROM incident WHERE monitor_id = ? AND closed_at IS NULL
		ORDER BY opened_at DESC LIMIT 1`, monitorID).
		Scan(&inc.ID, &inc.MonitorID, &inc.OpenedAt, &closedAt, &inc.Title, &inc.Updates)
	if err != nil {
		return nil, err
	}
	if closedAt.Valid {
		v := closedAt.Int64
		inc.ClosedAt = &v
	}
	return &inc, nil
}

func CloseIncident(db *DB, id string, now int64) (*Incident, error) {
	// A single conditional statement returns the row that won the transition.
	// A second SELECT could fail after the update had already committed.
	var closed Incident
	err := db.QueryRow(`UPDATE incident SET closed_at = ?
        WHERE id = ? AND closed_at IS NULL
        RETURNING id, monitor_id, opened_at, closed_at, title, updates`, now, id).
		Scan(&closed.ID, &closed.MonitorID, &closed.OpenedAt, &closed.ClosedAt, &closed.Title, &closed.Updates)
	if err != nil {
		return nil, err
	}
	return &closed, nil
}

func GetIncident(db *DB, id string) (*Incident, error) {
	var inc Incident
	var closedAt sql.NullInt64
	err := db.QueryRow(`SELECT id, monitor_id, opened_at, closed_at, title, updates
		FROM incident WHERE id = ?`, id).
		Scan(&inc.ID, &inc.MonitorID, &inc.OpenedAt, &closedAt, &inc.Title, &inc.Updates)
	if err != nil {
		return nil, err
	}
	if closedAt.Valid {
		v := closedAt.Int64
		inc.ClosedAt = &v
	}
	return &inc, nil
}

func ListOpenIncidents(db *DB) ([]*Incident, error) {
	rows, err := db.Query(`SELECT id, monitor_id, opened_at, closed_at, title, updates
		FROM incident WHERE closed_at IS NULL ORDER BY opened_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Incident
	for rows.Next() {
		var inc Incident
		var closedAt sql.NullInt64
		if err := rows.Scan(&inc.ID, &inc.MonitorID, &inc.OpenedAt, &closedAt, &inc.Title, &inc.Updates); err != nil {
			return nil, err
		}
		out = append(out, &inc)
	}
	return out, rows.Err()
}

func ListPublicOpenIncidents(db *DB) ([]*Incident, error) {
	rows, err := db.Query(`SELECT i.id, i.monitor_id, i.opened_at, i.closed_at, i.title, i.updates
		FROM incident i
		INNER JOIN monitor m ON m.id = i.monitor_id
		WHERE i.closed_at IS NULL AND m.public = 1
		ORDER BY i.opened_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Incident
	for rows.Next() {
		var inc Incident
		var closedAt sql.NullInt64
		if err := rows.Scan(&inc.ID, &inc.MonitorID, &inc.OpenedAt, &closedAt, &inc.Title, &inc.Updates); err != nil {
			return nil, err
		}
		out = append(out, &inc)
	}
	return out, rows.Err()
}

func ListAllIncidents(db *DB, limit int) ([]*Incident, error) {
	if limit <= 0 {
		limit = 100
	} else if limit > 500 {
		limit = 500
	}
	rows, err := db.Query(`SELECT id, monitor_id, opened_at, closed_at, title, updates
		FROM incident ORDER BY opened_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Incident
	for rows.Next() {
		var inc Incident
		var closedAt sql.NullInt64
		if err := rows.Scan(&inc.ID, &inc.MonitorID, &inc.OpenedAt, &closedAt, &inc.Title, &inc.Updates); err != nil {
			return nil, err
		}
		if closedAt.Valid {
			v := closedAt.Int64
			inc.ClosedAt = &v
		}
		out = append(out, &inc)
	}
	return out, rows.Err()
}

func ListIncidentsForMonitor(db *DB, monitorID string, limit int) ([]*Incident, error) {
	return ListIncidentsForMonitorContext(context.Background(), db, monitorID, limit)
}

func ListIncidentsForMonitorContext(ctx context.Context, db queryReader, monitorID string, limit int) ([]*Incident, error) {
	if limit <= 0 {
		limit = 100
	} else if limit > 500 {
		limit = 500
	}
	rows, err := db.QueryContext(ctx, `SELECT id, monitor_id, opened_at, closed_at, title, updates
		FROM incident WHERE monitor_id = ? ORDER BY opened_at DESC LIMIT ?`, monitorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Incident
	for rows.Next() {
		var inc Incident
		var closedAt sql.NullInt64
		if err := rows.Scan(&inc.ID, &inc.MonitorID, &inc.OpenedAt, &closedAt, &inc.Title, &inc.Updates); err != nil {
			return nil, err
		}
		if closedAt.Valid {
			v := closedAt.Int64
			inc.ClosedAt = &v
		}
		out = append(out, &inc)
	}
	return out, rows.Err()
}

func AddIncidentUpdate(db *DB, id, message string, now int64) (*Incident, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return nil, fmt.Errorf("message is required")
	}
	for i := 0; i < len(message); i++ {
		if message[i] < 0x20 || message[i] == 0x7f {
			return nil, fmt.Errorf("message contains invalid control characters")
		}
	}
	message = TruncateUTF8(message, 500)

	db.writeMu.Lock()
	defer db.writeMu.Unlock()

	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var inc Incident
	var closedAt sql.NullInt64
	err = tx.QueryRow(`SELECT id, monitor_id, opened_at, closed_at, title, updates
		FROM incident WHERE id = ?`, id).
		Scan(&inc.ID, &inc.MonitorID, &inc.OpenedAt, &closedAt, &inc.Title, &inc.Updates)
	if err != nil {
		return nil, err
	}
	if closedAt.Valid {
		v := closedAt.Int64
		inc.ClosedAt = &v
	}

	var list []IncidentUpdate
	_ = json.Unmarshal([]byte(inc.Updates), &list)
	list = append(list, IncidentUpdate{TS: now, Message: message})
	raw, err := json.Marshal(list)
	if err != nil {
		return nil, err
	}
	res, err := tx.Exec(`UPDATE incident SET updates = ? WHERE id = ?`, string(raw), id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, sql.ErrNoRows
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	inc.Updates = string(raw)
	return &inc, nil
}

// CheckStale marks a gap after three expected intervals. It never records
// failures or changes incident thresholds, retention or uptime calculations.
func CheckStale(now, last int64, interval int) bool {
	return last > 0 && interval > 0 && now-last >= 3*int64(interval)
}

type UptimeStats struct {
	Last int64
	Up   int
	Down int
	P95  int
}

// UptimeWindowAll aggregates up/down counts plus p95 latency for all monitors
// in [since, now] using a single query.
func UptimeWindowAll(db *DB, since, now int64) (map[string]UptimeStats, error) {
	rows, err := db.Query(`SELECT monitor_id, ok, latency_ms, ts FROM check_
		WHERE ts >= ? AND ts <= ?`, since, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type monAccum struct {
		last      int64
		up, down  int
		latencies []int
	}
	accum := make(map[string]*monAccum)
	for rows.Next() {
		var monID string
		var okInt, ms int
		var ts int64
		if err := rows.Scan(&monID, &okInt, &ms, &ts); err != nil {
			return nil, err
		}
		ma := accum[monID]
		if ma == nil {
			ma = &monAccum{latencies: make([]int, 0, 128)}
			accum[monID] = ma
		}
		ma.last = max(ma.last, ts)
		if okInt == 1 {
			ma.up++
			ma.latencies = append(ma.latencies, ms)
		} else {
			ma.down++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	res := make(map[string]UptimeStats, len(accum))
	for monID, ma := range accum {
		res[monID] = UptimeStats{
			Last: ma.last,
			Up:   ma.up,
			Down: ma.down,
			P95:  percentile95(ma.latencies),
		}
	}
	return res, nil
}

// UptimeWindow returns up/down counts plus p95 latency of successful checks
// in [since, now]. p95 is -1 when there is nothing to measure.
func UptimeWindow(db *DB, monitorID string, since, now int64) (up, down int, p95 int, err error) {
	return UptimeWindowContext(context.Background(), db, monitorID, since, now)
}

func UptimeWindowContext(ctx context.Context, db queryReader, monitorID string, since, now int64) (up, down int, p95 int, err error) {
	rows, err := db.QueryContext(ctx, `SELECT ok, latency_ms FROM check_
		WHERE monitor_id = ? AND ts >= ? AND ts <= ? ORDER BY ts DESC LIMIT 20000`,
		monitorID, since, now)
	if err != nil {
		return 0, 0, -1, err
	}
	defer rows.Close()
	latencies := make([]int, 0, 128)
	for rows.Next() {
		var okInt, ms int
		if err := rows.Scan(&okInt, &ms); err != nil {
			return 0, 0, -1, err
		}
		if okInt == 1 {
			up++
			latencies = append(latencies, ms)
		} else {
			down++
		}
	}
	if err := rows.Err(); err != nil {
		return 0, 0, -1, err
	}
	return up, down, percentile95(latencies), nil
}

func percentile95(latencies []int) int {
	if len(latencies) == 0 {
		return -1
	}
	sort.Ints(latencies)
	idx := (95*len(latencies)+99)/100 - 1 // ceil(0.95n)-1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(latencies) {
		idx = len(latencies) - 1
	}
	return latencies[idx]
}

func Pct(up, down int) *float64 {
	total := up + down
	if total == 0 {
		return nil
	}
	v := float64(up) * 100.0 / float64(total)
	return &v
}

// Generate at most 90 UTC days, not a temporary sort of every raw probe.
// Each count is a bounded range on idx_check_monitor_ts_covering. Read both
// sources in one statement so a concurrent retention pass cannot move a row
// between reading its rollup and reading the live checks.
const daySeriesQuery = `
 WITH RECURSIVE calendar(start) AS (
   VALUES (?1)
   UNION ALL SELECT start + 86400 FROM calendar WHERE start < ?2
 )
 SELECT date(c.start, 'unixepoch'),
        COALESCE(r.up, 0) + (SELECT count(*) FROM check_
          WHERE monitor_id = ?3 AND ts >= c.start AND ts < c.start + 86400 AND ok = 1),
        COALESCE(r.down, 0) + (SELECT count(*) FROM check_
          WHERE monitor_id = ?3 AND ts >= c.start AND ts < c.start + 86400 AND ok = 0)
 FROM calendar c
 LEFT JOIN day_rollup r ON r.monitor_id = ?3 AND r.day = date(c.start, 'unixepoch')
 ORDER BY c.start`

// DaySeries returns daily counts in UTC, oldest first.
func DaySeries(db *DB, monitorID string, days int, now int64) ([]DayPoint, error) {
	return DaySeriesContext(context.Background(), db, monitorID, days, now)
}

// DaySeriesContext stops waiting and releases the reader if the caller leaves.
func DaySeriesContext(ctx context.Context, db *DB, monitorID string, days int, now int64) ([]DayPoint, error) {
	select {
	case db.historyReads <- struct{}{}:
		defer func() { <-db.historyReads }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	days = min(90, max(1, days))
	today := time.Unix(now, 0).UTC().Truncate(24 * time.Hour)
	first := today.AddDate(0, 0, 1-days)
	rows, err := db.QueryContext(ctx, daySeriesQuery, first.Unix(), today.Unix(), monitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DayPoint, 0, days)
	for rows.Next() {
		var p DayPoint
		if err := rows.Scan(&p.Day, &p.Up, &p.Down); err != nil {
			return nil, err
		}
		p.UptimePct = Pct(p.Up, p.Down)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Prune folds checks older than the retention window into day_rollup and
// deletes them. Each check contributes exactly once: folded rows are
// removed, so DaySeries never double-counts. Rollup p95 is left as-is
// (live p95 always comes from raw checks); up/down are exact.
func Prune(db *DB, now int64, retentionDays int) error {
	if retentionDays < 1 {
		retentionDays = 1
	}
	t := time.Unix(now, 0).UTC()
	today := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	cutoff := today.AddDate(0, 0, -retentionDays).Unix()

	db.writeMu.Lock()
	defer db.writeMu.Unlock()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	type agg struct {
		monitorID, day string
		up, down       int
	}
	var aggs []agg

	err = func() error {
		rows, err := tx.Query(`SELECT monitor_id, date(ts, 'unixepoch') AS d,
			SUM(CASE WHEN ok = 1 THEN 1 ELSE 0 END),
			SUM(CASE WHEN ok = 0 THEN 1 ELSE 0 END)
			FROM check_ WHERE ts < ? GROUP BY monitor_id, d`, cutoff)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a agg
			if err := rows.Scan(&a.monitorID, &a.day, &a.up, &a.down); err != nil {
				return err
			}
			aggs = append(aggs, a)
		}
		return rows.Err()
	}()
	if err != nil {
		return err
	}

	for _, a := range aggs {
		_, err := tx.Exec(`INSERT INTO day_rollup(monitor_id, day, up, down, p95_ms)
			VALUES(?, ?, ?, ?, 0)
			ON CONFLICT(monitor_id, day) DO UPDATE SET
				up = day_rollup.up + excluded.up,
				down = day_rollup.down + excluded.down`,
			a.monitorID, a.day, a.up, a.down)
		if err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM check_ WHERE ts < ?`, cutoff); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM oidc_sessions WHERE expires_at <= ?`, now); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM oidc_logout_jtis WHERE expires_at <= ?`, now); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	db.bumpCheckVersion()
	return nil
}
