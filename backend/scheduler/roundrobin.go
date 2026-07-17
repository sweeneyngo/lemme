package scheduler

import "sort"

type WeightedRoundRobin struct {
	cats    []string
	weight  map[string]float64
	current map[string]float64
	total   float64
}

func NewWeightedRoundRobin(weights map[string]float64) *WeightedRoundRobin {
	w := &WeightedRoundRobin{
		weight:  make(map[string]float64),
		current: make(map[string]float64),
	}
	for cat, weight := range weights {
		if weight <= 0 {
			continue
		}
		w.cats = append(w.cats, cat)
		w.weight[cat] = weight
		w.total += weight
	}
	sort.Strings(w.cats)
	return w
}

func (w *WeightedRoundRobin) Len() int { return len(w.cats) }

func (w *WeightedRoundRobin) Next() string {
	if len(w.cats) == 0 {
		return ""
	}
	var best string
	var bestVal float64
	first := true
	for _, cat := range w.cats {
		w.current[cat] += w.weight[cat]
		if first || w.current[cat] > bestVal {
			best, bestVal, first = cat, w.current[cat], false
		}
	}
	w.current[best] -= w.total
	return best
}

func (w *WeightedRoundRobin) Remove(cat string) {
	if _, ok := w.weight[cat]; !ok {
		return
	}
	w.total -= w.weight[cat]
	delete(w.weight, cat)
	delete(w.current, cat)
	for i, c := range w.cats {
		if c == cat {
			w.cats = append(w.cats[:i], w.cats[i+1:]...)
			break
		}
	}
}
