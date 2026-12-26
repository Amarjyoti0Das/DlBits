package server

import (
	"net/http"
	"strings"
)

func matchCORSOrigin(origin string, allowed []string) bool {
	o := strings.TrimSpace(origin)
	if o == "" {
		return false
	}
	for _, pat := range allowed {
		p := strings.TrimSpace(pat)
		if p == "" {
			continue
		}
		if p == "*" || strings.EqualFold(p, o) {
			return true
		}
		if prefix, ok := strings.CutSuffix(p, "*"); ok && strings.HasPrefix(strings.ToLower(o), strings.ToLower(prefix)) {
			return true
		}
	}
	return false
}

func applyCORS(w http.ResponseWriter, r *http.Request, allowed []string) bool {
	origin := r.Header.Get("Origin")
	if origin != "" && matchCORSOrigin(origin, allowed) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Last-Event-ID")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}
