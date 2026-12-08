package main

import (
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const (
	// floodPerMinute slows a flood of requests that are never finished.
	floodPerMinute = 30
	// failureLimit is the count of refused attempts that block an address until the window ends.
	failureLimit  = 3
	failureWindow = 10 * time.Minute
	maxAddresses  = 10000
)

// addressKey is what attempts are counted by. One IPv6 client holds a whole /64, so that is one key.
func addressKey(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil || addr.Unmap().Is4() {
		return strings.TrimPrefix(ip, "::ffff:")
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return ip
	}
	return prefix.String()
}

// counter counts per address in fixed windows, in memory.
// ponytail: a fixed window allows twice the limit across its edge; a sliding window if that matters.
type counter struct {
	limit  int
	window time.Duration
	mu     sync.Mutex
	start  time.Time
	count  map[string]int
}

func (c *counter) roll(now time.Time) {
	if start := now.Truncate(c.window); !start.Equal(c.start) {
		c.start, c.count = start, map[string]int{}
	}
}

func (c *counter) add(key string, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.roll(now)
	if _, known := c.count[key]; !known && len(c.count) >= maxAddresses {
		// Forget those that are not blocked: a full table must neither unblock nor refuse anyone else.
		for k, n := range c.count {
			if n < c.limit {
				delete(c.count, k)
			}
		}
		if len(c.count) >= maxAddresses {
			return
		}
	}
	c.count[key]++
}

func (c *counter) blocked(key string, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.roll(now)
	return c.count[key] >= c.limit
}

// refused records one refused sign-in, invite or confirmation.
func (a *App) refused(r *http.Request) { a.failures.add(addressKey(clientIP(r)), a.store.now()) }

// maxAuthBody bounds a passkey answer. The library itself reads a body of any size.
const maxAuthBody = 64 << 10

// limitAuth guards sign-in, registration and account changes.
func (a *App) limitAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		guarded := strings.HasPrefix(r.URL.Path, "/api/webauthn/") ||
			((strings.HasPrefix(r.URL.Path, "/api/users") || strings.HasPrefix(r.URL.Path, "/api/account")) && r.Method != http.MethodGet)
		if !guarded {
			next.ServeHTTP(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxAuthBody)
		key, now := addressKey(clientIP(r)), a.store.now()
		if a.failures.blocked(key, now) {
			jsonError(w, http.StatusTooManyRequests, "too_many", "Zu viele Fehlversuche. Bitte in zehn Minuten erneut versuchen.")
			return
		}
		if a.flood.blocked(key, now) {
			jsonError(w, http.StatusTooManyRequests, "too_many", "Zu viele Anfragen. Bitte in einer Minute erneut versuchen.")
			return
		}
		a.flood.add(key, now)
		next.ServeHTTP(w, r)
	})
}
