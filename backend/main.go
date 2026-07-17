package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"lemme/scheduler"
)

func main() {
	path := envOr("LEMME_DATA", "problems.json")
	addr := envOr("LEMME_ADDR", ":8080")

	store := NewStore(path)
	if err := seed(store, Problems, time.Now()); err != nil {
		log.Fatalf("seed: %v", err)
	}

	weights := CategoryWeights(Problems, CategoryPopularity)
	srv := newServer(store, Problems, weights, dayClock)

	corsOrigin := os.Getenv("LEMME_CORS_ORIGIN")
	if corsOrigin == "" {
		log.Print("cors: disabled (LEMME_CORS_ORIGIN unset)")
	} else {
		log.Printf("cors: allowing %q", corsOrigin)
	}
	handler := withCORS(corsOrigin, srv.routes())

	log.Printf("lemme: %d problems, serving on %s (data: %s)", len(Problems), addr, path)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}

func seed(store *Store, problems []scheduler.Problem, now time.Time) error {
	states, err := store.Load()
	if err != nil {
		return err
	}
	added := false
	for _, p := range problems {
		if _, ok := states[p.ID]; !ok {
			states[p.ID] = scheduler.FreshState(now)
			added = true
		}
	}
	if !added {
		return nil
	}
	return store.Save(states)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
