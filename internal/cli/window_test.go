package cli

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nyxon-tech/claude-switcher/v4/internal/ops"
)

func TestWindow(t *testing.T) {
	f := chatFixture(t)
	soon := time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	f.ok("_limits", work, `[{"kind":"five_hour","used":82,"resets":"`+soon+`"},{"kind":"seven_day","used":46}]`)
	f.ok("_limits", pers, `[{"kind":"five_hour","used":100,"resets":"`+soon+`"}]`)
	f.ok("copy", "--from", "work", "--to", "personal", "local_c1", "--yes")

	w := decode[windowState](t, f.ok("_window"))
	if w.Problem != "" || !w.SignedIn || w.Theme != "glass" || !w.Bring {
		t.Errorf("window = %+v", w)
	}
	byName := map[string]windowAccount{}
	for _, a := range w.Accounts {
		byName[a.Name] = a
	}
	if a := byName["work"]; !a.Current || a.Now != 0.18 || a.Week != 0.54 || a.Short != "18% left" || !strings.HasPrefix(a.Note, "Refills at ") || a.Last != s1 {
		t.Errorf("work = %+v", a)
	}
	if a := byName["personal"]; a.Current || a.Now != 0 || a.Week != -1 || !strings.HasPrefix(a.Short, "Used up until ") || a.Last != s3 {
		t.Errorf("personal = %+v", a)
	}

	var titles []string
	for _, c := range w.Chats {
		titles = append(titles, c.Title)
	}
	if !slices.Equal(titles, []string{persianTitle, "Design review", "Release notes"}) {
		t.Errorf("a chat two accounts have is one row: %v", titles)
	}
	if c := w.Chats[1]; len(c.Lists) != 2 || c.Project != "proj" {
		t.Errorf("copied chat = %+v", c)
	}
	if r := f.ok("chats", w.Lists[0].Ref, "--json"); !strings.Contains(r.out, w.Lists[0].Label) {
		t.Errorf("ref %q does not name its list", w.Lists[0].Ref)
	}
	if len(w.Changes) != 1 || w.Changes[0].Undone {
		t.Errorf("changes = %+v", w.Changes)
	}
}

// An account just added has no saved login yet, but it is the one in use.
func TestWindowNewAccount(t *testing.T) {
	f := chatFixture(t)
	f.ok("add", "client")
	w := decode[windowState](t, f.ok("_window"))
	last := w.Accounts[len(w.Accounts)-1]
	if last.Name != "client" || !last.Current || last.Saved || last.Note == "" {
		t.Errorf("accounts = %+v", w.Accounts)
	}
}

// A login no profile stands for is the one in use, and has no name until the person gives it one.
func TestWindowUnnamedAccount(t *testing.T) {
	f := chatFixture(t)
	const stranger, other = "33333333-3333-4333-8333-333333333333", "44444444-4444-4444-8444-444444444444"
	f.signIn(stranger, "stranger")
	f.card(stranger, "c4", s2, "Of the stranger", time.Now())
	f.card(other, "c5", s1, "Of nobody here", time.Now().Add(-time.Hour))
	w := decode[windowState](t, f.ok("_window"))
	last := w.Accounts[len(w.Accounts)-1]
	if len(w.Accounts) != 3 || last.Name != "" || !last.Current || last.Saved || last.Note == "" || last.Title != "Of the stranger" {
		t.Errorf("accounts = %+v", w.Accounts)
	}
	for _, a := range w.Accounts[:2] {
		if a.Current {
			t.Errorf("%s is not in use", a.Name)
		}
	}
	colours := map[int]bool{}
	for _, l := range w.Lists {
		colours[l.Colour] = true
		if l.SignedIn && (l.Colour != last.Colour || l.Label != "New account") {
			t.Errorf("the chats of the account in use = %+v, its card has colour %d", l, last.Colour)
		}
	}
	if len(colours) != 4 {
		t.Errorf("four accounts have %d colours", len(colours))
	}
}

// Without Claude Desktop there is nothing to show, and the window says so.
func TestWindowProblem(t *testing.T) {
	old := openEnv
	t.Cleanup(func() { openEnv = old })
	openEnv = func(ops.Options) (*ops.Env, error) { return nil, &ops.Error{Code: ops.NoInstall} }
	if w := decode[windowState](t, newFixture(t).ok("_window")); w.Problem == "" || w.Accounts == nil || w.Theme != "glass" {
		t.Errorf("window = %+v", w)
	}
}

func TestWindowUsage(t *testing.T) {
	f := chatFixture(t)
	u := decode[windowUsage](t, f.ok("_window-usage"))
	if len(u.Days) != windowDays || u.Total == "" || u.Models == nil {
		t.Errorf("usage = %+v", u)
	}
	for _, d := range u.Days {
		if d.Share < 0 || d.Share > 1 {
			t.Errorf("day %+v", d)
		}
	}
}
