package scheduler

import "time"

type DayClock struct {
	Loc  *time.Location
	Hour int
}

func (c DayClock) DayStart(t time.Time) time.Time {
	lt := t.In(c.Loc)
	start := time.Date(lt.Year(), lt.Month(), lt.Day(), c.Hour, 0, 0, 0, c.Loc)
	if lt.Before(start) {
		start = start.AddDate(0, 0, -1)
	}
	return start
}

func (c DayClock) DueIn(now time.Time, days int) time.Time {
	return c.DayStart(now).AddDate(0, 0, days)
}
