package spaces

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

type alertFixture struct {
	*Store
	t                   *testing.T
	id, public, private string
	rev                 int
	now                 int64
}

func newAlerts(t *testing.T) *alertFixture {
	s := store(t)
	s.EnableMail(true)
	id, err := s.Create(owner, "<Studio>", false)
	must(t, err)
	f := &alertFixture{Store: s, t: t, id: id, now: time.Now().Unix()}
	for _, name := range []string{"API", "Confidential"} {
		f.save("monitor", Change{Name: name, Target: "https://example.org/private", Interval: 60})
	}
	b := f.board()
	f.public = b.Monitors[0].ID
	f.private = b.Monitors[1].ID
	f.save("page", Change{Selected: []string{f.public}, Name: "Page", Audience: "public", Confirm: true})
	return f
}
func (f *alertFixture) save(action string, c Change) {
	f.t.Helper()
	c.Revision = f.rev
	must(f.t, f.Change(owner, f.id, action, c))
	f.rev++
}
func (f *alertFixture) board() *Board {
	f.t.Helper()
	b, err := f.Snapshot(owner, f.id, "owner", 1)
	must(f.t, err)
	return b
}
func (f *alertFixture) drain(want ...string) []Message {
	f.t.Helper()
	var got []Message
	for {
		more, err := f.dispatch(f.t.Context(), f.now, func(ctx context.Context, m Message) error {
			got = append(got, m)
			letter, e := Render(m, "https://status.example")
			must(f.t, e)
			if strings.Contains(letter.Body, "<Studio>") || strings.Contains(letter.Body, "ZgotmplZ") || letter.Subject == "" {
				f.t.Fatal("bad mail")
			}
			return nil
		})
		must(f.t, err)
		if !more {
			break
		}
	}
	if len(got) != len(want) {
		f.t.Fatalf("got %d messages, want %v", len(got), want)
	}
	for i, k := range want {
		if got[i].Kind != k {
			f.t.Fatalf("got %s, want %s", got[i].Kind, k)
		}
	}
	return got
}
func (f *alertFixture) rule() Rule {
	return Rule{ID: "rule001", Name: "Main", IDs: []string{f.public}, On: true, Type: "down", Count: 2, Back: 2, MS: 500, Repeat: 15, Recover: true, Channels: []string{"email"}}
}
func (f *alertFixture) sample(ok bool, ms int) {
	f.t.Helper()
	must(f.t, database.RecordCheck(f.db, f.public, f.now, ok, ms, 200, ""))
	must(f.t, f.processSamples())
	f.now += 30
}
func (f *alertFixture) slot() Slot {
	return Slot{ID: "maint01", Name: "Confidential", Start: time.Unix(f.now, 0).UTC().Format("2006-01-02T15:04"), Mins: 60, IDs: []string{f.public, f.private}, Announce: true}
}

func TestRuleSamplesRepeatRecoveryAndPause(t *testing.T) {
	f := newAlerts(t)
	r := f.rule()
	f.sample(false, 0)
	f.save("rule", Change{Rule: &r})
	f.sample(false, 0)
	f.drain()
	f.sample(false, 0)
	got := f.drain("down")
	if got[0].Destination != owner.Email || got[0].Host == "" {
		t.Fatal("missing owner information")
	}
	f.sample(false, 0)
	f.drain()
	f.now += 900
	f.sample(false, 0)
	f.drain("down")
	f.sample(true, 50)
	f.sample(false, 0)
	f.sample(true, 50)
	f.drain()
	f.sample(true, 55)
	f.drain("up")
	r.Type = "slow"
	f.save("rule", Change{Rule: &r})
	f.sample(true, 600)
	f.sample(false, 0)
	f.sample(true, 700)
	f.drain()
	f.sample(true, 701)
	f.drain("slow")
	f.sample(false, 0)
	f.sample(true, 10)
	f.drain()
	f.sample(true, 10)
	f.drain("up")
	w := f.slot()
	f.save("maintenance", Change{Slot: &w})
	f.sample(true, 600)
	f.sample(true, 710)
	f.drain()
	f.save("maintenance-delete", Change{ID: w.ID})
	f.sample(true, 600)
	f.drain()
	f.save("pause", Change{ID: f.public})
	f.sample(true, 600)
	f.drain()
	f.save("resume", Change{ID: f.public})
	f.sample(true, 600)
	f.drain()
	f.save("rule-delete", Change{ID: r.ID})
	f.sample(true, 600)
	f.drain()
	if len(f.board().Settings.Alerts.Rules) > 0 {
		t.Fatal("rule not deleted")
	}
}

