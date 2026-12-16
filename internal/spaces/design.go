package spaces

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/png"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// The ACL remains in scope. Group membership and appearance never confer access.
// Existing spaces without a design keep their original reader and UUID links.
const designSchema = `
CREATE TABLE IF NOT EXISTS page_design (
 space_id TEXT PRIMARY KEY REFERENCES space(id) ON DELETE CASCADE,
 slug TEXT UNIQUE,
 spec TEXT NOT NULL
);
`

type Design struct {
	Slug    string  `json:"slug"`
	Accent  string  `json:"accent"`
	Theme   string  `json:"theme"`
	Cover   string  `json:"cover"`
	Banner  bool    `json:"banner"`
	Days    int     `json:"days"`
	Percent bool    `json:"percent"`
	History bool    `json:"history"`
	Updates bool    `json:"updates"`
	Logo    string  `json:"logo,omitempty"`
	Groups  []Group `json:"groups"`
}
type Group struct {
	Name  string     `json:"name"`
	Items []PageItem `json:"items"`
}
type PageItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var ErrSlug = errors.New("slug")
var slugRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var hexColor = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)

func ValidSlug(v string) bool {
	return len(v) >= 3 && len(v) <= 48 && slugRE.MatchString(v) && uuid.Validate(v) != nil
}

const pngPrefix = "data:image/png;base64,"

func normalizeLogo(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	if len(raw) > 330000 || !strings.HasPrefix(raw, pngPrefix) {
		return "", ErrInput
	}
	data, err := base64.StdEncoding.DecodeString(raw[len(pngPrefix):])
	if err != nil {
		return "", ErrInput
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 240 || cfg.Height > 240 {
		return "", ErrInput
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", ErrInput
	}
	var b bytes.Buffer
	if err = png.Encode(&b, im); err != nil || b.Len() > 245000 {
		return "", ErrInput
	}
	return pngPrefix + base64.StdEncoding.EncodeToString(b.Bytes()), nil
}

func (d *Design) validate(tx *sql.Tx, id string) error {
	if d == nil || !hexColor.MatchString(d.Accent) || !slices.Contains([]string{"dark", "light", "auto"}, d.Theme) ||
		!slices.Contains([]string{"mountains", "shore", "orbit"}, d.Cover) || !slices.Contains([]int{7, 30, 90}, d.Days) || len(d.Groups) < 1 || len(d.Groups) > 6 {
		return ErrInput
	}
	if d.Slug != "" && !ValidSlug(d.Slug) {
		return ErrSlug
	}
	logo, err := normalizeLogo(d.Logo)
	if err != nil {
		return err
	}
	d.Logo = logo
	seen := map[string]bool{}
	for i := range d.Groups {
		g := &d.Groups[i]
		g.Name = strings.TrimSpace(g.Name)
		if !valid(g.Name, 48) {
			return ErrInput
		}
		for j := range g.Items {
			item := &g.Items[j]
			item.Name = strings.TrimSpace(item.Name)
			if len(seen) >= 20 || seen[item.ID] || item.Name != "" && !valid(item.Name, 64) {
				return ErrInput
			}
			var own bool
			if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM scope WHERE space_id=? AND monitor_id=?)", id, item.ID).Scan(&own); err != nil {
				return err
			}
			if !own {
				return ErrDenied
			}
			seen[item.ID] = true
		}
	}
	return nil
}

func saveDesign(tx *sql.Tx, id string, c Change) error {
	d := c.Design
	if err := d.validate(tx, id); err != nil {
		return err
	}
	if d.Slug != "" {
		var taken bool
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM page_design WHERE slug=? AND space_id<>?)", d.Slug, id).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return ErrSlug
		}
	}
	c.Audience = "public"
	if err := savePage(tx, id, c); err != nil {
		return err
	}
	_, err := tx.Exec(`INSERT INTO page_design(space_id,slug,spec) VALUES(?,NULLIF(?,''),?)
 ON CONFLICT(space_id) DO UPDATE SET slug=excluded.slug,spec=excluded.spec`, id, d.Slug, serialize(d))
	return err
}

func loadDesign(tx *sql.Tx, id string) (*Design, error) {
	var spec string
	err := tx.QueryRow("SELECT spec FROM page_design WHERE space_id=?", id).Scan(&spec)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var d Design
	if err = json.Unmarshal([]byte(spec), &d); err != nil {
		return nil, err
	}
	return &d, nil
}

func (d *Design) label(id, name string) string {
	if d != nil {
		for _, g := range d.Groups {
			for _, v := range g.Items {
				if v.ID == id && v.Name != "" {
					return v.Name
				}
			}
		}
	}
	return name
}
func (b *Board) PublicPath() string {
	if b.Design != nil && b.Design.Slug != "" {
		return "/s/" + b.Design.Slug
	}
	return "/s/" + b.ID
}

// Project only the rows already selected by the public ACL. Empty groups can
// reveal internal projects. Newly published monitors may not have a group yet.
func (b *Board) projectPublic() {
	d := b.Design
	if d == nil {
		return
	}
	b.Name = b.Title
	b.Subscriptions = b.Subscriptions && d.Updates
	visible := map[string]bool{}
	for i := range b.Monitors {
		m := &b.Monitors[i]
		visible[m.ID] = true
		label := d.label(m.ID, m.Name)
		keep := m.Issues[:0]
		for _, v := range m.Issues {
			if !d.History && v.Closed != 0 {
				continue
			}
			if v.Title == m.Name+" is failing" {
				v.Title = label + " is failing"
			}
			keep = append(keep, v)
		}
		m.Issues = keep
		m.Name = label
	}
	groups := []Group{}
	for _, g := range d.Groups {
		out := Group{Name: g.Name}
		for _, i := range g.Items {
			if visible[i.ID] {
				out.Items = append(out.Items, i)
			}
		}
		if len(out.Items) > 0 {
			groups = append(groups, out)
		}
	}
	d.Groups = groups
}

// DesignPreview uses the production template but never persists or queues a message.
func (s *Store) DesignPreview(u User, id string, c Change) (Letter, error) {
	if !slices.Contains([]string{"confirm", "down", "up"}, c.ID) || !valid(strings.TrimSpace(c.Name), 64) || len(c.Selected) > 20 {
		return Letter{}, ErrInput
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Letter{}, err
	}
	defer tx.Rollback()
	var rev int
	if u.ID == "" || tx.QueryRow("SELECT revision FROM space WHERE id=? AND owner=?", id, u.ID).Scan(&rev) != nil {
		return Letter{}, ErrDenied
	}
	if rev != c.Revision {
		return Letter{}, ErrConflict
	}
	if err = c.Design.validate(tx, id); err != nil {
		return Letter{}, err
	}
	b := Board{ID: id, Design: c.Design, Now: time.Now().Unix(), Settings: &Settings{Public: c.Selected, PublicTitle: c.Name, Alerts: &Alerts{}}}
	for _, mid := range c.Selected {
		var name string
		if err = tx.QueryRow("SELECT name FROM monitor JOIN scope ON monitor_id=id WHERE space_id=? AND id=?", id, mid).Scan(&name); err != nil {
			return Letter{}, ErrDenied
		}
		b.Monitors = append(b.Monitors, Service{ID: mid, Name: name})
	}
	return b.Preview(c.ID, "", c.Lang)
}
