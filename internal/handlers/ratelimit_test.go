package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIPRateLimiterBasic(t *testing.T) {
	limiter := NewIPRateLimiter(10.0, 3.0) // 10 tokens/sec, burst 3
	ip := "192.168.1.100"

	// First 3 requests should be allowed (burst)
	for i := 0; i < 3; i++ {
		if !limiter.Allow(ip) {
			t.Fatalf("expected request %d to be allowed under burst capacity", i+1)
		}
	}

	// 4th request immediately after should be blocked
	if limiter.Allow(ip) {
		t.Fatalf("expected 4th immediate request to be denied")
	}

	// Different IP should still be allowed
	if !limiter.Allow("192.168.1.101") {
		t.Fatalf("expected request from different IP to be allowed")
	}

	// Wait for token refill
	time.Sleep(150 * time.Millisecond) // at 10 tokens/sec, 150ms should add > 1 token
	if !limiter.Allow(ip) {
		t.Fatalf("expected request to be allowed after refill")
	}
}

func TestClientIPExtraction(t *testing.T) {
	// 1. X-Forwarded-For takes precedence
	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	req1.Header.Set("X-Forwarded-For", "203.0.113.195, 70.41.3.18")
	req1.Header.Set("X-Real-IP", "198.51.100.1")
	req1.RemoteAddr = "192.0.2.1:12345"
	if ip := clientIP(req1); ip != "203.0.113.195" {
		t.Fatalf("expected X-Forwarded-For client IP 203.0.113.195, got %q", ip)
	}

	// 2. X-Real-IP fallback
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("X-Real-IP", "198.51.100.1")
	req2.RemoteAddr = "192.0.2.1:12345"
	if ip := clientIP(req2); ip != "198.51.100.1" {
		t.Fatalf("expected X-Real-IP 198.51.100.1, got %q", ip)
	}

	// 3. RemoteAddr host:port fallback
	req3 := httptest.NewRequest(http.MethodGet, "/", nil)
	req3.RemoteAddr = "192.0.2.1:12345"
	if ip := clientIP(req3); ip != "192.0.2.1" {
		t.Fatalf("expected RemoteAddr IP 192.0.2.1, got %q", ip)
	}

	// 4. RemoteAddr plain IP fallback
	req4 := httptest.NewRequest(http.MethodGet, "/", nil)
	req4.RemoteAddr = "192.0.2.1"
	if ip := clientIP(req4); ip != "192.0.2.1" {
		t.Fatalf("expected RemoteAddr IP 192.0.2.1, got %q", ip)
	}

	// 5. Empty RemoteAddr fallback to loopback
	req5 := httptest.NewRequest(http.MethodGet, "/", nil)
	req5.RemoteAddr = ""
	if ip := clientIP(req5); ip != "127.0.0.1" {
		t.Fatalf("expected fallback loopback 127.0.0.1, got %q", ip)
	}
}

func TestRateLimitMiddlewareEnforcement(t *testing.T) {
	limiter := NewIPRateLimiter(1.0, 1.0)
	handler := RateLimitMiddleware(limiter)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// First request succeeds
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("first request = %d, want 200", rec1.Code)
	}

	// Second immediate request gets 429 Too Many Requests
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request = %d, want 429", rec2.Code)
	}
	if rec2.Header().Get("Retry-After") != "60" {
		t.Fatalf("Retry-After header = %q, want 60", rec2.Header().Get("Retry-After"))
	}
}
