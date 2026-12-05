package middleware

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type attempt struct {
	count       int
	windowStart time.Time
}

// RateLimiter allows at most `limit` requests per `window` for each client IP.
// Counts live in memory, so they reset when the server restarts.
type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	clients map[string]*attempt
	now     func() time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:   limit,
		window:  window,
		clients: make(map[string]*attempt),
		now:     time.Now,
	}
}

// allow records one request from ip. It reports whether the request is
// allowed and, if not, how long the client must wait.
func (rl *RateLimiter) allow(ip string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()

	// Drop expired entries now and then so the map cannot grow forever.
	if len(rl.clients) > 10000 {
		for key, a := range rl.clients {
			if now.Sub(a.windowStart) >= rl.window {
				delete(rl.clients, key)
			}
		}
	}

	a, ok := rl.clients[ip]
	if !ok || now.Sub(a.windowStart) >= rl.window {
		rl.clients[ip] = &attempt{count: 1, windowStart: now}
		return true, 0
	}

	if a.count >= rl.limit {
		return false, rl.window - now.Sub(a.windowStart)
	}

	a.count++
	return true, 0
}

// Limit wraps a handler and answers 429 once a client is over the limit.
func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		allowed, wait := rl.allow(ip)
		if !allowed {
			seconds := int(wait.Seconds()) + 1
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"Too many attempts. Please wait a minute and try again."}` + "\n"))
			return
		}

		next.ServeHTTP(w, r)
	})
}
