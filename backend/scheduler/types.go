package scheduler

import "time"

type Problem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Category   string `json:"category"`
	Difficulty string `json:"difficulty"`
	URL        string `json:"url"`
}

type State struct {
	Interval     int       `json:"interval"`
	Ease         float64   `json:"ease"`
	Reps         int       `json:"reps"`
	Due          time.Time `json:"due"`
	LastReviewed time.Time `json:"lastReviewed"`
}

func (s State) Seen() bool { return !s.LastReviewed.IsZero() }

func (s State) DueBy(now time.Time) bool {
	return s.Seen() && !s.Due.After(now)
}

type Grade int

const (
	Forgot Grade = 0
	Hard   Grade = 3
	Good   Grade = 4
	Easy   Grade = 5
)
