package ops

import (
	"testing"
	"time"

	"github.com/nyxon-tech/claude-switcher/v4/internal/store"
)

func TestLeft(t *testing.T) {
	now := time.Date(2026, 9, 29, 12, 0, 0, 0, time.Local)
	soon, later := now.Add(2*time.Hour), now.Add(50*time.Hour)
	five := func(used float64) store.Limit { return store.Limit{Kind: "five_hour", Used: used, Resets: soon} }
	week := func(used float64) store.Limit { return store.Limit{Kind: "seven_day", Used: used, Resets: later} }
	for _, c := range []struct {
		limits []store.Limit
		text   string
		least  float64
	}{
		{nil, "", 100},
		{[]store.Limit{five(82), week(46)}, "18% left · 54% this week", 18},
		{[]store.Limit{five(100), week(46)}, "used up until 14:00", 0},
		{[]store.Limit{five(100), week(99.6)}, "used up until Thu 14:00", 0}, // the later of the two
		{[]store.Limit{{Kind: "five_hour", Used: 100}}, "0% left", 0},        // no telling when
		{[]store.Limit{{Kind: "spend_limit", Used: 100}}, "", 100},
	} {
		text, least := Left(c.limits, now)
		if text != c.text || least < c.least || least > c.least+0.5 {
			t.Errorf("Left(%v) = %q, %v, want %q, %v", c.limits, text, least, c.text, c.least)
		}
	}
}
