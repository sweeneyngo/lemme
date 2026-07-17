package scheduler

import (
	"math"
	"time"
)

const (
	DefaultEase = 2.5
	MinEase     = 1.3
)

func FreshState(now time.Time) State {
	return State{
		Interval:     0,
		Ease:         DefaultEase,
		Reps:         0,
		Due:          now,
		LastReviewed: time.Time{},
	}
}

func Review(s State, grade Grade, now time.Time, clock DayClock) State {
	q := float64(grade)

	ease := s.Ease + (0.1 - (5-q)*(0.08+(5-q)*0.02))
	if ease < MinEase {
		ease = MinEase
	}

	var interval, reps int
	if grade < Hard {
		reps = 0
		interval = 1
	} else {
		reps = s.Reps + 1
		switch reps {
		case 1:
			interval = 1
		case 2:
			interval = 6
		default:
			interval = int(math.Round(float64(s.Interval) * ease))
			if interval < 1 {
				interval = 1
			}
		}
	}

	return State{
		Interval:     interval,
		Ease:         ease,
		Reps:         reps,
		Due:          clock.DueIn(now, interval),
		LastReviewed: now,
	}
}
