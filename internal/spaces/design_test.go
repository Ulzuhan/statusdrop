package spaces

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"strings"
	"testing"
)

func logoOf(t *testing.T, size int) string {
	var dst bytes.Buffer
	must(t, png.Encode(&dst, image.NewRGBA(image.Rect(0, 0, size, size))))
	return pngPrefix + base64.StdEncoding.EncodeToString(dst.Bytes())
}
func (f *alertFixture) design() Change {
	return Change{ID: "confirm", Lang: "fr", Name: "Outside", Revision: f.rev, Selected: []string{f.public}, Design: &Design{
		Slug: "my-studio", Accent: "#813FAD", Theme: "auto", Cover: "mountains", Banner: true, Percent: true, Updates: true, History: true, Days: 7, Logo: logoOf(f.t, 8),
		Groups: []Group{{"Visible", []PageItem{{f.public, "Public service"}}}, {"Secret group", []PageItem{{f.private, "Backend"}}}},
	}}
}

func TestDesignProjectionAndMail(t *testing.T) {
	f := newAlerts(t)
	f.sample(true, 50)
	c := f.design()
	for _, l := range []string{"es", "en", "fr", "de"} {
		c.Lang = l
		p, e := f.DesignPreview(owner, f.id, c)
		must(t, e)
		for _, fragment := range []string{pngPrefix, "Outside", "Public service", c.Design.Accent, `lang="` + l + `"`} {
			if !strings.Contains(p.Body, fragment) {
				t.Fatal(fragment)
			}
		}
	}
	if f.board().Design != nil {
		t.Fatal("preview wrote to database")
	}
	f.save("design", c)
	f.save("incident", Change{ID: f.public, Name: "API is failing"})
	f.save("resolve", Change{ID: f.public})
	for _, id := range []string{f.id, c.Design.Slug} {
		b, e := f.Snapshot(User{}, id, "public", 0)
		must(t, e)
		raw, _ := json.Marshal(b)
		for _, blocked := range []string{"API", "Studio", "Secret group", "Backend", f.private, "example.org", "target", "settings"} {
			if strings.Contains(string(raw), blocked) {
				t.Fatal(blocked)
			}
		}
		if b.ID != f.id || b.Days != 7 || len(b.Design.Groups) != 1 || b.PublicPath() != "/s/my-studio" || b.Monitors[0].Up != 1 || len(b.Monitors[0].Issues) != 1 || !b.Subscriptions {
			t.Fatal("bad public projection")
		}
	}
	b := f.board()
	if len(b.Design.Groups) != 2 || b.Monitors[0].Name != "API" {
		t.Fatal("owner data changed")
	}
	team, e := f.Snapshot(owner, f.id, "team", 1)
	must(t, e)
	if team.Design != nil || team.PublicPath() != "/s/"+f.id {
		t.Fatal("private page inherited public design")
	}
	preview, e := b.Preview("down", "", "fr")
	must(t, e)
	if !strings.Contains(preview.Body, "Public service") {
		t.Fatal("preview has internal label")
	}
	input := Subscription{Preferences: Preferences{Lang: "en", Email: "client@example.org", IDs: []string{f.public}, Updates: true}}
	_, e = f.Subscription(f.id, "subscribe", input)
	must(t, e)
	m := f.drain("confirm")[0]
	letter, e := Render(m, "https://status.example")
	must(t, e)
	if m.Monitor != "Public service" || m.Workspace != "Outside" || !strings.Contains(letter.Body, "cid:statusdrop-logo") || letter.LogoBase64 == "" {
		t.Fatal("missing contact branding")
	}
	confirmed, e := f.Subscription(f.id, "confirm", Subscription{Token: m.Token})
	must(t, e)
	c.Design.Slug = "renamed"
	c.Design.Updates = false
	c.Design.History = false
	c.Design.Logo = ""
	f.save("design", c)
	if _, e = f.Subscription(f.id, "subscribe", input); e != ErrDenied {
		t.Fatal(e)
	}
	if _, e = f.Snapshot(User{}, "my-studio", "public", 30); e != ErrDenied {
		t.Fatal(e)
	}
	reader, e := f.Snapshot(User{}, "renamed", "public", 30)
	must(t, e)
	if len(reader.Monitors[0].Issues) != 0 || reader.Subscriptions || len(f.board().Monitors[0].Issues) != 1 {
		t.Fatal("history policy")
	}
	_, e = f.Subscription(f.id, "cancel", Subscription{Token: confirmed.Token})
	must(t, e)
}
func TestDesignValidation(t *testing.T) {
	f := newAlerts(t)
	for _, s := range []string{"", "a", "UPPER", "s/3", "alpha--beta", f.id, strings.Repeat("x", 49)} {
		if ValidSlug(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"data:image/svg+xml;base64,xx", pngPrefix + "?", pngPrefix + "YWJj", logoOf(t, 241)} {
		if _, err := normalizeLogo(s); err != ErrInput {
			t.Fatal(err)
		}
	}
	c := f.design()
	other := User{ID: "someone"}
	if e := f.Change(other, f.id, "design", c); e != ErrDenied {
		t.Fatal(e)
	}
	if _, e := f.DesignPreview(other, f.id, c); e != ErrDenied {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		change func(*Change)
		want   error
	}{
		{func(c *Change) { c.Revision++ }, ErrConflict},
		{func(c *Change) { c.Name = "" }, ErrInput},
		{func(c *Change) { c.Design = nil }, ErrInput},
		{func(c *Change) { c.Design.Days = 3 }, ErrInput},
		{func(c *Change) { c.Design.Accent = "red;" }, ErrInput},
		{func(c *Change) { c.Design.Slug = f.id }, ErrSlug},
		{func(c *Change) { c.Design.Logo = "bad" }, ErrInput},
		{func(c *Change) { c.Design.Groups[0].Name = "\n" }, ErrInput},
		{func(c *Change) { c.Design.Groups[0].Items[0].ID = "wrong" }, ErrDenied},
		{func(c *Change) { c.Design.Groups[1].Items[0].ID = f.public }, ErrInput},
		{func(c *Change) { c.Selected = []string{"invalid"} }, ErrDenied},
	} {
		v := f.design()
		tc.change(&v)
		if e := f.Change(owner, f.id, "design", v); e != tc.want {
			t.Fatalf("got %v want %v", e, tc.want)
		}
		if _, e := f.DesignPreview(owner, f.id, v); e != tc.want {
			t.Fatalf("preview %v want %v", e, tc.want)
		}
	}
	c.Selected = []string{f.private}
	if e := f.Change(owner, f.id, "design", c); e != ErrPublish {
		t.Fatal(e)
	}
	if f.board().Design != nil {
		t.Fatal("commit on failed publish")
	}
	f.save("design", f.design())
	id, e := f.Create(other, "Other", false)
	must(t, e)
	c.Revision = 0
	c.Selected = nil
	c.Design.Groups = []Group{{Name: "Example"}}
	if e = f.Change(other, id, "design", c); e != ErrSlug {
		t.Fatal(e)
	}
	c.Design.Slug = ""
	must(t, f.Change(other, id, "design", c))
}
