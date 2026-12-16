package spaces

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Preferences struct {
	Email   string   `json:"email,omitempty"`
	Lang    string   `json:"lang"`
	IDs     []string `json:"ids"`
	Updates bool     `json:"updates"`
	Maint   bool     `json:"maint"`
}
type Subscription struct {
	Preferences
	Token string `json:"token,omitempty"`
}

// The identifier alone never authorizes a request. Confirmations and preference
// links have separate purposes, and deleting the subscription invalidates both.
func (s *Store) token(space, id, purpose string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(space + "\x00" + id + "\x00" + purpose))
	return id + "." + hex.EncodeToString(mac.Sum(nil))
}

func (s *Store) Subscription(space, action string, c Subscription) (*Subscription, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	if action == "subscribe" || action == "save" {
		if !s.mail || !language(c.Lang) || !c.Updates && !c.Maint || !idsValid(tx, space, c.IDs, true) {
			return nil, ErrInput
		}
	}
	if action == "subscribe" {
		d, err := loadDesign(tx, space)
		if err != nil {
			return nil, err
		}
		if d != nil && !d.Updates {
			return nil, ErrDenied
		}
		email := strings.ToLower(strings.TrimSpace(c.Email))
		parsed, err := mail.ParseAddress(email)
		if err != nil || parsed.Address != email || !valid(email, 254) {
			return nil, ErrInput
		}
		c.Email = ""
		if err = requestConfirmation(tx, space, email, c.Preferences, now); err != nil {
			return nil, err
		}
		return nil, tx.Commit()
	}
	id, _, ok := strings.Cut(c.Token, ".")
	purpose := "manage"
	if action == "confirm" {
		purpose = "confirm"
	}
	if !ok || len(id) != 36 || !hmac.Equal([]byte(s.token(space, id, purpose)), []byte(c.Token)) {
		return nil, ErrDenied
	}
	var prefs, email string
	var requested, confirmed int64
	if err = tx.QueryRow("SELECT email,prefs,requested,confirmed FROM subscriber WHERE id=? AND space_id=?", id, space).Scan(&email, &prefs, &requested, &confirmed); err != nil {
		return nil, ErrDenied
	}
	if action == "confirm" {
		if confirmed != 0 || requested+86400 <= now {
			return nil, ErrDenied
		}
		if _, err = tx.Exec("UPDATE subscriber SET confirmed=? WHERE id=?", now, id); err != nil {
			return nil, err
		}
	} else if confirmed == 0 {
		return nil, ErrDenied
	}
	switch action {
	case "confirm", "manage":
	case "save":
		c.Email = ""
		prefs = serialize(c.Preferences)
		if _, err = tx.Exec("UPDATE subscriber SET prefs=? WHERE id=?", prefs, id); err != nil {
			return nil, err
		}
	case "cancel":
		if _, err = tx.Exec("DELETE FROM subscriber WHERE id=?", id); err != nil {
			return nil, err
		}
		return nil, tx.Commit()
	default:
		return nil, ErrInput
	}
	result := &Subscription{Token: s.token(space, id, "manage")}
	if err = json.Unmarshal([]byte(prefs), &result.Preferences); err != nil {
		return nil, err
	}
	result.Email = email
	ids := result.IDs
	result.IDs = []string{}
	for _, mid := range ids {
		if idsValid(tx, space, []string{mid}, true) {
			result.IDs = append(result.IDs, mid)
		}
	}
	return result, tx.Commit()
}

// Anonymous requests cannot alter an existing selection. A returning subscriber
// receives their management link. The HTTP response is the same in every case.
func requestConfirmation(tx *sql.Tx, space, email string, p Preferences, now int64) error {
	var n int
	if err := tx.QueryRow("SELECT COUNT(*) FROM subscriber WHERE space_id=? AND (requested>? OR confirmed>0)", space, now-86400).Scan(&n); err != nil {
		return err
	}
	var id string
	var requested, confirmed int64
	err := tx.QueryRow("SELECT id,requested,confirmed FROM subscriber WHERE space_id=? AND email=?", space, email).Scan(&id, &requested, &confirmed)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if requested > now-300 {
		return nil
	}
	var recent int
	if err = tx.QueryRow("SELECT count(*) FROM subscriber WHERE email=? AND requested>?", email, now-3600).Scan(&recent); err != nil {
		return err
	}
	if recent >= 5 {
		return nil
	}
	kind := "confirm"
	if confirmed > 0 {
		kind = "manage"
		_, err = tx.Exec("UPDATE subscriber SET requested=? WHERE id=?", now, id)
	} else if id != "" && requested > now-86400 {
		// A resend does not change the selection or extend link validity.
		var last int64
		if err = tx.QueryRow("SELECT coalesce(max(created),0) FROM delivery WHERE recipient=? AND kind='confirm'", id).Scan(&last); err != nil {
			return err
		}
		if last > now-900 {
			return nil
		}
	} else {
		if n >= 1000 {
			return nil
		}
		if id != "" {
			if _, err = tx.Exec("DELETE FROM subscriber WHERE id=?", id); err != nil {
				return err
			}
		}
		id = uuid.NewString()
		_, err = tx.Exec("INSERT INTO subscriber(id,space_id,email,prefs,requested) VALUES(?,?,?,?,?)", id, space, email, serialize(p), now)
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO delivery(space_id,kind,recipient,created) VALUES(?,?,?,?)", space, kind, id, now)
	return err
}
