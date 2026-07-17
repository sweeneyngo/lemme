package scheduler

import (
	"math"
	"testing"
	"time"
)

var testNow = time.Date(2026, 7, 14, 12, 0, 0, 0, time.UTC)

var testClock = DayClock{Loc: time.UTC, Hour: 0}

func approx(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestFreshState(t *testing.T) {
	s := FreshState(testNow)
	if s.Reps != 0 || s.Interval != 0 {
		t.Fatalf("fresh reps/interval = %d/%d, want 0/0", s.Reps, s.Interval)
	}
	if !approx(s.Ease, DefaultEase) {
		t.Fatalf("fresh ease = %v, want %v", s.Ease, DefaultEase)
	}
	if s.Seen() {
		t.Fatal("fresh state should not be Seen()")
	}
	if !s.Due.Equal(testNow) {
		t.Fatalf("fresh due = %v, want %v", s.Due, testNow)
	}
}

func TestReviewIntervalProgression(t *testing.T) {
	s := FreshState(testNow)

	s = Review(s, Good, testNow, testClock)
	if s.Interval != 1 || s.Reps != 1 {
		t.Fatalf("rep1 interval/reps = %d/%d, want 1/1", s.Interval, s.Reps)
	}
	if !s.Due.Equal(testClock.DueIn(testNow, 1)) {
		t.Fatalf("rep1 due = %v, want day-boundary +1", s.Due)
	}
	if !s.Seen() {
		t.Fatal("state should be Seen() after a review")
	}

	s = Review(s, Good, s.Due, testClock)
	if s.Interval != 6 || s.Reps != 2 {
		t.Fatalf("rep2 interval/reps = %d/%d, want 6/2", s.Interval, s.Reps)
	}

	prevInterval, prevEase := s.Interval, s.Ease
	s = Review(s, Good, s.Due, testClock)
	want := int(math.Round(float64(prevInterval) * prevEase))
	if s.Interval != want {
		t.Fatalf("rep3 interval = %d, want %d", s.Interval, want)
	}
}

func TestReviewEaseUpdate(t *testing.T) {
	s := FreshState(testNow)

	s = Review(s, Good, testNow, testClock)
	if !approx(s.Ease, 2.5) {
		t.Fatalf("ease after Good = %v, want 2.5", s.Ease)
	}

	s2 := Review(FreshState(testNow), Easy, testNow, testClock)
	if !approx(s2.Ease, 2.6) {
		t.Fatalf("ease after Easy = %v, want 2.6", s2.Ease)
	}

	s3 := Review(FreshState(testNow), Hard, testNow, testClock)
	if !approx(s3.Ease, 2.36) {
		t.Fatalf("ease after Hard = %v, want 2.36", s3.Ease)
	}
}

func TestReviewLapseResets(t *testing.T) {
	s := FreshState(testNow)
	s = Review(s, Good, testNow, testClock)
	s = Review(s, Good, s.Due, testClock)
	s = Review(s, Forgot, s.Due, testClock)
	if s.Reps != 0 {
		t.Fatalf("reps after Forgot = %d, want 0", s.Reps)
	}
	if s.Interval != 1 {
		t.Fatalf("interval after Forgot = %d, want 1", s.Interval)
	}
	if !s.Due.Equal(testClock.DueIn(s.LastReviewed, 1)) {
		t.Fatalf("due after Forgot should be day-boundary +1")
	}
}

func TestReviewEaseFloor(t *testing.T) {
	s := FreshState(testNow)
	for i := 0; i < 20; i++ {
		s = Review(s, Forgot, s.Due, testClock)
	}
	if s.Ease < MinEase {
		t.Fatalf("ease = %v, must not drop below %v", s.Ease, MinEase)
	}
}

func TestReviewIsPure(t *testing.T) {
	s := FreshState(testNow)
	before := s
	_ = Review(s, Good, testNow, testClock)
	if s != before {
		t.Fatal("Review mutated its input state")
	}
}
