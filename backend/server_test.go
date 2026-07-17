package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T) *server {
	t.Helper()
	path := filepath.Join(t.TempDir(), "problems.json")
	store := NewStore(path)
	if err := seed(store, Problems, time.Now()); err != nil {
		t.Fatal(err)
	}
	return newServer(store, Problems, CategoryWeights(Problems, CategoryPopularity), dayClock)
}

func TestHandleDueReturnsSession(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/due", nil)
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp dueResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Problems) != sessionSize {
		t.Fatalf("got %d problems, want %d", len(resp.Problems), sessionSize)
	}
	if resp.Problems[0].ID == "" || resp.Problems[0].Title == "" {
		t.Fatalf("view missing metadata: %+v", resp.Problems[0])
	}
	if resp.ResetLabel != "8:00 AM PST" {
		t.Fatalf("resetLabel = %q, want \"8:00 AM PST\"", resp.ResetLabel)
	}
}

func TestHandleReviewUpdatesAndPersists(t *testing.T) {
	srv := newTestServer(t)
	id := Problems[0].ID

	req := httptest.NewRequest(http.MethodPost, "/review/"+id, strings.NewReader(`{"grade":"good"}`))
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", rec.Code, rec.Body)
	}
	var view problemView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if view.State.Reps != 1 || view.State.Interval != 1 {
		t.Fatalf("review not applied: %+v", view.State)
	}

	states, _ := srv.store.Load()
	if states[id].Reps != 1 {
		t.Fatal("review not persisted")
	}
}

func TestHandleReviewUnknownID(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/review/does-not-exist", strings.NewReader(`{"grade":"good"}`))
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestHandleReviewInvalidGrade(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/review/"+Problems[0].ID, strings.NewReader(`{"grade":"meh"}`))
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestHandleReviewAllGrades(t *testing.T) {
	for _, g := range []string{"forgot", "hard", "good", "easy", "GOOD", " Easy "} {
		srv := newTestServer(t)
		body := strings.NewReader(`{"grade":"` + g + `"}`)
		req := httptest.NewRequest(http.MethodPost, "/review/"+Problems[0].ID, body)
		rec := httptest.NewRecorder()
		srv.routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("grade %q: status = %d, want 200", g, rec.Code)
		}
	}
}
