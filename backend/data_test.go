package main

import (
	"math"
	"testing"
)

func TestProblemsCount(t *testing.T) {
	if len(Problems) != 150 {
		t.Fatalf("len(Problems) = %d, want 150", len(Problems))
	}
}

func TestProblemsUniqueIDs(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Problems {
		if p.ID == "" || p.Title == "" || p.Category == "" || p.URL == "" {
			t.Fatalf("problem %+v has an empty field", p)
		}
		if seen[p.ID] {
			t.Fatalf("duplicate problem ID %q", p.ID)
		}
		seen[p.ID] = true
	}
}

func TestDifficultyDistribution(t *testing.T) {
	got := map[string]int{}
	for _, p := range Problems {
		got[p.Difficulty]++
	}

	want := map[string]int{"Easy": 28, "Medium": 101, "Hard": 21}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("difficulty %s = %d, want %d", k, got[k], v)
		}
	}
}

func TestCategoryCounts(t *testing.T) {
	got := map[string]int{}
	for _, p := range Problems {
		got[p.Category]++
	}
	want := map[string]int{
		"Arrays & Hashing": 9, "Two Pointers": 5, "Sliding Window": 6, "Stack": 6,
		"Binary Search": 7, "Linked List": 11, "Trees": 15, "Heap / Priority Queue": 7,
		"Backtracking": 10, "Tries": 3, "Graphs": 13, "Advanced Graphs": 6,
		"1-D Dynamic Programming": 12, "2-D Dynamic Programming": 11, "Greedy": 8,
		"Intervals": 6, "Math & Geometry": 8, "Bit Manipulation": 7,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d categories, want %d", len(got), len(want))
	}
	for cat, n := range want {
		if got[cat] != n {
			t.Fatalf("category %q count = %d, want %d", cat, got[cat], n)
		}
	}
}

func TestCategoryPopularityCoversAllCategories(t *testing.T) {
	cats := map[string]bool{}
	for _, p := range Problems {
		cats[p.Category] = true
	}
	for cat := range cats {
		if _, ok := CategoryPopularity[cat]; !ok {
			t.Fatalf("category %q missing from CategoryPopularity", cat)
		}
	}

	for cat := range CategoryPopularity {
		if !cats[cat] {
			t.Fatalf("CategoryPopularity has stray category %q", cat)
		}
	}
}

func TestCategoryWeightsSumToOne(t *testing.T) {
	w := CategoryWeights(Problems, CategoryPopularity)
	if len(w) != 18 {
		t.Fatalf("got %d weights, want 18", len(w))
	}
	var sum float64
	for cat, v := range w {
		if v <= 0 {
			t.Fatalf("weight for %q = %v, must be positive", cat, v)
		}
		sum += v
	}
	if math.Abs(sum-1.0) > 1e-9 {
		t.Fatalf("weights sum = %v, want 1.0", sum)
	}
}

func TestCategoryWeightsFallbackPopularity(t *testing.T) {

	w := CategoryWeights(Problems, map[string]float64{})
	var sum float64
	for _, v := range w {
		sum += v
	}
	if math.Abs(sum-1.0) > 1e-9 {
		t.Fatalf("fallback weights sum = %v, want 1.0", sum)
	}
}
