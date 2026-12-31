package store

import (
	"errors"
	"time"
	_ "time/tzdata" // so the zones don't depend on the server's files
)

// Repeat is how often a reminder comes back (#363).
type Repeat string

const (
	Never       Repeat = ""
	EveryDay    Repeat = "day"
	EveryWeek   Repeat = "week"
	Every2Weeks Repeat = "2weeks"
	EveryMonth  Repeat = "month"
	EveryYear   Repeat = "year"
)

// steps is how far apart a repeat's times are: in days or in months.
var steps = map[Repeat]struct{ days, months int }{
	EveryDay:    {days: 1},
	EveryWeek:   {days: 7},
	Every2Weeks: {days: 14},
	EveryMonth:  {months: 1},
	EveryYear:   {months: 12},
}

// Errors returned by NewSchedule.
var (
	ErrBadRepeat = errors.New("unknown repeat")
	ErrBadZone   = errors.New("unknown time zone")
)

// Schedule is when a reminder comes. Its times are worked out from the first
// one, on the clock and calendar of its time zone: 08:00 stays 08:00 when
// summer time starts or ends, and the 31st comes back after February.
type Schedule struct {
	Repeat Repeat
	first  time.Time // in the schedule's time zone
}

// NewSchedule returns the schedule that starts at first and repeats in zone,
// an IANA name such as "Europe/Stockholm". With Never, zone is not used.
func NewSchedule(rep Repeat, zone string, first time.Time) (Schedule, error) {
	if rep == Never {
		return Schedule{first: first}, nil
	}
	if _, ok := steps[rep]; !ok {
		return Schedule{}, ErrBadRepeat
	}
	// LoadLocation takes these two as UTC and the server's own zone.
	if zone == "" || zone == "Local" {
		return Schedule{}, ErrBadZone
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return Schedule{}, ErrBadZone
	}
	return Schedule{Repeat: rep, first: first.In(loc)}, nil
}

// Repeats reports whether there is more than one time.
func (s Schedule) Repeats() bool {
	return s.Repeat != Never
}

// Next returns the first time after t. s must repeat.
func (s Schedule) Next(t time.Time) time.Time {
	return s.time(s.passed(t))
}

// latest returns the last time that is not after t, or the first time when
// they are all after t. s must repeat.
func (s Schedule) latest(t time.Time) time.Time {
	return s.time(max(s.passed(t)-1, 0))
}

// passed returns how many of the times are not after t.
func (s Schedule) passed(t time.Time) int {
	if t.Before(s.first) {
		return 0
	}
	// Start at or just before the answer, however long ago the first was.
	step := steps[s.Repeat]
	n := 0
	if step.days > 0 {
		n = int(t.Sub(s.first).Hours()/24) / step.days
	} else {
		t := t.In(s.first.Location())
		n = ((t.Year()-s.first.Year())*12 + int(t.Month()-s.first.Month())) / step.months
	}
	for n = max(n-1, 0); !s.time(n).After(t); n++ {
	}
	return n
}

// time returns time number n, counted from 0. A day the month doesn't have
// becomes its last one.
func (s Schedule) time(n int) time.Time {
	if n == 0 {
		return s.first
	}
	step := steps[s.Repeat]
	year, month, day := s.first.Date()
	month += time.Month(n * step.months)
	if step.months > 0 {
		day = min(day, time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day())
	}
	hour, minute, sec := s.first.Clock()
	return time.Date(year, month, day+n*step.days, hour, minute, sec, s.first.Nanosecond(), s.first.Location())
}
