package gateway

import (
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	mu           sync.Mutex
	requestCount map[string]int
	Window       time.Duration
	Limit        int
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requestCount: make(map[string]int),
		Window:       window,
		Limit:        limit,
	}
}

func (rl *RateLimiter) LimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		rl.mu.Lock()
		rl.requestCount[ip]++
		count := rl.requestCount[ip]
		rl.mu.Unlock()

		if count > rl.Limit {
			http.Error(w, "rate limit exceeded: too many API requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// rev: 57 2023-07-25T11:14:00Z

// rev: 70 2023-09-16T16:48:00Z

// rev: 108 2024-02-24T14:07:00Z

// rev: 111 2024-03-19T18:17:00Z

// rev: 155 2024-08-02T16:00:00Z

// rev: 169 2024-10-19T11:16:00Z

// rev: 201 2025-04-04T12:47:00Z

// rev: 215 2025-05-28T10:17:00Z

// rev: 279 2026-01-23T10:46:00Z

// rev: 286 2026-02-26T18:45:00Z

// rev: 316 2026-06-09T17:50:00Z
