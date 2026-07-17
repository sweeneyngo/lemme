package scheduler

import (
	"sort"
	"time"
)

func PickToday(all []Problem, states map[string]State, weights map[string]float64, n int, now time.Time) []Problem {
	if n <= 0 {
		return nil
	}

	var due []Problem
	for _, p := range all {
		if st, ok := states[p.ID]; ok && st.DueBy(now) {
			due = append(due, p)
		}
	}
	sort.SliceStable(due, func(i, j int) bool {
		di := states[due[i].ID].Due
		dj := states[due[j].ID].Due
		if di.Equal(dj) {
			return due[i].ID < due[j].ID
		}
		return di.Before(dj)
	})

	out := make([]Problem, 0, n)
	for _, p := range due {
		if len(out) >= n {
			return out
		}
		out = append(out, p)
	}

	unseen := make(map[string][]Problem)
	for _, p := range all {
		st, ok := states[p.ID]
		if ok && st.Seen() {
			continue
		}
		unseen[p.Category] = append(unseen[p.Category], p)
	}
	for cat := range unseen {
		sort.SliceStable(unseen[cat], func(i, j int) bool {
			return unseen[cat][i].ID < unseen[cat][j].ID
		})
	}

	wrr := NewWeightedRoundRobin(weights)
	for len(out) < n && wrr.Len() > 0 {
		cat := wrr.Next()
		queue := unseen[cat]
		if len(queue) == 0 {
			wrr.Remove(cat)
			continue
		}
		out = append(out, queue[0])
		unseen[cat] = queue[1:]
	}

	return out
}
