// Package spaces owns a separate, single-writer SQLite store. Neither the
// legacy admin API nor the installation's prober has a handle to this data.
package spaces

import (
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/google/uuid"
)

// Workspace quotas are returned with the owner's workspace list.
const (
	MaxTeamSpaces   = 5
	MaxMonitors     = 20
	MaxReaders      = 50
	MaxDailyInvites = 50
)

type Store struct {
	readers chan struct{}
	db      *database.DB
	mail    bool
	key     []byte
}
type User struct{ ID, Email string }

var (
	ErrInput    = errors.New("invalid")
	ErrLimit    = errors.New("limit")
	ErrConflict = errors.New("conflict")
	ErrPublish  = errors.New("confirm")
	ErrDenied   = errors.New("denied")
)

const schema = `
CREATE TABLE IF NOT EXISTS space(
 id TEXT PRIMARY KEY, owner TEXT NOT NULL, name TEXT NOT NULL,
 personal INTEGER NOT NULL, public_title TEXT NOT NULL DEFAULT '',
 team_title TEXT NOT NULL DEFAULT '', revision INTEGER NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS one_personal ON space(owner) WHERE personal=1;
CREATE INDEX IF NOT EXISTS by_owner ON space(owner);
CREATE TABLE IF NOT EXISTS scope(
 monitor_id TEXT PRIMARY KEY REFERENCES monitor(id) ON DELETE CASCADE,
 space_id TEXT NOT NULL REFERENCES space(id),
 published INTEGER NOT NULL DEFAULT 0, shared INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS by_space ON scope(space_id);
CREATE TABLE IF NOT EXISTS manual_issue (
 incident_id TEXT PRIMARY KEY REFERENCES incident(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS reader(
 id TEXT PRIMARY KEY, space_id TEXT NOT NULL REFERENCES space(id),
 email TEXT NOT NULL, subject TEXT, expires INTEGER NOT NULL,
 UNIQUE(space_id,email), UNIQUE(space_id,subject)
);
CREATE INDEX IF NOT EXISTS memberships ON reader(subject);
CREATE INDEX IF NOT EXISTS invitations ON reader(email) WHERE subject IS NULL;
`

// Open must only be given the companion store, never the installation store.
func Open(path string) (*Store, error) {
	db, err := database.Open(path)
	if err != nil {
		return nil, err
	}
	if _, err = db.Exec(schema + alertSchema + designSchema); err != nil {
		db.Close()
		return nil, err
	}
	var n int
	if err = db.QueryRow("SELECT COUNT(*) FROM monitor WHERE id NOT IN (SELECT monitor_id FROM scope)").Scan(&n); err != nil || n != 0 {
		db.Close()
		return nil, fmt.Errorf("workspace store contains unscoped monitors or cannot be verified")
	}
	s := &Store{db: db, readers: make(chan struct{}, 4)}
	if err = db.QueryRow("SELECT secret FROM subscription_key WHERE id=1").Scan(&s.key); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}
func (s *Store) Close() error          { return s.db.Close() }
func (s *Store) ProbeDB() *database.DB { return s.db }

type Space struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Personal bool   `json:"personal"`
}
type Member struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Pending bool   `json:"pending"`
}