func TestChannelIsolationAndRetries(t *testing.T) {
	f := newAlerts(t)
	send := func(name, val string, on bool) Change {
		return Change{ID: name, Revision: f.rev, Channel: &Channel{Value: val, On: on, Lang: "de"}}
	}
	for k, v := range map[string]string{"telegram": "bad", "discord": "https://example.org", "webhook": "http://localhost", "other": "x", "email": reader.Email} {
		expect(t, f.Change(owner, f.id, "channel", send(k, v, true)), ErrInput)
	}
	for k, v := range map[string]string{"telegram": "12345:REDACTED_ABCDEFGHIJK/123", "discord": "https://discord.com/api/webhooks/456/REDACTED", "webhook": "https://example.org/REDACTED", "email": owner.Email} {
		f.save("channel", send(k, v, true))
	}
	r := f.rule()
	r.Channels = channelKinds
	expect(t, f.Change(foreign, f.id, "rule", Change{Rule: &r}), ErrDenied)
	for _, ids := range [][]string{nil, {f.public, f.public}, {"unknown"}} {
		bad := r
		bad.IDs = ids
		expect(t, f.Change(owner, f.id, "rule", Change{Rule: &bad, Revision: f.rev}), ErrInput)
	}
	bad := r
	bad.Channels = []string{"other"}
	expect(t, f.Change(owner, f.id, "rule", Change{Rule: &bad, Revision: f.rev}), ErrInput)
	f.save("rule", Change{Rule: &r})
	test := Change{ID: r.ID, Target: f.public}
	f.save("test", test)
	for _, m := range f.drain("test", "test", "test", "test") {
		if m.Lang != "de" {
			t.Fatal("channel language lost")
		}
	}
	b := f.board()
	if strings.Contains(serialize(b), "REDACTED") || len(b.Settings.Alerts.Logs) != 4 {
		t.Fatal("unmasked destination or missing history")
	}
	for _, channel := range []string{"discord", "telegram", "webhook"} {
		f.save("channel", send(channel, "", false))
	}
	f.save("test", test)
	for i := 0; i < 4; i++ {
		more, err := f.dispatch(t.Context(), f.now, func(context.Context, Message) error { return errors.New("temporary") })
		must(t, err)
		if !more {
			t.Fatal("missing retry")
		}
		f.drain()
		f.now += 700
	}
	if f.board().Settings.Alerts.Logs[0].State != "failed" {
		t.Fatal("failed delivery was marked sent")
	}
	f.save("test", test)
	f.save("channel", send("email", "", false))
	f.drain()
	test.Revision = f.rev
	expect(t, f.Change(owner, f.id, "test", test), ErrInput)
}

