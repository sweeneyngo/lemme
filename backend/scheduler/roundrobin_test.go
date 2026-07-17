package scheduler

import (
	"math"
	"testing"
)

func TestWRRProportions(t *testing.T) {
	weights := map[string]float64{"a": 3, "b": 1}
	wrr := NewWeightedRoundRobin(weights)
	counts := map[string]int{}
	const draws = 4000
	for i := 0; i < draws; i++ {
		counts[wrr.Next()]++
	}

	ratioA := float64(counts["a"]) / draws
	if math.Abs(ratioA-0.75) > 0.01 {
		t.Fatalf("a ratio = %v, want ~0.75 (counts %v)", ratioA, counts)
	}
}

func TestWRRSmoothness(t *testing.T) {

	wrr := NewWeightedRoundRobin(map[string]float64{"a": 3, "b": 1})
	var seq []string
	for i := 0; i < 8; i++ {
		seq = append(seq, wrr.Next())
	}
	for i := 1; i < len(seq); i++ {
		if seq[i] == "b" && seq[i-1] == "b" {
			t.Fatalf("two b's adjacent in %v", seq)
		}
	}
}

func TestWRRIgnoresNonPositive(t *testing.T) {
	wrr := NewWeightedRoundRobin(map[string]float64{"a": 1, "b": 0, "c": -5})
	if wrr.Len() != 1 {
		t.Fatalf("Len = %d, want 1 (only positive weights)", wrr.Len())
	}
	if got := wrr.Next(); got != "a" {
		t.Fatalf("Next = %q, want a", got)
	}
}

func TestWRRRemove(t *testing.T) {
	wrr := NewWeightedRoundRobin(map[string]float64{"a": 1, "b": 1})
	wrr.Remove("a")
	if wrr.Len() != 1 {
		t.Fatalf("Len after Remove = %d, want 1", wrr.Len())
	}
	for i := 0; i < 5; i++ {
		if got := wrr.Next(); got != "b" {
			t.Fatalf("Next after removing a = %q, want b", got)
		}
	}
	wrr.Remove("b")
	if wrr.Len() != 0 || wrr.Next() != "" {
		t.Fatal("empty WRR should return \"\"")
	}
}

func TestWRREmpty(t *testing.T) {
	wrr := NewWeightedRoundRobin(nil)
	if wrr.Len() != 0 || wrr.Next() != "" {
		t.Fatal("nil weights should yield empty WRR")
	}
}
