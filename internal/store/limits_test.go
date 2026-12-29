package store

import (
	"testing"
	"time"
)

func TestLimits(t *testing.T) {
	v := Vault{Dir: t.TempDir()}
	const account = "0a1b2c3d-0000-4000-8000-00000000000a"
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	in := Limits{Seen: now, Limits: []Limit{
		{Kind: "five_hour", Used: 82, Resets: now.Add(time.Hour)},
		{Kind: "seven_day", Used: 46, Resets: now.Add(48 * time.Hour)},
		{Kind: "spend_limit", Used: 10},
	}}
	if err := v.SetLimits(account, in); err != nil {
		t.Fatal(err)
	}
	used := func(at time.Time) (out [3]float64) {
		for i, l := range v.Limits(account).At(at) {
			out[i] = l.Used
		}
		return out
	}
	if got := used(now); got != [3]float64{82, 46, 10} {
		t.Errorf("now = %v", got)
	}
	if got := used(now.Add(time.Hour)); got != [3]float64{0, 46, 10} {
		t.Errorf("after the first reset = %v", got)
	}
	if got := v.Limits("0a1b2c3d-0000-4000-8000-00000000000b"); got.Limits != nil {
		t.Errorf("limits of an account never seen = %v", got)
	}
	for _, bad := range []string{"", "..", "../../config", account + "/x"} {
		if v.SetLimits(bad, in) == nil {
			t.Errorf("account %q was accepted as a file name", bad)
		}
	}
}

func TestBackground(t *testing.T) {
	v := Vault{Dir: t.TempDir()}
	if _, ok := v.Background(); ok {
		t.Fatal("a background switch before the first one")
	}
	now := time.Now()
	for _, c := range []struct {
		state   string
		age     time.Duration
		running bool
	}{{SwitchStarting, 0, true}, {SwitchRunning, time.Minute, true}, {SwitchRunning, time.Hour, false}, {SwitchDone, 0, false}, {SwitchFailed, 0, false}} {
		if err := v.SetBackground(Background{To: "work", State: c.state, At: now.Add(-c.age)}); err != nil {
			t.Fatal(err)
		}
		b, ok := v.Background()
		if !ok || b.To != "work" || b.Running(now, 3*time.Minute) != c.running {
			t.Errorf("%s for %s: %+v, running %v", c.state, c.age, b, !c.running)
		}
	}
}
