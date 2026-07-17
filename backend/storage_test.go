package main

import (
	"path/filepath"
	"testing"
	"time"

	"lemme/scheduler"
)

func TestStoreLoadMissingReturnsEmpty(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "nope.json"))
	states, err := s.Load()
	if err != nil {
		t.Fatalf("Load missing: %v", err)
	}
	if len(states) != 0 {
		t.Fatalf("missing file should yield empty map, got %d", len(states))
	}
}

func TestStoreSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "problems.json")
	s := NewStore(path)
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.UTC)

	in := map[string]scheduler.State{
		"a": scheduler.Review(scheduler.FreshState(now), scheduler.Good, now, dayClock),
		"b": scheduler.FreshState(now),
	}
	if err := s.Save(in); err != nil {
		t.Fatalf("Save: %v", err)
	}
	out, err := s.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(out) != 2 || out["a"].Reps != 1 || !out["b"].Due.Equal(now) {
		t.Fatalf("round trip mismatch: %+v", out)
	}
}

func TestStoreUpdateAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "problems.json")
	s := NewStore(path)
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.UTC)

	err := s.Update(func(states map[string]scheduler.State) error {
		states["x"] = scheduler.FreshState(now)
		return nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	out, _ := s.Load()
	if _, ok := out["x"]; !ok {
		t.Fatal("Update did not persist")
	}
}

func TestSeedAddsMissingOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "problems.json")
	s := NewStore(path)
	now := time.Date(2026, 7, 14, 12, 0, 0, 0, time.UTC)

	reviewed := scheduler.Review(scheduler.FreshState(now), scheduler.Good, now, dayClock)
	if err := s.Save(map[string]scheduler.State{Problems[0].ID: reviewed}); err != nil {
		t.Fatal(err)
	}
	if err := seed(s, Problems, now); err != nil {
		t.Fatalf("seed: %v", err)
	}
	out, _ := s.Load()
	if len(out) != len(Problems) {
		t.Fatalf("seed produced %d states, want %d", len(out), len(Problems))
	}
	if out[Problems[0].ID].Reps != 1 {
		t.Fatal("seed clobbered an existing reviewed state")
	}
}
