package gateway

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

type IngressProxy struct {
	Targets map[string]*url.URL
}

func (p *IngressProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	targetURL, exists := p.Targets[r.URL.Path]
	if !exists {
		http.Error(w, "api gateway target route not found", http.StatusNotFound)
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.ServeHTTP(w, r)
}

// rev: 54 2023-07-21T11:43:00Z

// rev: 190 2025-02-17T15:57:00Z

// rev: 211 2025-04-30T13:20:00Z

// rev: 247 2025-08-30T16:16:00Z

// rev: 266 2025-11-23T15:05:00Z

// rev: 289 2026-03-04T18:51:00Z

// rev: 322 2026-07-09T08:39:00Z
