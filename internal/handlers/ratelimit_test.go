package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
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
	// 1. Without trusted proxies, X-Forwarded-For and X-Real-IP are ignored (anti-spoofing).
	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	req1.Header.Set("X-Forwarded-For", "203.0.113.195, 70.41.3.18")
	req1.Header.Set("X-Real-IP", "198.51.100.1")
	req1.RemoteAddr = "192.0.2.1:12345"
	if ip := clientIP(req1, nil); ip != "192.0.2.1" {
		t.Fatalf("expected untrusted proxy headers to be ignored and return RemoteAddr 192.0.2.1, got %q", ip)
	}

	// 2. With trusted proxies configured, untrusted peer still cannot spoof XFF.
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	if ip := clientIP(req1, trusted); ip != "192.0.2.1" {
		t.Fatalf("expected non-trusted peer 192.0.2.1 to ignore XFF, got %q", ip)
	}

	// 3. Trusted proxy parses X-Forwarded-For right-to-left, stripping trusted hops
	// and ignoring spoofed leftmost entries.
	reqProxy := httptest.NewRequest(http.MethodGet, "/", nil)
	reqProxy.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.195, 10.0.0.5")
	reqProxy.Header.Set("X-Real-IP", "198.51.100.1")
	reqProxy.RemoteAddr = "10.0.0.2:443"
	if ip := clientIP(reqProxy, trusted); ip != "203.0.113.195" {
		t.Fatalf("expected right-to-left X-Forwarded-For client IP 203.0.113.195, got %q", ip)
	}

	// 4. Trusted proxy X-Real-IP fallback when X-Forwarded-For is absent.
	reqRealIP := httptest.NewRequest(http.MethodGet, "/", nil)
	reqRealIP.Header.Set("X-Real-IP", "198.51.100.1")
	reqRealIP.RemoteAddr = "10.0.0.2:443"
	if ip := clientIP(reqRealIP, trusted); ip != "198.51.100.1" {
		t.Fatalf("expected X-Real-IP 198.51.100.1, got %q", ip)
	}

	// 5. RemoteAddr plain IP fallback
	req4 := httptest.NewRequest(http.MethodGet, "/", nil)
	req4.RemoteAddr = "192.0.2.1"
	if ip := clientIP(req4, nil); ip != "192.0.2.1" {
		t.Fatalf("expected RemoteAddr IP 192.0.2.1, got %q", ip)
	}

	// 6. Empty RemoteAddr fallback to loopback
	req5 := httptest.NewRequest(http.MethodGet, "/", nil)
	req5.RemoteAddr = ""
	if ip := clientIP(req5, nil); ip != "127.0.0.1" {
		t.Fatalf("expected fallback loopback 127.0.0.1, got %q", ip)
	}
}

func TestIPRateLimiterMaxVisitorsBounded(t *testing.T) {
	limiter := NewIPRateLimiterWithConfig(1.0, 2.0, 5, nil)
	for i := 0; i < 50; i++ {
		limiter.Allow(fmt.Sprintf("198.51.100.%d", i))
	}
	limiter.mu.Lock()
	count := len(limiter.visitors)
	limiter.mu.Unlock()
	if count > 5 {
		t.Fatalf("expected visitors map to be bounded at <= 5, got %d", count)
	}

	// Default maxVisitors fallback when <= 0
	defaultLim := NewIPRateLimiterWithConfig(1.0, 2.0, 0, nil)
	if defaultLim.maxVisitors != defaultMaxVisitors {
		t.Fatalf("expected default maxVisitors=%d, got %d", defaultMaxVisitors, defaultLim.maxVisitors)
	}

	// Evict expired visitor entries on sweep
	defaultLim.mu.Lock()
	defaultLim.visitors["stale-ip"] = &visitor{tokens: 1, lastRefill: time.Now().Add(-20 * time.Minute)}
	defaultLim.evictIdleLocked(time.Now())
	_, stillPresent := defaultLim.visitors["stale-ip"]
	defaultLim.mu.Unlock()
	if stillPresent {
		t.Fatalf("expected stale visitor to be evicted")
	}

	// Trusted proxy with all-trusted XFF chain falls back to leftmost valid entry,
	// and invalid XFF entries fall back to peerIP.
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	reqChain := httptest.NewRequest(http.MethodGet, "/", nil)
	reqChain.RemoteAddr = "10.0.0.2:443"
	reqChain.Header.Set("X-Forwarded-For", "10.0.0.3, 10.0.0.4")
	if ip := clientIP(reqChain, trusted); ip != "10.0.0.3" {
		t.Fatalf("expected leftmost trusted IP 10.0.0.3, got %q", ip)
	}

	reqGarbage := httptest.NewRequest(http.MethodGet, "/", nil)
	reqGarbage.RemoteAddr = "10.0.0.2:443"
	reqGarbage.Header.Set("X-Forwarded-For", "garbage, invalid")
	if ip := clientIP(reqGarbage, trusted); ip != "10.0.0.2" {
		t.Fatalf("expected fallback to peerIP 10.0.0.2 on invalid XFF, got %q", ip)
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