func TestSubscriberLifecycleAndPrivacy(t *testing.T) {
	f := newAlerts(t)
	signup := Subscription{Preferences: Preferences{Email: "subscriber@example.org", Lang: "fr", IDs: []string{f.public}, Updates: true, Maint: true}}
	sub := func(action string, c Subscription, want error) *Subscription {
		t.Helper()
		out, err := f.Subscription(f.id, action, c)
		expect(t, err, want)
		return out
	}
	bad := signup
	bad.IDs = []string{f.private}
	sub("subscribe", bad, ErrInput)
	bad = signup
	bad.Email = "bad"
	sub("subscribe", bad, ErrInput)
	sub("subscribe", signup, nil)
	sub("subscribe", signup, nil)
	f.save("incident", Change{ID: f.public, Name: "A"})
	f.save("resolve", Change{ID: f.public})
	msg := f.drain("confirm")[0]
	if msg.Lang != "fr" || msg.Token == "" || msg.Host != "" {
		t.Fatal("wrong confirmation")
	}
	c := Subscription{Token: msg.Token}
	sub("manage", c, ErrDenied)
	_, err := f.Subscription("other", "confirm", c)
	expect(t, err, ErrDenied)
	current := *sub("confirm", c, nil)
	sub("confirm", c, ErrDenied)
	sub("manage", current, nil)
	if current.Email != signup.Email || len(current.IDs) != 1 || current.Token == c.Token {
		t.Fatal("incorrect preferences")
	}
	issue := func(id string) { f.save("incident", Change{ID: id, Name: "X"}); f.save("resolve", Change{ID: id}) }
	issue(f.private)
	f.drain()
	issue(f.public)
	f.save("page", Change{Name: "Retitled", Selected: []string{f.public}, Audience: "public"})
	for _, m := range f.drain("down", "up") {
		if m.Monitor != "API" || m.Host != "" || m.Token != current.Token {
			t.Fatal("wrong public mail")
		}
	}
	current.Updates = false
	current.Lang = "de"
	sub("save", current, nil)
	issue(f.public)
	f.drain()
	_, err = f.db.Exec("UPDATE subscriber SET requested=requested-500")
	must(t, err)
	sub("subscribe", signup, nil)
	if f.drain("manage")[0].Lang != "de" {
		t.Fatal("anonymous request overwrote preferences")
	}
	// The start is rounded down to a minute. Use the time of the
	// maintenance action, not the earlier subscription request.
	f.now = time.Now().Unix()
	w := f.slot()
	f.save("maintenance", Change{Slot: &w})
	m := f.drain("maint")[0]
	if m.Monitor != "API" || m.Detail == "" || m.Lang != "de" {
		t.Fatal("maintenance leaked")
	}
	public, err := f.Snapshot(User{}, f.id, "public", 1)
	must(t, err)
	if len(public.Windows) != 1 || strings.Contains(serialize(public), "Confidential") || strings.Contains(serialize(public), f.private) || strings.Contains(serialize(public), signup.Email) {
		t.Fatal("private data leaked")
	}
	current.Updates = true
	sub("save", current, nil)
	issue(f.public)
	f.drain()
	f.save("maintenance-delete", Change{ID: w.ID})
	issue(f.public)
	current.Updates = false
	sub("save", current, nil)
	f.drain()
	current.Updates = true
	sub("save", current, nil)
	issue(f.public)
	f.save("page", Change{Name: "Page", Audience: "public", Selected: []string{}})
	f.drain()
	if len(sub("manage", current, nil).IDs) != 0 {
		t.Fatal("removed monitor visible")
	}
	sub("cancel", current, nil)
	sub("manage", current, ErrDenied)
}
func TestMailGalleryAndInvite(t *testing.T) {
	f := newAlerts(t)
	r := f.rule()
	f.save("rule", Change{Rule: &r})
	f.save("test", Change{ID: r.ID, Target: f.public})
	w := f.slot()
	f.save("maintenance", Change{Slot: &w})
	f.save("invite", Change{Email: reader.Email})
	f.drain("test", "invite")
	b := f.board()
	for _, lang := range []string{"es", "en", "fr", "de"} {
		for _, kind := range []string{"down", "up", "maint", "confirm", "test", "invite", "internal", "back", "slow"} {
			letter, err := b.Preview(kind, "", lang)
			must(t, err)
			if !strings.Contains(letter.Body, "lang=\""+lang+"\"") || strings.Contains(letter.Body, "<no value>") || strings.Contains(letter.Body, "Confidential") {
				t.Fatal(kind, lang)
			}
		}
	}
	_, err := b.Preview("test", b.Settings.Alerts.Logs[0].Key, "de")
	must(t, err)
	_, err = b.Preview("unknown", "", "en")
	expect(t, err, ErrInput)
	_, err = b.Preview("test", "", "xx")
	expect(t, err, ErrInput)
}

func TestSubscriberExpiryAndWorker(t *testing.T) {
	f := newAlerts(t)
	input := Subscription{Preferences: Preferences{Email: "one@test.example", IDs: []string{f.public}, Lang: "en", Updates: true}}
	_, err := f.Subscription(f.id, "subscribe", input)
	must(t, err)
	token := f.drain("confirm")[0].Token
	_, err = f.db.Exec("UPDATE subscriber SET requested=requested-86401")
	must(t, err)
	_, err = f.Subscription(f.id, "confirm", Subscription{Token: token})
	expect(t, err, ErrDenied)
	_, err = f.Subscription(f.id, "subscribe", input)
	must(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	var sent bool
	f.Run(ctx, func(_ context.Context, m Message) error {
		sent = m.Token != "" && m.Token != token
		cancel()
		return nil
	})
	if !sent {
		t.Fatal("expired confirmation reused")
	}
}
func TestRestartRetainsStreakAndHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alerts.db")
	s, err := Open(path)
	must(t, err)
	s.EnableMail(true)
	id, err := s.Create(owner, "Test", false)
	must(t, err)
	f := &alertFixture{Store: s, t: t, id: id, now: time.Now().Unix()}
	f.save("monitor", Change{Name: "Web", Target: "https://example.org", Interval: 60})
	f.public = f.board().Monitors[0].ID
	r := f.rule()
	f.save("rule", Change{Rule: &r})
	f.sample(false, 0)
	must(t, s.Close())
	f.Store, err = Open(path)
	must(t, err)
	defer f.Close()
	f.EnableMail(true)
	f.sample(false, 0)
	f.drain("down")
	var n int
	must(t, f.db.QueryRow("SELECT count(*) FROM check_").Scan(&n))
	if n != 2 {
		t.Fatal("history changed")
	}
}
