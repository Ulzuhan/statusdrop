package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/buildinfo"
)

const (
	webhookQueueSize  = 64
	webhookMaxRetries = 2
)

type WebhookEvent struct {
	Event       string `json:"event"`
	Timestamp   int64  `json:"timestamp"`
	MonitorID   string `json:"monitor_id"`
	MonitorName string `json:"monitor_name"`
	Public      bool   `json:"public"`
	IncidentID  string `json:"incident_id"`
	Title       string `json:"title"`
	Message     string `json:"message,omitempty"`
}

// WebhookNotifier delivers incident lifecycle events asynchronously over HTTP
// with optional HMAC-SHA256 payload signatures and SSRF dial protection.
type WebhookNotifier struct {
	url          string
	secret       string
	timeout      time.Duration
	client       *http.Client
	retryBackoff time.Duration
	queue        chan WebhookEvent
	wg           sync.WaitGroup
	closeOnce    sync.Once
	mu           sync.RWMutex
	closed       bool
}

// NewWebhookNotifier creates and starts a background webhook worker.
// Returns nil when targetURL is empty.
func NewWebhookNotifier(targetURL, secret string, timeout time.Duration, allowPrivate bool) *WebhookNotifier {
	if targetURL == "" {
		return nil
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	w := &WebhookNotifier{
		url:          targetURL,
		secret:       secret,
		timeout:      timeout,
		client:       newNoRedirectClient(allowPrivate),
		retryBackoff: 200 * time.Millisecond,
		queue:        make(chan WebhookEvent, webhookQueueSize),
	}
	w.wg.Add(1)
	go w.worker()
	return w
}

// Notify enqueues evt without blocking. Drops with a warning if the queue is full or closed.
func (w *WebhookNotifier) Notify(evt WebhookEvent) {
	if w == nil {
		return
	}
	w.mu.RLock()
	defer w.mu.RUnlock()
	if w.closed {
		return
	}
	select {
	case w.queue <- evt:
	default:
		log.Printf("[WEBHOOK] Delivery queue full; dropping %s for monitor %s", evt.Event, evt.MonitorID)
	}
}

// Close drains pending webhook deliveries up to a 3-second bound and stops the worker.
func (w *WebhookNotifier) Close() {
	if w == nil {
		return
	}
	w.closeOnce.Do(func() {
		w.mu.Lock()
		w.closed = true
		close(w.queue)
		w.mu.Unlock()

		done := make(chan struct{})
		go func() {
			w.wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			log.Println("[WEBHOOK] Timed out waiting for pending webhook deliveries.")
		}
		if tr, ok := w.client.Transport.(*http.Transport); ok {
			tr.CloseIdleConnections()
		}
	})
}

func (w *WebhookNotifier) worker() {
	defer w.wg.Done()
	for evt := range w.queue {
		w.deliverWithRetry(evt)
	}
}

func (w *WebhookNotifier) deliverWithRetry(evt WebhookEvent) {
	body, err := json.Marshal(evt)
	if err != nil {
		log.Printf("[WEBHOOK] Failed to marshal %s event: %v", evt.Event, err)
		return
	}
	var lastErr error
	for attempt := 0; attempt <= webhookMaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * w.retryBackoff)
		}
		if err := w.sendOnce(evt.Event, body); err == nil {
			return
		} else {
			lastErr = err
		}
	}
	log.Printf("[WEBHOOK] Delivery failed for %s (%s): %v", evt.Event, evt.IncidentID, lastErr)
}

func (w *WebhookNotifier) sendOnce(eventName string, body []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), w.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", buildinfo.UserAgent())
	req.Header.Set("X-StatusDrop-Event", eventName)
	if w.secret != "" {
		mac := hmac.New(sha256.New, []byte(w.secret))
		mac.Write(body)
		req.Header.Set("X-StatusDrop-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
}
