package store

import (
	"errors"
	"testing"
	"time"
)

// at is a local time in Stockholm.
func at(t *testing.T, s string) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Stockholm")
	if err != nil {
		t.Fatal(err)
	}
	at, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func schedule(t *testing.T, rep Repeat, first string) Schedule {
	t.Helper()
	// The browser sends the first time in UTC.
	s, err := NewSchedule(rep, "Europe/Stockholm", at(t, first).UTC())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSchedule_Next(t *testing.T) {
	for name, tc := range map[string]struct {
		repeat Repeat
		times  []string // the first time and those after it
	}{
		"day, over both summer time changes": {EveryDay, []string{"2027-03-27 08:00", "2027-03-28 08:00", "2027-03-29 08:00"}},
		"day, winter time":                   {EveryDay, []string{"2027-10-30 08:00", "2027-10-31 08:00", "2027-11-01 08:00"}},
		"day, just after midnight":           {EveryDay, []string{"2027-03-27 00:30", "2027-03-28 00:30", "2027-03-29 00:30"}},
		"week":                               {EveryWeek, []string{"2027-03-22 08:00", "2027-03-29 08:00", "2027-04-05 08:00"}},
		"2 weeks":                            {Every2Weeks, []string{"2027-10-18 08:00", "2027-11-01 08:00", "2027-11-15 08:00"}},
		"month on the 31st":                  {EveryMonth, []string{"2027-01-31 08:00", "2027-02-28 08:00", "2027-03-31 08:00", "2027-04-30 08:00", "2027-05-31 08:00"}},
		"month over new year":                {EveryMonth, []string{"2027-11-30 08:00", "2027-12-30 08:00", "2028-01-30 08:00", "2028-02-29 08:00", "2028-03-30 08:00"}},
		"year":                               {EveryYear, []string{"2027-06-01 08:00", "2028-06-01 08:00"}},
		"year on 29 February":                {EveryYear, []string{"2028-02-29 08:00", "2029-02-28 08:00", "2030-02-28 08:00", "2031-02-28 08:00", "2032-02-29 08:00"}},
	} {
		s := schedule(t, tc.repeat, tc.times[0])
		if got, want := s.Next(at(t, "2026-01-01 00:00")), at(t, tc.times[0]); !got.Equal(want) {
			t.Errorf("%s: before the first, next = %v, want %v", name, got, want)
		}
		for i, now := range tc.times[1:] {
			before, now := at(t, tc.times[i]), at(t, now)
			for _, after := range []time.Time{before, now.Add(-time.Second)} {
				if got := s.Next(after); !got.Equal(now) {
					t.Errorf("%s: next after %v = %v, want %v", name, after, got, now)
				}
			}
			if got := s.latest(now.Add(-time.Second)); !got.Equal(before) {
				t.Errorf("%s: latest before %v = %v, want %v", name, now, got, before)
			}
			if got := s.latest(now); !got.Equal(now) {
				t.Errorf("%s: latest at %v = %v", name, now, got)
			}
		}
	}
}

// 02:30 comes twice when summer time ends and never when it starts. Each day
// still has one time.
func TestSchedule_InTheSummerTimeChange(t *testing.T) {
	second := time.Date(2027, 10, 31, 1, 30, 0, 0, time.UTC) // the later 02:30
	s, err := NewSchedule(EveryDay, "Europe/Stockholm", second)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Next(second.Add(-time.Hour)); !got.Equal(second) {
		t.Errorf("first = %v, want the time that was picked, %v", got, second)
	}
	if got, want := s.Next(second), at(t, "2027-11-01 02:30"); !got.Equal(want) {
		t.Errorf("next = %v, want %v", got, want)
	}
	s = schedule(t, EveryDay, "2027-03-27 02:30")
	gap := s.Next(at(t, "2027-03-27 02:30"))
	if y, m, d := gap.In(at(t, "2027-03-28 12:00").Location()).Date(); y != 2027 || m != 3 || d != 28 {
		t.Errorf("on the day without a 02:30: %v", gap)
	}
	if got, want := s.Next(gap), at(t, "2027-03-29 02:30"); !got.Equal(want) {
		t.Errorf("the day after = %v, want %v", got, want)
	}
}

func TestNewSchedule_Refuses(t *testing.T) {
	now := time.Now()
	for _, zone := range []string{"", "Local", "Mars/Olympus", "../etc/passwd"} {
		if _, err := NewSchedule(EveryDay, zone, now); !errors.Is(err, ErrBadZone) {
			t.Errorf("zone %q: %v", zone, err)
		}
	}
	for _, rep := range []Repeat{"hour", "Week"} {
		if _, err := NewSchedule(rep, "Europe/Stockholm", now); !errors.Is(err, ErrBadRepeat) {
			t.Errorf("repeat %q: %v", rep, err)
		}
	}
	// A one-time reminder needs no time zone.
	if s, err := NewSchedule(Never, "", now); err != nil || s.Repeats() {
		t.Errorf("never: %+v, %v", s, err)
	}
}
