package main

import (
	"testing"
	"time"
)

func TestNextRun(t *testing.T) {
	ist := time.FixedZone("IST", 5*3600+1800)
	for _, c := range []struct{ now, want string }{
		{"2026-12-11T01:00:00+05:30", "2026-12-11T02:30:00+05:30"},
		{"2026-12-11T02:30:00+05:30", "2026-12-12T02:30:00+05:30"},
		{"2027-03-31T23:59:00+05:30", "2027-04-01T02:30:00+05:30"}, // across the financial year
		{"2026-12-31T10:00:00+05:30", "2027-01-01T02:30:00+05:30"},
	} {
		now, _ := time.Parse(time.RFC3339, c.now)
		if got := NextRun(now.In(ist)).Format(time.RFC3339); got != c.want {
			t.Errorf("NextRun(%s) = %s, want %s", c.now, got, c.want)
		}
	}
}
