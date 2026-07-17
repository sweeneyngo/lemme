package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"lemme/scheduler"
)

const sessionSize = 3

type problemView struct {
	scheduler.Problem
	State scheduler.State `json:"state"`
}

type dueResponse struct {
	Problems   []problemView `json:"problems"`
	NextDueAt  *time.Time    `json:"nextDueAt,omitempty"`
	ResetLabel string        `json:"resetLabel"`
}

type server struct {
	store    *Store
	problems []scheduler.Problem
	byID     map[string]scheduler.Problem
	weights  map[string]float64
	clock    scheduler.DayClock
}

func newServer(store *Store, problems []scheduler.Problem, weights map[string]float64, clock scheduler.DayClock) *server {
	byID := make(map[string]scheduler.Problem, len(problems))
	for _, p := range problems {
		byID[p.ID] = p
	}
	return &server{store: store, problems: problems, byID: byID, weights: weights, clock: clock}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /due", s.handleDue)
	mux.HandleFunc("POST /review/{id}", s.handleReview)
	mux.Handle("GET /", staticHandler())
	return mux
}

func (s *server) handleDue(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	states, err := s.store.Load()
	if err != nil {
		httpError(w, http.StatusInternalServerError, err)
		return
	}
	picked := scheduler.PickToday(s.problems, states, s.weights, sessionSize, now)
	views := make([]problemView, 0, len(picked))
	for _, p := range picked {
		views = append(views, problemView{Problem: p, State: states[p.ID]})
	}
	writeJSON(w, http.StatusOK, dueResponse{
		Problems:   views,
		NextDueAt:  nextReviewAt(states, now),
		ResetLabel: clockLabel(s.clock),
	})
}

// nextReviewAt returns the soonest future due time among seen problems that are
// not yet due — i.e. when the next review unlocks — or nil if none.
func nextReviewAt(states map[string]scheduler.State, now time.Time) *time.Time {
	var next *time.Time
	for _, st := range states {
		if st.Seen() && st.Due.After(now) {
			if next == nil || st.Due.Before(*next) {
				d := st.Due
				next = &d
			}
		}
	}
	return next
}

// clockLabel renders a day-clock as a human reset label, e.g. "8:00 AM PST".
func clockLabel(c scheduler.DayClock) string {
	h, suffix := c.Hour, "AM"
	switch {
	case h == 0:
		h = 12
	case h == 12:
		suffix = "PM"
	case h > 12:
		h -= 12
		suffix = "PM"
	}
	return fmt.Sprintf("%d:00 %s %s", h, suffix, c.Loc.String())
}

var gradeNames = map[string]scheduler.Grade{
	"forgot": scheduler.Forgot,
	"hard":   scheduler.Hard,
	"good":   scheduler.Good,
	"easy":   scheduler.Easy,
}

func (s *server) handleReview(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, ok := s.byID[id]
	if !ok {
		httpError(w, http.StatusNotFound, fmt.Errorf("unknown problem %q", id))
		return
	}

	var body struct {
		Grade string `json:"grade"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpError(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}
	grade, ok := gradeNames[strings.ToLower(strings.TrimSpace(body.Grade))]
	if !ok {
		httpError(w, http.StatusBadRequest, fmt.Errorf("invalid grade %q", body.Grade))
		return
	}

	now := time.Now()
	var updated scheduler.State
	err := s.store.Update(func(states map[string]scheduler.State) error {
		cur, ok := states[id]
		if !ok {
			cur = scheduler.FreshState(now)
		}
		updated = scheduler.Review(cur, grade, now, s.clock)
		states[id] = updated
		return nil
	})
	if err != nil {
		httpError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, problemView{Problem: p, State: updated})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
