package handlers

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const defaultMaxVisitors = 10000

type visitor struct {
	tokens     float64
	lastRefill time.Time
}

// IPRateLimiter implements a thread-safe token bucket rate limiter keyed by client IP.
type IPRateLimiter struct {
	mu             sync.Mutex
	visitors       map[string]*visitor
	rate           float64 // tokens per second
	burst          float64 // maximum token capacity
	maxVisitors    int     // hard cap to bound memory under IP-churn/DoS
	trustedProxies []netip.Prefix
	cleanupTTL     time.Duration // inactivity duration before evicting an entry
	lastClean      time.Time
}

// NewIPRateLimiter initializes a rate limiter with a fill rate (tokens/sec) and maximum burst.
// Proxy forwarding headers (X-Forwarded-For, X-Real-IP) are ignored unless trusted proxies are configured.
func NewIPRateLimiter(rate, burst float64) *IPRateLimiter {
	return NewIPRateLimiterWithConfig(rate, burst, defaultMaxVisitors, nil)
}

// NewIPRateLimiterWithConfig initializes a rate limiter with a bounded visitor table
// and an optional list of trusted proxy CIDRs permitted to supply forwarding headers.
func NewIPRateLimiterWithConfig(rate, burst float64, maxVisitors int, trustedProxies []netip.Prefix) *IPRateLimiter {
	if maxVisitors < 1 {
		maxVisitors = defaultMaxVisitors
	}
	return &IPRateLimiter{
		visitors:       make(map[string]*visitor),
		rate:           rate,
		burst:          burst,
		maxVisitors:    maxVisitors,
		trustedProxies: trustedProxies,
		cleanupTTL:     10 * time.Minute,
		lastClean:      time.Now(),
	}
}

func (rl *IPRateLimiter) evictIdleLocked(now time.Time) {
	for k, v := range rl.visitors {
		if now.Sub(v.lastRefill) > rl.cleanupTTL {
			delete(rl.visitors, k)
		}
	}
	rl.lastClean = now
}

// Allow reports whether a request from the given IP address is permitted under the rate limit.
func (rl *IPRateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Periodic sweep of idle visitors to bound memory consumption
	if now.Sub(rl.lastClean) > 5*time.Minute {
		rl.evictIdleLocked(now)
	}

	v, exists := rl.visitors[ip]
	if !exists {
		if len(rl.visitors) >= rl.maxVisitors {
			rl.evictIdleLocked(now)
			for len(rl.visitors) >= rl.maxVisitors {
				for k := range rl.visitors {
					delete(rl.visitors, k)
					break
				}
			}
		}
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

func isTrustedAddr(addr netip.Addr, trusted []netip.Prefix) bool {
	addr = addr.Unmap()
	for _, p := range trusted {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

func peerIPFromRemoteAddr(remoteAddr string) string {
	remoteAddr = strings.TrimSpace(remoteAddr)
	if remoteAddr == "" {
		return "127.0.0.1"
	}
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil && host != "" {
		return host
	}
	return remoteAddr
}

// clientIP extracts the client IP from RemoteAddr, honoring X-Forwarded-For
// (right-to-left skipping trusted proxies) and X-Real-IP only when RemoteAddr
// belongs to trustedProxies.
func clientIP(r *http.Request, trustedProxies []netip.Prefix) string {
	peerIP := peerIPFromRemoteAddr(r.RemoteAddr)
	if len(trustedProxies) == 0 {
		return peerIP
	}
	peerAddr, err := netip.ParseAddr(peerIP)
	if err != nil || !isTrustedAddr(peerAddr, trustedProxies) {
		return peerIP
	}

	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		leftmostValid := ""
		for i := len(parts) - 1; i >= 0; i-- {
			candidate := strings.TrimSpace(parts[i])
			addr, err := netip.ParseAddr(candidate)
			if err != nil {
				continue
			}
			addr = addr.Unmap()
			leftmostValid = addr.String()
			if !isTrustedAddr(addr, trustedProxies) {
				return addr.String()
			}
		}
		if leftmostValid != "" {
			return leftmostValid
		}
	}

	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		if addr, err := netip.ParseAddr(xrip); err == nil {
			return addr.Unmap().String()
		}
	}

	return peerIP
}

// RateLimitMiddleware returns an HTTP middleware wrapping requests with IP rate limiting.
func RateLimitMiddleware(limiter *IPRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r, limiter.trustedProxies)
			if !limiter.Allow(ip) {
				w.Header().Set("Retry-After", "60")
				http.Error(w, "Too many requests. Please try again later.", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
