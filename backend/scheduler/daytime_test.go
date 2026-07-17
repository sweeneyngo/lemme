package scheduler

import (
	"testing"
	"time"
)

func TestDayStartAfterHour(t *testing.T) {
	c := DayClock{Loc: time.UTC, Hour: 8}
	now := time.Date(2026, 7, 14, 10, 0, 0, 0, time.UTC)
	got := c.DayStart(now)
	want := time.Date(2026, 7, 14, 8, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("DayStart = %v, want %v", got, want)
	}
}

func TestDayStartBeforeHourRollsBack(t *testing.T) {
	c := DayClock{Loc: time.UTC, Hour: 8}
	now := time.Date(2026, 7, 14, 6, 0, 0, 0, time.UTC)
	got := c.DayStart(now)
	want := time.Date(2026, 7, 13, 8, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("DayStart before hour = %v, want previous day %v", got, want)
	}
}

func TestDueInLandsOnBoundary(t *testing.T) {
	pst := time.FixedZone("PST", -8*60*60)
	c := DayClock{Loc: pst, Hour: 8}
	// 20:00 UTC == 12:00 PST, after the 08:00 boundary.
	now := time.Date(2026, 7, 14, 20, 0, 0, 0, time.UTC)
	due := c.DueIn(now, 1)
	inPST := due.In(pst)
	if inPST.Hour() != 8 || inPST.Minute() != 0 {
		t.Fatalf("due = %v (%v PST), want 08:00 PST", due, inPST)
	}
	if inPST.Day() != 15 {
		t.Fatalf("due day = %d, want 15 (next day)", inPST.Day())
	}
}

func TestDueInIndependentOfReviewTime(t *testing.T) {
	pst := time.FixedZone("PST", -8*60*60)
	c := DayClock{Loc: pst, Hour: 8}
	// Same PST day, two very different review times → same due boundary.
	morning := time.Date(2026, 7, 14, 17, 30, 0, 0, time.UTC) // 09:30 PST
	evening := time.Date(2026, 7, 15, 5, 0, 0, 0, time.UTC)   // 21:00 PST (still Jul 14 PST)
	if !c.DueIn(morning, 1).Equal(c.DueIn(evening, 1)) {
		t.Fatalf("due should not depend on time-of-day within the same SRS day")
	}
}
