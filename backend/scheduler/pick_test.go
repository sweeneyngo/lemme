package scheduler

import (
	"testing"
)

func mkProblems() []Problem {
	return []Problem{
		{ID: "arr1", Title: "Two Sum", Category: "Arrays", Difficulty: "Easy"},
		{ID: "arr2", Title: "3Sum", Category: "Arrays", Difficulty: "Medium"},
		{ID: "arr3", Title: "Trapping Rain", Category: "Arrays", Difficulty: "Hard"},
		{ID: "dp1", Title: "Climb Stairs", Category: "DP", Difficulty: "Easy"},
		{ID: "dp2", Title: "House Robber", Category: "DP", Difficulty: "Medium"},
		{ID: "gr1", Title: "Num Islands", Category: "Graphs", Difficulty: "Medium"},
	}
}

func TestPickTodayEmptyN(t *testing.T) {
	if got := PickToday(mkProblems(), nil, nil, 0, testNow); got != nil {
		t.Fatalf("n=0 should return nil, got %v", got)
	}
}

func TestPickTodayAllUnseenUsesWeights(t *testing.T) {
	problems := mkProblems()
	states := map[string]State{}
	weights := map[string]float64{"Arrays": 5, "DP": 1, "Graphs": 1}

	got := PickToday(problems, states, weights, 3, testNow)
	if len(got) != 3 {
		t.Fatalf("got %d picks, want 3", len(got))
	}

	if got[0].Category != "Arrays" {
		t.Fatalf("first pick category = %q, want Arrays", got[0].Category)
	}
}

func TestPickTodayDueBeatsUnseen(t *testing.T) {
	problems := mkProblems()

	states := map[string]State{
		"dp2": {Reps: 2, Ease: 2.5, Interval: 6, Due: testNow.AddDate(0, 0, -3), LastReviewed: testNow.AddDate(0, 0, -9)},
	}
	weights := map[string]float64{"Arrays": 5, "DP": 1, "Graphs": 1}

	got := PickToday(problems, states, weights, 2, testNow)
	if len(got) != 2 {
		t.Fatalf("got %d picks, want 2", len(got))
	}
	if got[0].ID != "dp2" {
		t.Fatalf("first pick = %q, want dp2 (the due item)", got[0].ID)
	}
}

func TestPickTodayMostOverdueFirst(t *testing.T) {
	problems := mkProblems()
	states := map[string]State{
		"arr1": {Reps: 1, Ease: 2.5, Interval: 1, Due: testNow.AddDate(0, 0, -1), LastReviewed: testNow.AddDate(0, 0, -2)},
		"arr2": {Reps: 1, Ease: 2.5, Interval: 1, Due: testNow.AddDate(0, 0, -5), LastReviewed: testNow.AddDate(0, 0, -6)},
		"dp1":  {Reps: 1, Ease: 2.5, Interval: 1, Due: testNow.AddDate(0, 0, -3), LastReviewed: testNow.AddDate(0, 0, -4)},
	}
	got := PickToday(problems, states, nil, 3, testNow)
	want := []string{"arr2", "dp1", "arr1"}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("pick %d = %q, want %q (order %v)", i, got[i].ID, id, want)
		}
	}
}

func TestPickTodayNotYetDueExcluded(t *testing.T) {
	problems := mkProblems()
	states := map[string]State{

		"arr1": {Reps: 1, Ease: 2.5, Interval: 10, Due: testNow.AddDate(0, 0, 5), LastReviewed: testNow},
	}
	got := PickToday(problems, states, map[string]float64{"Arrays": 1, "DP": 1, "Graphs": 1}, 6, testNow)
	for _, p := range got {
		if p.ID == "arr1" {
			t.Fatal("arr1 is not due yet and was already seen; must not be picked")
		}
	}

	if len(got) != 5 {
		t.Fatalf("got %d picks, want 5 available unseen", len(got))
	}
}

func TestPickTodayCapsAtAvailable(t *testing.T) {
	problems := mkProblems()
	got := PickToday(problems, nil, map[string]float64{"Arrays": 1, "DP": 1, "Graphs": 1}, 100, testNow)
	if len(got) != len(problems) {
		t.Fatalf("got %d, want all %d when n exceeds pool", len(got), len(problems))
	}

	seen := map[string]bool{}
	for _, p := range got {
		if seen[p.ID] {
			t.Fatalf("duplicate pick %q", p.ID)
		}
		seen[p.ID] = true
	}
}

func TestPickTodayEmptyCategoryWeightSkipped(t *testing.T) {
	problems := mkProblems()

	weights := map[string]float64{"Arrays": 1, "DP": 1, "Graphs": 1, "Trees": 10}
	got := PickToday(problems, nil, weights, 6, testNow)
	if len(got) != len(problems) {
		t.Fatalf("got %d, want %d (phantom category must be skipped)", len(got), len(problems))
	}
}
