package main

import "lemme/scheduler"

func difficultyScore(difficulty string) float64 {
	switch difficulty {
	case "Easy":
		return 1
	case "Medium":
		return 2
	case "Hard":
		return 3
	default:
		return 0
	}
}

func CategoryWeights(problems []scheduler.Problem, popularity map[string]float64) map[string]float64 {
	sum := make(map[string]float64)
	count := make(map[string]int)
	for _, p := range problems {
		sum[p.Category] += difficultyScore(p.Difficulty)
		count[p.Category]++
	}

	raw := make(map[string]float64, len(count))
	var total float64
	for cat, n := range count {
		if n == 0 {
			continue
		}
		avgDifficulty := sum[cat] / float64(n)
		pop, ok := popularity[cat]
		if !ok {
			pop = 1.0
		}
		r := avgDifficulty * pop
		raw[cat] = r
		total += r
	}

	weights := make(map[string]float64, len(raw))
	if total == 0 {
		return weights
	}
	for cat, r := range raw {
		weights[cat] = r / total
	}
	return weights
}
