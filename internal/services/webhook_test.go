package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestWebhookNotifierNilAndEmptyURL(t *testing.T) {
	var nilNotifier *WebhookNotifier
	nilNotifier.Notify(WebhookEvent{Event: "incident.opened"})
	nilNotifier.Close()

	if n := NewWebhookNotifier("", "secret", time.Second, true); n != nil {
		t.Fatalf("expected nil notifier when URL is empty")
	}
}

func TestWebhookNotifierDeliversSignedPayloadAndRetries(t *testing.T) {
	var attempts atomic.Int32
	received := make(chan WebhookEvent, 1)
	sigValid := make(chan bool, 1)

	secret := "webhook-hmac-secret"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		body, _ := io.ReadAll(r.Body)
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		wantSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
		sigValid <- (r.Header.Get("X-StatusDrop-Signature") == wantSig &&
			r.Header.Get("X-StatusDrop-Event") == "incident.opened")

		var evt WebhookEvent
		_ = json.Unmarshal(body, &evt)
		received <- evt
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	n := NewWebhookNotifier(srv.URL, secret, 2*time.Second, true)
	n.retryBackoff = 10 * time.Millisecond
	n.Notify(WebhookEvent{
		Event:       "incident.opened",
		Timestamp:   1700000000,
		MonitorID:   "mon-1",
		MonitorName: "Internal API",
		Public:      false,
		IncidentID:  "inc-1",
		Title:       "Internal API presenta fallos",
	})
	n.Close()

	// Notify after Close is a safe no-op.
	n.Notify(WebhookEvent{Event: "incident.closed"})

	select {
	case ok := <-sigValid:
		if !ok {
			t.Fatalf("HMAC signature or X-StatusDrop-Event header mismatch")
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for webhook delivery")
	}
	evt := <-received
	if evt.MonitorID != "mon-1" || evt.Public {
		t.Fatalf("unexpected webhook payload: %+v", evt)
	}
	if attempts.Load() != 2 {
		t.Fatalf("expected 2 delivery attempts (1 retry), got %d", attempts.Load())
	}
}

func TestWebhookNotifierBlocksPrivateTargetByDefault(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	n := NewWebhookNotifier(srv.URL, "", time.Second, false)
	n.retryBackoff = 5 * time.Millisecond
	n.Notify(WebhookEvent{Event: "incident.opened", IncidentID: "inc-ssrf"})
	n.Close()

	if hits.Load() != 0 {
		t.Fatalf("expected SSRF dial guard to block loopback webhook by default, got %d hits", hits.Load())
	}
}
