package handlers

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type visitor struct {
	tokens     float64
	lastRefill time.Time
}

// IPRateLimiter implements a thread-safe token bucket rate limiter keyed by client IP.
type IPRateLimiter struct {
	mu         sync.Mutex
	visitors   map[string]*visitor
	rate       float64       // tokens per second
	burst      float64       // maximum token capacity
	cleanupTTL time.Duration // inactivity duration before evicting an entry
	lastClean  time.Time
}

// NewIPRateLimiter initializes a rate limiter with a fill rate (tokens/sec) and maximum burst.
func NewIPRateLimiter(rate, burst float64) *IPRateLimiter {
	return &IPRateLimiter{
		visitors:   make(map[string]*visitor),
		rate:       rate,
		burst:      burst,
		cleanupTTL: 10 * time.Minute,
		lastClean:  time.Now(),
	}
}

// Allow reports whether a request from the given IP address is permitted under the rate limit.
func (rl *IPRateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Periodic sweep of idle visitors to bound memory consumption
	if now.Sub(rl.lastClean) > 5*time.Minute {
		for k, v := range rl.visitors {
			if now.Sub(v.lastRefill) > rl.cleanupTTL {
				delete(rl.visitors, k)
			}
		}
		rl.lastClean = now
	}

	v, exists := rl.visitors[ip]
	if !exists {
		rl.visitors[ip] = &visitor{
			tokens:     rl.burst - 1.0,
			lastRefill: now,
		}
		return true
	}

	elapsed := now.Sub(v.lastRefill).Seconds()
	v.lastRefill = now
	v.tokens += elapsed * rl.rate
	if v.tokens > rl.burst {
		v.tokens = rl.burst
	}

	if v.tokens >= 1.0 {
		v.tokens -= 1.0
		return true
	}

	return false
}

// clientIP extracts the client IP from proxy headers or RemoteAddr.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			ip := strings.TrimSpace(ips[0])
			if ip != "" {
				return ip
			}
		}
	}
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "127.0.0.1"
}

// RateLimitMiddleware returns an HTTP middleware wrapping requests with IP rate limiting.
func RateLimitMiddleware(limiter *IPRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			if !limiter.Allow(ip) {
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Too many requests. Please try again later.", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
