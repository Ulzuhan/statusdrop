package spaces

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed alerts.sql
var alertSchema string

type Rule struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	IDs      []string `json:"ids"`
	On       bool     `json:"on"`
	Count    int      `json:"count"`
	Back     int      `json:"back"`
	MS       int      `json:"ms"`
	Repeat   int      `json:"repeat"`
	Recover  bool     `json:"recover"`
	Channels []string `json:"channels"`
}
type Slot struct {
	ID       string   `json:"id"`
	Name     string   `json:"name,omitempty"`
	IDs      []string `json:"ids"`
	Start    string   `json:"start"`
	Mins     int      `json:"mins"`
	Announce bool     `json:"announce"`
}
type Channel struct {
	On    bool   `json:"on"`
	Value string `json:"value"`
	Lang  string `json:"lang"`
}
type Alerts struct {
	Rules  []Rule             `json:"rules"`
	Config map[string]Channel `json:"config"`
	Slots  []Slot             `json:"slots"`
	Logs   []Log              `json:"logs"`
}
type Log struct {
	Rule     string   `json:"rule"`
	Key      string   `json:"key"`
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Channels []string `json:"channels"`
	Created  int64    `json:"created"`
	State    string   `json:"state"`
}

var channelKinds = []string{"email", "telegram", "discord", "webhook"}
var keyPattern = regexp.MustCompile("^[A-Za-z0-9_-]{6,64}$")
var telegramPattern = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]{16,100}/(-?[0-9]+|@[A-Za-z0-9_]+)$`)
var discordPattern = regexp.MustCompile(`^/api/webhooks/[0-9]+/[A-Za-z0-9._-]+$`)

func language(l string) bool { return l == "es" || l == "en" || l == "de" || l == "fr" }
func idsValid(tx *sql.Tx, space string, ids []string, public bool) bool {
	if len(ids) == 0 || len(ids) > 20 {
		return false
	}
	for i, v := range ids {
		var published bool
		if slices.Contains(ids[:i], v) || tx.QueryRow("SELECT published FROM scope WHERE space_id=? AND monitor_id=?", space, v).Scan(&published) != nil || public && !published {
			return false
		}
	}
	return true
}
func serialize(v any) string { b, _ := json.Marshal(v); return string(b) }
func mask(kind, value string) string {
	if value == "" || kind == "email" {
		return value
	}
	if kind == "telegram" {
		_, chat, _ := strings.Cut(value, "/")
		return "•••• / " + chat
	}
	u, err := url.Parse(value)
	if err != nil {
		return "••••"
	}
	return u.Hostname() + "/••••"
}
func (s *Store) saveChannel(tx *sql.Tx, space string, u User, c Change) error {
	k, ch := c.ID, c.Channel
	if ch == nil || !slices.Contains(channelKinds, k) || !language(ch.Lang) {
		return ErrInput
	}
	v := strings.TrimSpace(ch.Value)
	if !ch.On {
		v = ""
	} else if k == "email" {
		if !s.mail || u.Email == "" || v != u.Email {
			return ErrInput
		}
	} else if k == "telegram" {
		if !telegramPattern.MatchString(v) {
			return ErrInput
		}
	} else {
		endpoint, err := url.Parse(v)
		if !valid(v, 1024) || err != nil || endpoint.Scheme != "https" || endpoint.User != nil || endpoint.Fragment != "" || endpoint.Port() != "" && endpoint.Port() != "443" || !strings.Contains(endpoint.Hostname(), ".") {
			return ErrInput
		}
		if k == "discord" && (endpoint.Hostname() != "discord.com" || !discordPattern.MatchString(endpoint.Path)) {
			return ErrInput
		}
	}
	if _, err := tx.Exec("DELETE FROM delivery WHERE space_id=? AND state='queued' AND channel=? AND recipient='' AND kind!='invite'", space, k); err != nil {
		return err
	}
	_, err := tx.Exec("INSERT OR REPLACE INTO channel VALUES(?,?,?,?)", space, k, v, ch.Lang)
	return err
}
func (s *Store) changeAlert(tx *sql.Tx, space string, u User, action string, c Change, now int64) error {
	switch action {
	case "channel":
		return s.saveChannel(tx, space, u, c)
	case "rule", "rule-delete":
		id := c.ID
		if action == "rule" {
			r := c.Rule
			if r == nil || !keyPattern.MatchString(r.ID) || !valid(strings.TrimSpace(r.Name), 48) || len(r.Channels) == 0 ||
				!idsValid(tx, space, r.IDs, false) || r.Type != "down" && r.Type != "slow" ||
				r.Count < 1 || r.Count > 5 || r.Back < 1 || r.Back > 5 || r.MS < 50 || r.MS > 90000 ||
				!slices.Contains([]int{0, 15, 30, 60, 120}, r.Repeat) {
				return ErrInput
			}
			id = r.ID
			active := false
			for i, k := range r.Channels {
				if !slices.Contains(channelKinds, k) || slices.Contains(r.Channels[:i], k) {
					return ErrInput
				}
				if k == "email" && s.mail && u.Email != "" {
					lang := c.Lang
					if !language(lang) {
						lang = "en"
					}
					if _, err := tx.Exec("INSERT OR IGNORE INTO channel VALUES(?,?,?,?)", space, k, u.Email, lang); err != nil {
						return err
					}
				}
				var dest string
				if tx.QueryRow("SELECT destination FROM channel WHERE space_id=? AND kind=?", space, k).Scan(&dest) == nil && dest != "" && (k != "email" || s.mail && dest == u.Email) {
					active = true
				}
			}
			if !active && r.On {
				return ErrInput
			}
		}
		if _, err := tx.Exec("DELETE FROM delivery WHERE space_id=? AND ref=? AND state='queued' AND recipient='' AND kind!='invite'", space, id); err != nil {
			return err
		}
		// Replacing a rule resets its consecutive sample counts.
		if _, err := tx.Exec("DELETE FROM alert_rule WHERE space_id=? AND id=?", space, id); err != nil {
			return err
		}
		if action == "rule-delete" {
			return nil
		}
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM alert_rule WHERE space_id=?", space).Scan(&n); err != nil {
			return err
		}
		if n >= 20 {
			return ErrLimit
		}
		_, err := tx.Exec("INSERT INTO alert_rule VALUES(?,?,?)", space, id, serialize(c.Rule))
		return err
	case "test":
		var spec string
		var r Rule
		if tx.QueryRow("SELECT spec FROM alert_rule WHERE space_id=? AND id=?", space, c.ID).Scan(&spec) != nil || json.Unmarshal([]byte(spec), &r) != nil || !r.On || !slices.Contains(r.IDs, c.Target) {
			return ErrInput
		}
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM delivery WHERE space_id=? AND kind='test' AND created>?", space, now-600).Scan(&n); err != nil {
			return err
		}
		if n >= 40 {
			return ErrLimit
		}
		return queueRule(tx, space, r, c.Target, "test", now)
	case "maintenance", "maintenance-delete":
		id := c.ID
		if action == "maintenance" {
			if c.Slot == nil {
				return ErrInput
			}
			id = c.Slot.ID
		}
		if _, err := tx.Exec("DELETE FROM delivery WHERE space_id=? AND kind='maint' AND ref=? AND state='queued'", space, id); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM maintenance WHERE space_id=? AND id=?", space, id); err != nil {
			return err
		}
		if action == "maintenance-delete" {
			return nil
		}
		w := c.Slot
		start, err := time.Parse("2006-01-02T15:04", w.Start)
		if err != nil || start.Unix() < now-59 || start.Unix() > now+366*86400 || !keyPattern.MatchString(id) || !valid(strings.TrimSpace(w.Name), 56) || w.Mins < 5 || w.Mins > 1440 || !idsValid(tx, space, w.IDs, false) {
			return ErrInput
		}
		var n int
		if err = tx.QueryRow("SELECT count(*) FROM maintenance WHERE space_id=? AND ends>?", space, now).Scan(&n); err != nil {
			return err
		}
		if n >= 20 {
			return ErrLimit
		}
		if _, err = tx.Exec("INSERT INTO maintenance VALUES(?,?,?,?,?)", space, id, serialize(w), start.Unix(), start.Unix()+int64(60*w.Mins)); err != nil {
			return err
		}
		if !w.Announce {
			return nil
		}
		var visible int
		if err = tx.QueryRow(`SELECT count(*) FROM scope WHERE space_id=? AND published=1 AND monitor_id IN(SELECT value FROM json_each(?))`, space, serialize(w.IDs)).Scan(&visible); err != nil {
			return err
		}
		if visible == 0 {
			return ErrInput
		}
		_, err = tx.Exec(`INSERT INTO delivery(space_id,kind,ref,recipient,created)
 SELECT space_id,'maint',?,id,? FROM subscriber u WHERE space_id=? AND confirmed>0 AND json_extract(prefs,'$.maint')
 AND EXISTS (SELECT 1 FROM scope WHERE space_id=u.space_id AND published=1 AND monitor_id IN(SELECT value FROM json_each(?)) AND monitor_id IN(SELECT value FROM json_each(u.prefs,'$.ids')))`, id, now, space, serialize(w.IDs))
		return err
	}
	return ErrInput
}

func scanSpecs[T any](tx *sql.Tx, query string, args ...any) ([]T, error) {
	list := []T{}
	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		var v T
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &v); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (s *Store) loadAlerts(tx *sql.Tx, b *Board, u User, audience string) error {
	if audience == "team" {
		return nil
	}
	slots, err := scanSpecs[Slot](tx, "SELECT spec FROM maintenance WHERE space_id=? AND ends>? ORDER BY starts", b.ID, b.Now)
	if err != nil {
		return err
	}
	b.Subscriptions = s.mail
	if audience == "public" {
		for _, w := range slots {
			if !w.Announce {
				continue
			}
			v := Slot{Start: w.Start, Mins: w.Mins, Announce: true}
			for _, m := range b.Monitors {
				if slices.Contains(w.IDs, m.ID) {
					v.IDs = append(v.IDs, m.ID)
				}
			}
			if len(v.IDs) > 0 {
				b.Windows = append(b.Windows, v)
			}
		}
		return nil
	}
	a := &Alerts{Slots: slots, Config: map[string]Channel{}, Logs: []Log{}}
	b.Settings.Alerts = a
	a.Rules, err = scanSpecs[Rule](tx, "SELECT spec FROM alert_rule WHERE space_id=? ORDER BY rowid", b.ID)
	if err != nil {
		return err
	}
	for _, k := range channelKinds {
		var v Channel
		err = tx.QueryRow("SELECT destination,lang FROM channel WHERE space_id=? AND kind=?", b.ID, k).Scan(&v.Value, &v.Lang)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if k == "email" {
			if err == sql.ErrNoRows {
				v.Value = u.Email
			}
			if !s.mail || v.Value != u.Email {
				v.Value = ""
			}
		}
		v.On = v.Value != ""
		v.Value = mask(k, v.Value)
		a.Config[k] = v
	}
	rows, err := tx.Query(`SELECT seq,kind,monitor,channel,created,state,ref FROM delivery WHERE space_id=? AND recipient='' AND kind!='invite' ORDER BY seq DESC LIMIT 80`, b.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var seq int64
		var k string
		var v Log
		if err = rows.Scan(&seq, &v.Kind, &v.ID, &k, &v.Created, &v.State, &v.Rule); err != nil {
			return err
		}
		v.Channels = []string{k}
		v.Key = strconv.FormatInt(seq, 10)
		a.Logs = append(a.Logs, v)
	}
	return rows.Err()
}
