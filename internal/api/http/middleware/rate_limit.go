package middleware

import (
	"net/http"
	"sync"
	"time"
)

type limiter struct {
	mu   sync.Mutex
	seen map[string][]time.Time
}

func RateLimit(next http.Handler) http.Handler {
	l := &limiter{seen: map[string][]time.Time{}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.mu.Lock()
		defer l.mu.Unlock()
		key := r.RemoteAddr
		now := time.Now()
		cut := now.Add(-time.Minute)
		items := l.seen[key]
		keep := items[:0]
		for _, t := range items {
			if t.After(cut) {
				keep = append(keep, t)
			}
		}
		if len(keep) >= 300 {
			l.seen[key] = keep
			http.Error(w, "rate limit", 429)
			return
		}
		l.seen[key] = append(keep, now)
		next.ServeHTTP(w, r)
	})
}
