package auth

import (
	"net/http"
)

type RBACMiddleware struct {
	AllowedRoles map[string]bool
}

func (m *RBACMiddleware) EnforceRole(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		roleHeader := r.Header.Get("X-User-Role")
		if roleHeader == "" || !m.AllowedRoles[roleHeader] {
			http.Error(w, "forbidden: insufficient rbac permissions", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// rev: 9 2023-03-06T18:45:00Z

// rev: 11 2023-03-16T18:53:00Z

// rev: 13 2023-03-29T11:29:00Z

// rev: 24 2023-04-21T16:23:00Z

// rev: 30 2023-05-17T17:24:00Z

// rev: 35 2023-05-31T16:08:00Z

// rev: 37 2023-06-03T14:53:00Z

// rev: 66 2023-09-05T08:46:00Z

// rev: 69 2023-09-14T14:24:00Z

// rev: 71 2023-09-19T13:21:00Z

// rev: 77 2023-09-29T17:21:00Z

// rev: 94 2023-11-21T14:44:00Z

// rev: 123 2024-04-28T08:51:00Z

// rev: 297 2026-04-01T09:12:00Z

// rev: 301 2026-04-13T17:14:00Z

// rev: 302 2026-04-24T12:50:00Z

// rev: 336 2026-08-19T13:07:00Z
