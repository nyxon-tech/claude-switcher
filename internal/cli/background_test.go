package cli

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nyxon-tech/claude-switcher/v4/internal/store"
)

// background makes background switches run inside the test, once the command that asked for one
// has returned. It returns what was asked to start.
func background(t *testing.T, f *fixture) *[]string {
	oldStart, oldSettle, oldWait := startOutside, settle, closingWait
	t.Cleanup(func() { startOutside, settle, closingWait = oldStart, oldSettle, oldWait })
	settle, closingWait = 0, 50*time.Millisecond
	var asked []string
	startOutside = func(_ string, args ...string) error { asked = args; return nil }
	return &asked
}

func vaultOf(f *fixture) store.Vault { return store.Vault{Dir: f.vault} }

func TestSwitchInBackground(t *testing.T) {
	f := chatFixture(t)
	asked := background(t, f)
	d := &fakeDesktop{running: true, quits: true}
	withDesktop(t, d)

	r := f.ok("switch", "personal", "--background", "--bring", s1, "--json")
	if got := decode[map[string]any](t, r); got["background"] != true || got["profile"] != "personal" {
		t.Errorf("answer = %v", got)
	}
	if !d.running || d.launches != 0 {
		t.Fatal("the command touched Claude Desktop itself")
	}
	if b, _ := vaultOf(f).Background(); b.State != store.SwitchStarting || b.To != "personal" {
		t.Errorf("before it runs: %+v", b)
	}
	if r := f.run("switch", "personal", "--background"); r.code == 0 {
		t.Error("a second background switch started on top of the first")
	}

	f.ok(*asked...)
	if b, _ := vaultOf(f).Background(); b.State != store.SwitchDone || b.Error != "" {
		t.Errorf("afterwards: %+v", b)
	}
	if got := vaultOf(f).Current(); got != "personal" {
		t.Errorf("in use = %q", got)
	}
	if d.launches != 1 || d.forced != 0 {
		t.Errorf("launched %d times, forced %d times", d.launches, d.forced)
	}
	chats := f.ok("chats", "personal", "--json").out
	if !strings.Contains(chats, s1) || strings.Contains(chats, s2) {
		t.Errorf("only the chat it was asked from comes along:\n%s", chats)
	}
}

func TestBackgroundSwitchRefused(t *testing.T) {
	f := chatFixture(t)
	asked := background(t, f)
	if r := f.run("switch", "nobody", "--background"); r.code != exitNotFound {
		t.Errorf("switching to nobody: exit %d", r.code)
	}
	if r := f.ok("switch", "work", "--background", "--json"); decode[map[string]any](t, r)["changed"] != false {
		t.Errorf("switching to the account in use: %s", r.out)
	}
	if *asked != nil {
		t.Fatalf("started %q", *asked)
	}

	startOutside = func(string, ...string) error { return errors.New("blocked by policy") }
	if r := f.run("switch", "personal", "--background"); r.code == 0 || !strings.Contains(r.err, "blocked by policy") {
		t.Errorf("exit %d: %s", r.code, r.err)
	}
	if b, _ := vaultOf(f).Background(); b.State != store.SwitchFailed || !strings.Contains(b.Error, "blocked by policy") {
		t.Errorf("status = %+v", b)
	}
}

// TestBringNowhere: the other account never opened the Code tab, so there is no list to put the
// chat in. The switch still happens.
func TestBringNowhere(t *testing.T) {
	f := newFixture(t)
	f.signIn(work, "work")
	f.ok("save", "work")
	f.ok("add", "personal")
	f.signIn(pers, "personal")
	f.ok("switch", "work")
	f.card(work, "c1", s1, "Design review", time.Now())
	f.ok("switch", "personal", "--bring", s1)
	if got := vaultOf(f).Current(); got != "personal" {
		t.Errorf("in use = %q", got)
	}
}

// TestBackgroundSwitchFails: nobody watches it, so the reason is on record and Desktop is back.
func TestBackgroundSwitchFails(t *testing.T) {
	f := chatFixture(t)
	background(t, f)
	before := hash(f.data)

	refuses := &fakeDesktop{running: true}
	withDesktop(t, refuses)
	if r := f.run(switchNowCommand, "personal"); r.code != exitRefused || refuses.launches != 0 {
		t.Errorf("Desktop refused to quit: exit %d, launched %d times", r.code, refuses.launches)
	}
	if b, _ := vaultOf(f).Background(); b.State != store.SwitchFailed || b.Error == "" {
		t.Errorf("status = %+v", b)
	}

	d := &fakeDesktop{running: true, quits: true}
	withDesktop(t, d)
	if r := f.run(switchNowCommand, "nobody"); r.code != exitNotFound || d.launches != 1 {
		t.Errorf("profile gone: exit %d, launched %d times", r.code, d.launches)
	}
	if hash(f.data) != before {
		t.Error("a failed switch changed Claude's data")
	}
}

func TestLimitsOfEveryAccount(t *testing.T) {
	f := chatFixture(t)
	soon := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	f.ok("_limits", work, `[{"kind":"five_hour","used":82,"resets":"`+soon+`"},{"kind":"seven_day","used":46}]`)
	f.ok("_limits", pers, `[{"kind":"five_hour","used":100,"resets":"2020-01-01T00:00:00Z"}]`)
	if r := f.run("_limits", filepath.Join("..", "x"), `[]`); r.code == 0 {
		t.Error("a path was accepted as an account id")
	}
	if out := f.ok("list").out; !strings.Contains(out, "18% left · 54% this week") || !strings.Contains(out, "100% left") {
		t.Errorf("the list says what is left:\n%s", out)
	}
	got := map[string][]float64{}
	for _, p := range decode[struct{ Profiles []profileJSON }](t, f.ok("list", "--json")).Profiles {
		for _, l := range p.Limits {
			got[p.Name] = append(got[p.Name], l.Used)
		}
	}
	if !slices.Equal(got["work"], []float64{82, 46}) || !slices.Equal(got["personal"], []float64{0}) {
		t.Errorf("used = %v", got)
	}
}
