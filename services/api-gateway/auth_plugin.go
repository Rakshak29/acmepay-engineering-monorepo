package gateway

import (
	"net/http"
	"strings"
)

type AuthPlugin struct{}

func (a *AuthPlugin) AuthenticateRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "unauthorized: missing or invalid bearer token", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// rev: 17 2023-04-07T10:30:00Z

// rev: 59 2023-08-12T18:47:00Z

// rev: 93 2023-11-20T15:04:00Z

// rev: 98 2023-12-08T18:27:00Z

// rev: 213 2025-05-07T15:18:00Z

// rev: 225 2025-06-27T09:15:00Z

// rev: 236 2025-07-25T15:19:00Z

// rev: 269 2025-12-03T08:42:00Z
