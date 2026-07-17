package main

import (
	"net/http"
	"strings"
)

// withCORS wraps h to allow cross-origin requests from the configured origins.
// `allowed` is a comma-separated allowlist (or "*" for any). If empty, CORS is
// disabled and h is returned unchanged — the default for the single-origin case
// where the binary serves both API and UI.
//
// When a request's Origin is allow-listed, that exact origin is reflected back
// in Access-Control-Allow-Origin, so trailing-slash / formatting differences in
// the config can't cause a mismatch.
func withCORS(allowed string, h http.Handler) http.Handler {
	if allowed == "" {
		return h
	}

	any := false
	list := map[string]bool{}
	for _, o := range strings.Split(allowed, ",") {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		switch {
		case o == "*":
			any = true
		case o != "":
			list[o] = true
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimRight(r.Header.Get("Origin"), "/")
		if origin != "" && (any || list[origin]) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}
