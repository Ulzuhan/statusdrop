package spaces

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

func queueRule(tx *sql.Tx, space string, r Rule, monitor, kind string, now int64) error {
	result, err := tx.Exec(`INSERT INTO delivery(space_id,kind,monitor,channel,ref,created,lang)
 SELECT space_id,?,?,kind,?,?,lang FROM channel WHERE space_id=? AND destination!=''
 AND kind IN (SELECT value FROM json_each(?)) AND EXISTS (SELECT 1 FROM monitor WHERE id=? AND active=1)`, kind, monitor, r.ID, now, space, serialize(r.Channels), monitor)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); kind == "test" && n == 0 {
		return ErrInput
	}
	return nil
}

type sample struct {
	seq, at          int64
	space, rule, mid string
	ok               bool
	ms               int
	spec             string
}

func muted(tx *sql.Tx, space, mid string, at int64) (bool, error) {
	var quiet bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM maintenance w WHERE space_id=? AND starts<=? AND ends>?
 AND ? IN (SELECT value FROM json_each(w.spec,'$.ids')))`, space, at, at, mid).Scan(&quiet)
	return quiet, err
}
func evaluate(tx *sql.Tx, e sample) error {
	var r Rule
	if err := json.Unmarshal([]byte(e.spec), &r); err != nil {
		return err
	}
	var bad, good int
	var last int64
	err := tx.QueryRow("SELECT failures,successes,notified FROM streak WHERE space_id=? AND rule=? AND monitor=?", e.space, e.rule, e.mid).Scan(&bad, &good, &last)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	quiet, err := muted(tx, e.space, e.mid, e.at)
	if err != nil {
		return err
	}
	kind := ""
	switch {
	case quiet:
		bad, good, last = 0, 0, 0
	case r.Type == "slow" && !e.ok:
		// An unavailable endpoint is neither a fast nor a slow response.
		bad, good = 0, 0
	case !e.ok || r.Type == "slow" && e.ms > r.MS:
		bad++
		good = 0
		if bad >= r.Count && (last == 0 || r.Repeat > 0 && e.at-last >= int64(60*r.Repeat)) {
			kind = r.Type
			last = e.at
		}
	default:
		good++
		bad = 0
		if good >= r.Back && last > 0 {
			if r.Recover {
				kind = "up"
			}
			last = 0
		}
	}
	if kind != "" {
		if err = queueRule(tx, e.space, r, e.mid, kind, e.at); err != nil {
			return err
		}
	}
	_, err = tx.Exec("INSERT OR REPLACE INTO streak VALUES(?,?,?,?,?,?)", e.space, e.rule, e.mid, bad, good, last)
	return err
}

func (s *Store) processSamples() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT e.seq,e.space_id,e.rule,e.monitor,e.ts,e.ok,e.ms,r.spec FROM sample_event e
 JOIN alert_rule r ON r.space_id=e.space_id AND r.id=e.rule ORDER BY e.seq LIMIT 128`)
	if err != nil {
		return err
	}
	var batch []sample
	for rows.Next() {
		var v sample
		if err = rows.Scan(&v.seq, &v.space, &v.rule, &v.mid, &v.at, &v.ok, &v.ms, &v.spec); err != nil {
			rows.Close()
			return err
		}
		batch = append(batch, v)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, e := range batch {
		if err = evaluate(tx, e); err != nil {
			return err
		}
	}
	if len(batch) > 0 {
		if _, err = tx.Exec("DELETE FROM sample_event WHERE seq<=?", batch[len(batch)-1].seq); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Message struct {
	Design                                                                                 *Design
	Channel, Destination, Kind, Lang, Space, Workspace, Monitor, Host, Rule, Detail, Token string
	Created                                                                                int64
}

var discard = errors.New("no longer eligible")

func (s *Store) prepare(tx *sql.Tx, seq, now int64) (Message, error) {
	var m Message
	var mid, recipient, ref string
	err := tx.QueryRow(`SELECT d.channel,d.kind,d.space_id,s.name,d.monitor,d.ref,d.recipient,d.created,d.lang
 FROM delivery d JOIN space s ON s.id=d.space_id WHERE d.seq=? AND state='queued'`, seq).Scan(&m.Channel, &m.Kind, &m.Space, &m.Workspace, &mid, &ref, &recipient, &m.Created, &m.Lang)
	if err != nil {
		return m, err
	}
	if now-m.Created >= 86400 {
		return m, discard
	}
	if mid != "" {
		var target string
		var published, active bool
		err = tx.QueryRow("SELECT name,target,published,active FROM monitor JOIN scope ON monitor_id=id WHERE space_id=? AND id=?", m.Space, mid).Scan(&m.Monitor, &target, &published, &active)
		if err != nil {
			return m, err
		}
		if recipient == "" {
			m.Host = target
			if !active {
				return m, discard
			}
		} else if !published {
			return m, discard
		}
		if m.Kind != "test" {
			quiet, err := muted(tx, m.Space, mid, now)
			if err != nil {
				return m, err
			}
			if quiet {
				return m, discard
			}
		}
	}
	if recipient != "" {
		m.Design, err = loadDesign(tx, m.Space)
		if err != nil {
			return m, err
		}
		if m.Design != nil {
			if err = tx.QueryRow("SELECT public_title FROM space WHERE id=?", m.Space).Scan(&m.Workspace); err != nil {
				return m, err
			}
			m.Monitor = m.Design.label(mid, m.Monitor)
		}
		var raw string
		var confirmed, requested int64
		err = tx.QueryRow("SELECT email,prefs,confirmed,requested FROM subscriber WHERE id=? AND space_id=?", recipient, m.Space).Scan(&m.Destination, &raw, &confirmed, &requested)
		if err != nil {
			return m, err
		}
		var p Preferences
		if err = json.Unmarshal([]byte(raw), &p); err != nil {
			return m, err
		}
		m.Lang = p.Lang
		if m.Kind == "confirm" {
			if confirmed != 0 || now >= requested+86400 {
				return m, discard
			}
			m.Token = s.token(m.Space, recipient, "confirm")
		} else {
			if confirmed == 0 {
				return m, discard
			}
			m.Token = s.token(m.Space, recipient, "manage")
		}
		switch m.Kind {
		case "down", "up":
			if !p.Updates || !slices.Contains(p.IDs, mid) {
				return m, discard
			}
		case "maint", "confirm":
			ids := p.IDs
			if m.Kind == "maint" {
				if !p.Maint {
					return m, discard
				}
				var spec string
				var w Slot
				if err = tx.QueryRow("SELECT spec FROM maintenance WHERE space_id=? AND id=? AND ends>?", m.Space, ref, now).Scan(&spec); err != nil {
					return m, err
				}
				if err = json.Unmarshal([]byte(spec), &w); err != nil {
					return m, err
				}
				if !w.Announce {
					return m, discard
				}
				ids = w.IDs
				m.Detail = windowDetail(w)
			}
			var names []string
			for _, id := range ids {
				var name string
				if slices.Contains(p.IDs, id) && tx.QueryRow("SELECT name FROM monitor JOIN scope ON monitor_id=id WHERE space_id=? AND id=? AND published=1", m.Space, id).Scan(&name) == nil {
					names = append(names, m.Design.label(id, name))
				}
			}
			if len(names) == 0 {
				return m, discard
			}
			m.Monitor = strings.Join(names, " · ")
		}
		return m, nil
	}
	if m.Kind == "invite" {
		err = tx.QueryRow("SELECT email FROM reader WHERE space_id=? AND id=? AND subject IS NULL AND expires>?", m.Space, ref, now).Scan(&m.Destination)
		return m, err
	}
	err = tx.QueryRow(`SELECT c.destination,json_extract(r.spec,'$.name') FROM channel c JOIN alert_rule r ON c.space_id=r.space_id
 WHERE c.space_id=? AND c.kind=? AND c.destination!='' AND r.id=? AND json_extract(r.spec,'$.on')`, m.Space, m.Channel, ref).Scan(&m.Destination, &m.Rule)
	return m, err
}
func windowDetail(w Slot) string {
	return fmt.Sprintf("%s UTC · %d min", strings.Replace(w.Start, "T", " ", 1), w.Mins)
}

type Sender func(context.Context, Message) error

func (s *Store) EnableMail(enabled bool) { s.mail = enabled }

// A single dispatcher owns the queue. No SQL transaction spans network I/O.
// A crash after remote acceptance may result in a duplicate delivery.
func (s *Store) dispatch(ctx context.Context, now int64, send Sender) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var seq int64
	var attempts int
	// A delayed opening must precede its recovery, even after a restart.
	// Order subscriber events per monitor and team events per rule/channel.
	// An unrelated recipient or a confirmation can still go out immediately.
	err = tx.QueryRow(`SELECT d.seq,d.attempts FROM delivery d
 WHERE d.state='queued' AND d.due<=? AND (
   d.kind NOT IN ('down','slow','up') OR NOT EXISTS (
    SELECT 1 FROM delivery prev WHERE prev.state='queued' AND prev.kind IN ('down','slow','up')
    AND prev.space_id=d.space_id AND prev.monitor=d.monitor AND prev.channel=d.channel
    AND prev.recipient=d.recipient AND prev.seq<d.seq AND (d.recipient!='' OR prev.ref=d.ref)))
 ORDER BY d.due,d.seq LIMIT 1`, now).Scan(&seq, &attempts)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	m, err := s.prepare(tx, seq, now)
	if errors.Is(err, discard) || errors.Is(err, sql.ErrNoRows) {
		if _, err = tx.Exec("DELETE FROM delivery WHERE seq=?", seq); err != nil {
			return false, err
		}
		return true, tx.Commit()
	}
	if err != nil {
		return false, err
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	state := "sent"
	due := now
	if err = ctx.Err(); err != nil {
		return false, err
	}
	if err = send(ctx, m); err != nil {
		// Shutdown is not a delivery attempt. Keep the current due time and
		// retry count if no acknowledgement was received.
		if ctx.Err() != nil {
			return true, ctx.Err()
		}
		state = "failed"
		if attempts < 3 {
			state = "queued"
			due += []int64{30, 120, 600}[attempts]
		}
	}
	_, err = s.db.Exec("UPDATE delivery SET state=?,attempts=attempts+1,due=? WHERE seq=?", state, due, seq)
	return true, err
}
func (s *Store) Run(ctx context.Context, send Sender) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	clean := int64(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		now := time.Now().Unix()
		if now >= clean {
			if _, err := s.db.Exec(`DELETE FROM subscriber WHERE confirmed=0 AND requested<=unixepoch()-86400;
 DELETE FROM maintenance WHERE ends<unixepoch()-86400;
 DELETE FROM delivery WHERE created<unixepoch()-2592000;`); err != nil {
				log.Print("[ALERTS] cleanup failed")
			}
			clean = now + 3600
		}
		if err := s.processSamples(); err != nil {
			log.Print("[ALERTS] evaluation failed")
		}
		for i := 0; i < 32 && ctx.Err() == nil; i++ {
			more, err := s.dispatch(ctx, time.Now().Unix(), send)
			if err != nil && ctx.Err() == nil {
				log.Print("[ALERTS] dispatch failed")
			}
			if !more || err != nil || time.Now().Unix() > now {
				break
			}
		}
	}
}
