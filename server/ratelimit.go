package main

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	authPerMinute = 30
	maxAddresses  = 10000
)

// rateLimit counts requests per address in the current minute.
type rateLimit struct {
	mu     sync.Mutex
	minute time.Time
	count  map[string]int
}

func (l *rateLimit) allow(address string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if m := now.Truncate(time.Minute); !m.Equal(l.minute) {
		l.minute, l.count = m, map[string]int{}
	}
	// The address header can be forged: a full table stops counting new addresses, it does not grow.
	if _, known := l.count[address]; !known && len(l.count) >= maxAddresses {
		return true
	}
	l.count[address]++
	return l.count[address] <= authPerMinute
}

// maxAuthBody bounds a passkey answer. The library itself reads a body of any size.
const maxAuthBody = 64 << 10

// limitAuth guards sign-in, registration and account changes.
func (a *App) limitAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		guarded := strings.HasPrefix(r.URL.Path, "/api/webauthn/") ||
			((strings.HasPrefix(r.URL.Path, "/api/users") || strings.HasPrefix(r.URL.Path, "/api/account")) && r.Method != http.MethodGet)
		if guarded {
			r.Body = http.MaxBytesReader(w, r.Body, maxAuthBody)
		}
		if guarded && !a.limiter.allow(clientIP(r), a.store.now()) {
			jsonError(w, http.StatusTooManyRequests, "too_many", "Zu viele Versuche. Bitte in einer Minute erneut versuchen.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