func (s *Store) List(u User) ([]Space, error) {
	rows, err := s.db.Query(`SELECT s.id,s.name,s.personal,CASE WHEN s.owner=? THEN 'owner' WHEN r.subject IS NULL THEN 'pending' ELSE 'member' END
 FROM space s LEFT JOIN reader r ON s.id=r.space_id AND (r.subject=? OR (r.subject IS NULL AND r.email=? AND expires>? AND NOT EXISTS (SELECT 1 FROM reader x WHERE x.space_id=s.id AND x.subject=?)))
 WHERE s.owner=? OR r.id IS NOT NULL ORDER BY s.rowid`, u.ID, u.ID, u.Email, time.Now().Unix(), u.ID, u.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Space{}
	for rows.Next() {
		var v Space
		if err = rows.Scan(&v.ID, &v.Name, &v.Personal, &v.Role); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func valid(v string, limit int) bool {
	return v != "" && utf8.RuneCountInString(v) <= limit && !strings.ContainsAny(v, "\r\n\x00")
}
func (s *Store) Create(u User, name string, personal bool) (string, error) {
	name = strings.TrimSpace(name)
	if personal {
		name = "StatusDrop"
	}
	if !valid(name, 48) || u.ID == "" {
		return "", ErrInput
	}
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var id string
	if personal {
		err = tx.QueryRow("SELECT id FROM space WHERE owner=? AND personal=1", u.ID).Scan(&id)
		if err == nil {
			return id, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
	} else {
		var n int
		if err = tx.QueryRow("SELECT COUNT(*) FROM space WHERE owner=? AND personal=0", u.ID).Scan(&n); err != nil {
			return "", err
		}
		if n >= MaxTeamSpaces {
			return "", ErrLimit
		}
	}
	id = uuid.NewString()
	if _, err = tx.Exec("INSERT INTO space(id,owner,name,personal) VALUES(?,?,?,?)", id, u.ID, name, personal); err != nil {
		return "", err
	}
	return id, tx.Commit()
}

// IDs in a mutation are untrusted. All changes, including the revision check,
// run under the same immediate transaction as the ownership check.
type Change struct {
	Design   *Design  `json:"design"`
	Rule     *Rule    `json:"rule"`
	Slot     *Slot    `json:"slot"`
	Channel  *Channel `json:"channel"`
	Lang     string   `json:"lang"`
	Revision int      `json:"revision"`
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Target   string   `json:"target"`
	Interval int      `json:"interval"`
	Audience string   `json:"audience"`
	Selected []string `json:"selected"`
	Confirm  bool     `json:"confirm"`
	Email    string   `json:"email"`
}

func (s *Store) Change(u User, id, action string, c Change) error {
	if u.ID == "" {
		return ErrDenied
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	if action == "accept" {
		if u.Email == "" {
			return ErrDenied
		}
		result, err := tx.Exec("UPDATE reader SET subject=? WHERE space_id=? AND email=? AND subject IS NULL AND expires>? AND NOT EXISTS (SELECT 1 FROM reader WHERE space_id=? AND subject=?)", u.ID, id, u.Email, now, id, u.ID)
		if err != nil {
			return err
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return ErrDenied
		}
		if _, err = tx.Exec("UPDATE space SET revision=revision+1 WHERE id=?", id); err != nil {
			return err
		}
		return tx.Commit()
	}
	var rev int
	if err = tx.QueryRow("SELECT revision FROM space WHERE id=? AND owner=?", id, u.ID).Scan(&rev); err != nil {
		return ErrDenied
	}
	if c.Revision != rev {
		return ErrConflict
	}
	c.Name = strings.TrimSpace(c.Name)
	switch action {
	case "monitor", "pause", "resume", "resolve", "incident", "update":
		if action != "monitor" || c.ID != "" {
			var check int
			if err = tx.QueryRow("SELECT 1 FROM scope WHERE space_id=? AND monitor_id=?", id, c.ID).Scan(&check); err != nil {
				return ErrDenied
			}
		}
		switch action {
		case "monitor":
			err = saveMonitor(tx, id, c, now)
		case "pause", "resume":
			_, err = tx.Exec("UPDATE monitor SET active=? WHERE id=?", action == "resume", c.ID)
		case "resolve", "incident", "update":
			err = incident(tx, action, c, now)
		}
	case "rule", "rule-delete", "channel", "maintenance", "maintenance-delete", "test":
		err = s.changeAlert(tx, id, u, action, c, now)
	case "design":
		err = saveDesign(tx, id, c)
	case "page":
		err = savePage(tx, id, c)
	case "rename":
		if !valid(c.Name, 48) {
			return ErrInput
		}
		_, err = tx.Exec("UPDATE space SET name=? WHERE id=?", c.Name, id)
	case "invite":
		address := strings.ToLower(strings.TrimSpace(c.Email))
		parsed, e := mail.ParseAddress(address)
		if e != nil || parsed.Address != address || len(address) > 254 || address == u.Email {
			return ErrInput
		}
		if _, err = tx.Exec("DELETE FROM reader WHERE space_id=? AND subject IS NULL AND expires<=?", id, now); err != nil {
			return err
		}
		var n int
		if err = tx.QueryRow("SELECT COUNT(*) FROM reader WHERE space_id=?", id).Scan(&n); err != nil {
			return err
		}
		if n >= MaxReaders {
			return ErrLimit
		}
		var result sql.Result
		inviteID := uuid.NewString()
		result, err = tx.Exec("INSERT OR IGNORE INTO reader VALUES(?,?,?,NULL,?)", inviteID, id, address, now+7*86400)
		if err == nil {
			if count, _ := result.RowsAffected(); count != 1 {
				return ErrInput
			}
		}
		if err == nil && s.mail {
			if err = tx.QueryRow("SELECT COUNT(*) FROM delivery WHERE space_id=? AND kind='invite' AND created>?", id, now-86400).Scan(&n); err != nil {
				return err
			}
			if n >= MaxDailyInvites {
				return ErrLimit
			}
			if !language(c.Lang) {
				c.Lang = "en"
			}
			_, err = tx.Exec("INSERT INTO delivery(space_id,kind,ref,created,lang) VALUES(?,'invite',?,?,?)", id, inviteID, now, c.Lang)
		}
	case "remove":
		var result sql.Result
		result, err = tx.Exec("DELETE FROM reader WHERE space_id=? AND id=?", id, c.ID)
		if err == nil {
			if count, _ := result.RowsAffected(); count != 1 {
				return ErrDenied
			}
		}
	default:
		return ErrInput
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec("UPDATE space SET revision=revision+1 WHERE id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}

func saveMonitor(tx *sql.Tx, space string, c Change, now int64) error {
	c.Target = strings.TrimSpace(c.Target)
	u, err := url.Parse(c.Target)
	if !valid(c.Name, 64) || database.ValidateMonitor("http", c.Target, c.Interval) != nil || c.Interval < 30 ||
		err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.RawQuery != "" || u.ForceQuery || u.Hostname() == "" || u.Port() != "" && u.Port() != "443" {
		return ErrInput
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !strings.Contains(host, ".") || net.ParseIP(host) != nil || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return ErrInput
	}
	for _, part := range strings.Split(host, ".") {
		if len(part) < 1 || len(part) > 63 || part[0] == '-' || part[len(part)-1] == '-' {
			return ErrInput
		}
		for _, v := range part {
			if !(v >= 'a' && v <= 'z' || v >= '0' && v <= '9' || v == '-') {
				return ErrInput
			}
		}
	}
	var n, dup int
	if err = tx.QueryRow(`SELECT COUNT(*),COUNT(CASE WHEN m.name=? COLLATE NOCASE AND m.id!=? THEN 1 END)
 FROM monitor m JOIN scope s ON s.monitor_id=m.id WHERE s.space_id=?`, c.Name, c.ID, space).Scan(&n, &dup); err != nil {
		return err
	}
	if dup != 0 {
		return ErrInput
	}
	if c.ID != "" {
		_, err = tx.Exec("UPDATE monitor SET name=?,target=?,interval_s=? WHERE id=?", c.Name, c.Target, c.Interval, c.ID)
		return err
	}
	if n >= MaxMonitors {
		return ErrLimit
	}
	id := uuid.NewString()
	if _, err = tx.Exec(`INSERT INTO monitor(id,name,kind,target,interval_s,active,public,created_at) VALUES(?,?,'http',?,?,1,0,?)`, id, c.Name, c.Target, c.Interval, now); err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO scope(monitor_id,space_id) VALUES(?,?)", id, space)
	return err
}

func savePage(tx *sql.Tx, id string, c Change) error {
	if !valid(c.Name, 64) || len(c.Selected) > MaxMonitors {
		return ErrInput
	}
	flag, title := "shared", "team_title"
	if c.Audience == "public" {
		flag, title = "published", "public_title"
	} else if c.Audience != "team" {
		return ErrInput
	}
	seen := map[string]bool{}
	for _, mid := range c.Selected {
		if seen[mid] {
			return ErrInput
		}
		seen[mid] = true
		var already bool
		if err := tx.QueryRow("SELECT published FROM scope WHERE space_id=? AND monitor_id=?", id, mid).Scan(&already); err != nil {
			return ErrDenied
		}
		if flag == "published" && !already && !c.Confirm {
			return ErrPublish
		}
	}
	if _, err := tx.Exec("UPDATE space SET "+title+"=? WHERE id=?", c.Name, id); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE scope SET "+flag+"=0 WHERE space_id=? AND monitor_id NOT IN(SELECT value FROM json_each(?) WHERE value IS NOT NULL)", id, serialize(c.Selected)); err != nil {
		return err
	}
	for _, mid := range c.Selected {
		if _, err := tx.Exec("UPDATE scope SET "+flag+"=1 WHERE space_id=? AND monitor_id=?", id, mid); err != nil {
			return err
		}
	}
	return nil
}

// CanAutoResolve keeps operator-declared incidents open until their owner closes them.
func (s *Store) CanAutoResolve(id string) bool {
	var manual bool
	err := s.db.QueryRow("SELECT EXISTS (SELECT 1 FROM manual_issue WHERE incident_id=?)", id).Scan(&manual)
	return err == nil && !manual
}
