package services

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestProbeReadReset(t *testing.T) {
	reset := &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}
	for _, tc := range []struct {
		name  string
		first error
		codes []int
		ok    bool
	}{
		{"transient", reset, []int{0, 200}, true},
		{"persistent", reset, []int{0, 0}, false},
		{"reset then failure", reset, []int{0, 503}, false},
		{"reset then redirect", reset, []int{0, 302}, true},
		{"failed HTTP", nil, []int{530}, false},
		{"dial reset", &net.OpError{Op: "dial", Err: syscall.ECONNRESET}, []int{0}, false},
		{"blocked", ErrPrivateTargetBlocked, []int{0}, false},
		{"refused", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, []int{0}, false},
		{"timeout", context.DeadlineExceeded, []int{0}, false},
		{"TLS validation", errors.New("certificate rejected"), []int{0}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count := 0
			var deadline time.Time
			client := newNoRedirectClient(false)
			client.Transport = intercept(func(q *http.Request) (*http.Response, error) {
				d, ok := q.Context().Deadline()
				if count == 0 {
					deadline = d
				}
				if count >= len(tc.codes) || !ok || d != deadline || q.Method != "GET" || q.URL.String() != "https://trial.example/health" {
					t.Fatalf("unexpected request %d", count+1)
				}
				code := tc.codes[count]
				count++
				if code == 0 {
					return nil, tc.first
				}
				h := http.Header{}
				if code == 302 {
					h.Set("Location", "https://redirect.example")
				}
				return &http.Response{StatusCode: code, Header: h, Body: io.NopCloser(strings.NewReader("done")), Request: q}, nil
			})
			r := probeGET(context.Background(), client, "https://trial.example/health", time.Second)
			if count != len(tc.codes) || r.OK != tc.ok || r.Code != tc.codes[len(tc.codes)-1] {
				t.Fatalf("got %+v after %d calls", r, count)
			}
			if count > 1 && r.LatencyMS < 79 {
				t.Fatalf("missing wait in end-to-end latency: %v", r)
			}
		})
	}
}

func TestProbeReadResetCannotExtendDeadline(t *testing.T) {
	for _, stop := range []bool{true, false} {
		ctx, cancel := context.WithCancel(context.Background())
		count := 0
		client := newNoRedirectClient(false)
		client.Transport = intercept(func(req *http.Request) (*http.Response, error) {
			count++
			if stop {
				time.AfterFunc(10*time.Millisecond, cancel)
			}
			return nil, &net.OpError{Op: "read", Err: syscall.ECONNRESET}
		})
		budget := time.Second
		if !stop {
			budget = 40 * time.Millisecond
		}
		result := probeGET(ctx, client, "https://trial.example", budget)
		cancel()
		if count != 1 || result.OK || result.Code != 0 || result.Err == "" {
			t.Fatalf("retried a cancelled or expired check: calls=%d result=%v", count, result)
		}
	}
}

func TestResetNeverRetriesPosts(t *testing.T) {
	count := 0
	client := &http.Client{Transport: intercept(func(*http.Request) (*http.Response, error) {
		count++
		return nil, &net.OpError{Op: "read", Net: "tcp", Err: syscall.ECONNRESET}
	})}
	req, err := http.NewRequest(http.MethodPost, "https://trial.example/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := getWithResetRetry(client, req); resp != nil || !errors.Is(err, syscall.ECONNRESET) || count != 1 {
		t.Fatalf("unexpected POST outcome (response %v, err %v, attempts %d)", resp, err, count)
	}
}
