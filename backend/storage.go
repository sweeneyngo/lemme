package main

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"lemme/scheduler"
)

type Store struct {
	mu   sync.Mutex
	path string
}

func NewStore(path string) *Store { return &Store{path: path} }

func (s *Store) Load() (map[string]scheduler.State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

func (s *Store) loadLocked() (map[string]scheduler.State, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]scheduler.State{}, nil
	}
	if err != nil {
		return nil, err
	}
	states := map[string]scheduler.State{}
	if len(data) == 0 {
		return states, nil
	}
	if err := json.Unmarshal(data, &states); err != nil {
		return nil, err
	}
	return states, nil
}

func (s *Store) saveLocked(states map[string]scheduler.State) error {
	data, err := json.MarshalIndent(states, "", "  ")
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Save(states map[string]scheduler.State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(states)
}

func (s *Store) Update(mutate func(map[string]scheduler.State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	states, err := s.loadLocked()
	if err != nil {
		return err
	}
	if err := mutate(states); err != nil {
		return err
	}
	return s.saveLocked(states)
}
