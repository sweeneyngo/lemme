package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func corsHeader(t *testing.T, allowed, origin, method string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	h := withCORS(allowed, okHandler())
	req := httptest.NewRequest(method, "/due", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec, rec.Header().Get("Access-Control-Allow-Origin")
}

func TestCORSReflectsAllowedOrigin(t *testing.T) {
	_, got := corsHeader(t, "https://sweeneyngo.github.io", "https://sweeneyngo.github.io", http.MethodGet)
	if got != "https://sweeneyngo.github.io" {
		t.Fatalf("allow-origin = %q, want the request origin", got)
	}
}

func TestCORSToleratesTrailingSlash(t *testing.T) {
	// Config has a trailing slash; request origin does not — must still match.
	_, got := corsHeader(t, "https://sweeneyngo.github.io/", "https://sweeneyngo.github.io", http.MethodGet)
	if got != "https://sweeneyngo.github.io" {
		t.Fatalf("allow-origin = %q, want match despite trailing slash", got)
	}
}

func TestCORSRejectsUnlistedOrigin(t *testing.T) {
	_, got := corsHeader(t, "https://sweeneyngo.github.io", "https://evil.example", http.MethodGet)
	if got != "" {
		t.Fatalf("allow-origin = %q, want empty for unlisted origin", got)
	}
}

func TestCORSWildcard(t *testing.T) {
	_, got := corsHeader(t, "*", "https://anything.example", http.MethodGet)
	if got != "https://anything.example" {
		t.Fatalf("allow-origin = %q, want reflected origin for wildcard", got)
	}
}

func TestCORSPreflightShortCircuits(t *testing.T) {
	rec, got := corsHeader(t, "https://sweeneyngo.github.io", "https://sweeneyngo.github.io", http.MethodOptions)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", rec.Code)
	}
	if got != "https://sweeneyngo.github.io" {
		t.Fatalf("preflight allow-origin = %q", got)
	}
}

func TestCORSDisabledPassthrough(t *testing.T) {
	_, got := corsHeader(t, "", "https://sweeneyngo.github.io", http.MethodGet)
	if got != "" {
		t.Fatalf("allow-origin = %q, want empty when CORS disabled", got)
	}
}
