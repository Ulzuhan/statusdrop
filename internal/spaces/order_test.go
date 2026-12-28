package spaces

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestSubscriberRetryOrderAcrossRestart(t *testing.T) {
	f := newAlerts(t)
	var path string
	must(t, f.db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path))
	if filepath.Base(path) != "workspaces.db" {
		t.Fatal("expected temporary store")
	}
	add := func(address string) *Subscription {
		_, err := f.Subscription(f.id, "subscribe", Subscription{Preferences: Preferences{Email: address, Lang: "es", IDs: []string{f.public}, Updates: true}})
		must(t, err)
		token := f.drain("confirm")[0].Token
		v, err := f.Subscription(f.id, "confirm", Subscription{Token: token})
		must(t, err)
		return v
	}
	add("first@example.org")
	add("second@example.org")
	f.save("incident", Change{ID: f.public, Name: "Downtime"})
	var slow string
	more, err := f.dispatch(t.Context(), f.now, func(ctx context.Context, m Message) error {
		slow = m.Destination
		return errors.New("temporary")
	})
	must(t, err)
	if !more || slow == "" {
		t.Fatal("expected retry")
	}
	f.save("resolve", Change{ID: f.public})
	must(t, f.Close())
	f.Store, err = Open(path)
	must(t, err)
	defer f.Close()
	f.EnableMail(true)
	// One unavailable mailbox must not block a different subscriber.
	for _, m := range f.drain("down", "up") {
		if m.Destination == slow {
			t.Fatal("recovery overtook its retry")
		}
	}
	f.now += 31
	for _, m := range f.drain("down", "up") {
		if m.Destination != slow {
			t.Fatal("recipient order lost")
		}
	}
	f.drain()
}

func TestRuleRetryOrderAndShutdown(t *testing.T) {
	f := newAlerts(t)
	r := f.rule()
	f.save("rule", Change{Rule: &r})
	f.sample(false, 0)
	f.sample(false, 0)
	f.sample(true, 10)
	f.sample(true, 11)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	more, err := f.dispatch(ctx, f.now, func(ctx context.Context, m Message) error {
		if m.Kind != "down" {
			t.Fatal("expected opening")
		}
		cancel()
		return ctx.Err()
	})
	if !more || !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted send should stay pending: %v, %v", more, err)
	}
	var used int
	must(t, f.db.QueryRow("SELECT sum(attempts) FROM delivery").Scan(&used))
	if used != 0 {
		t.Fatal("shutdown consumed an attempt")
	}
	_, err = f.dispatch(t.Context(), f.now, func(ctx context.Context, m Message) error { return errors.New("retry") })
	must(t, err)
	f.drain()
	f.now += 31
	f.drain("down", "up")
}
