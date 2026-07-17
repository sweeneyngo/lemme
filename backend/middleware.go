package main

import "net/http"

// withCORS wraps h so cross-origin requests from the given origin are allowed.
// If origin is empty, CORS is disabled and h is returned unchanged (the default
// for the single-origin case where the binary serves both API and UI). Set
// origin (e.g. the GitHub Pages URL, or "*") when the frontend is hosted
// separately from the API.
func withCORS(origin string, h http.Handler) http.Handler {
	if origin == "" {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}
