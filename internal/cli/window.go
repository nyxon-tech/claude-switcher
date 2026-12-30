package cli

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/nyxon-tech/claude-switcher/v4/internal/i18n"
	"github.com/nyxon-tech/claude-switcher/v4/internal/ops"
	"github.com/nyxon-tech/claude-switcher/v4/internal/platform"
	"github.com/nyxon-tech/claude-switcher/v4/internal/rtl"
	"github.com/nyxon-tech/claude-switcher/v4/internal/store"
	"github.com/nyxon-tech/claude-switcher/v4/internal/transcript"
)

// The window (window/, written in Blood) reads and changes nothing of Claude's itself: it draws
// what the commands here print and runs the same commands people type for everything else. They
// hand it finished words, so times, counts and sizes read the same in the terminal and the window.
func (a *app) windowCommands() []*cobra.Command {
	return []*cobra.Command{
		{Use: "_window", Hidden: true, Args: nargs(0, 0), RunE: a.windowState},
		{Use: "_window-usage", Hidden: true, Args: nargs(0, 0), RunE: a.windowUsage},
	}
}

// windowProtocol changes when a window of another version could misread what these print.
const windowProtocol = 1

type windowState struct {
	Protocol int             `json:"protocol"`
	Version  string          `json:"version"`
	Problem  string          `json:"problem"` // why there is nothing to show, "" when there is
	Running  bool            `json:"running"` // Desktop is open: a switch closes it first
	SignedIn bool            `json:"signedIn"`
	Accounts []windowAccount `json:"accounts"`
	Lists    []windowList    `json:"lists"`
	Chats    []windowChat    `json:"chats"` // newest first
	Changes  []windowChange  `json:"changes"`
	Theme    string          `json:"theme"`
	Look     string          `json:"look"`
	Bring    bool            `json:"bring"`
	Exports  string          `json:"exports"` // the folder exported chats go to
	Dark     bool            `json:"dark"`    // how the system is set up
	Still    bool            `json:"still"`
	Solid    bool            `json:"solid"`
}

type windowAccount struct {
	Name    string  `json:"name"`
	Colour  int     `json:"colour"` // its own, from 0
	Current bool    `json:"current"`
	Saved   bool    `json:"saved"`
	Now     float64 `json:"now"` // what is left of its limits, 0 to 1; -1 when never seen
	Week    float64 `json:"week"`
	Short   string  `json:"short"` // see windowWords
	Note    string  `json:"note"`
	Last    string  `json:"last"` // the session of the chat used last, for --bring
	Title   string  `json:"title"`
}

type windowList struct {
	Label    string `json:"label"`
	Ref      string `json:"ref"`    // names it on the command line
	Colour   int    `json:"colour"` // of its account's card, or one of its own when there is no card
	SignedIn bool   `json:"signedIn"`
	Chats    int    `json:"chats"`
}

type windowChat struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Project string `json:"project"`
	When    string `json:"when"`
	Find    string `json:"find"`  // what a search looks through, see rtl.Fold
	Lists   []int  `json:"lists"` // indexes into Lists: the accounts that have it, the newest copy first
	Faded   bool   `json:"faded"`
	Lost    bool   `json:"lost"` // its history is gone from this computer
}

type windowChange struct {
	Summary string `json:"summary"`
	When    string `json:"when"`
	Undone  bool   `json:"undone"`
}

func (a *app) windowState(*cobra.Command, []string) error {
	look := platform.SystemLook()
	s := windowState{Protocol: windowProtocol, Version: a.build.Version,
		Accounts: []windowAccount{}, Lists: []windowList{}, Chats: []windowChat{}, Changes: []windowChange{},
		Theme: a.settings.WindowTheme, Look: a.settings.WindowLook, Bring: a.settings.WindowBring,
		Exports: platform.Downloads(), Dark: look.Dark, Still: look.Still, Solid: look.Solid}
	if err := a.fillWindow(&s); err != nil {
		s.Problem = err.Error() // the window has a place to say it
	}
	return a.json(s)
}

func (a *app) fillWindow(s *windowState) error {
	env, err := a.open()
	if err != nil {
		return err
	}
	st, err := env.Status()
	if err != nil {
		return err
	}
	now := time.Now()
	s.Running, s.SignedIn = st.Running, st.Account != ""

	for _, l := range st.Lists {
		label := l.Label
		if l.SignedIn && len(l.Profiles) == 0 { // its card is called this, until it has a name
			label = i18n.T("window.new")
		}
		s.Lists = append(s.Lists, windowList{Label: label, Ref: l.Account + "/" + l.Org, SignedIn: l.SignedIn, Chats: l.Chats})
	}
	chats, err := env.Chats(st.Lists...)
	if err != nil {
		return err
	}
	last := map[string]ops.Chat{} // by account, the newest one there is something to go on with
	row := map[string]int{}       // by chat id
	for _, c := range chats {
		if _, ok := last[c.List.Account]; !ok && c.HasHistory && !c.Archived {
			last[c.List.Account] = c
		}
		list := slices.IndexFunc(st.Lists, func(l ops.List) bool { return l.Dir == c.List.Dir })
		if i, ok := row[c.ID]; ok { // an older copy of the same chat in another account
			s.Chats[i].Lists = append(s.Chats[i].Lists, list)
			continue
		}
		row[c.ID] = len(s.Chats)
		title, project := cmp.Or(c.Title, i18n.T("cli.chats.untitled")), transcript.Folder(c.Cwd)
		s.Chats = append(s.Chats, windowChat{ID: c.ID, Title: title, Project: project, When: ago(c.Last, now),
			Find: rtl.Fold(title + " " + project), Lists: []int{list}, Faded: c.Archived, Lost: !c.HasHistory})
	}

	for _, p := range st.Profiles {
		acc := windowAccount{Name: p.Name, Current: p.Current, Saved: true, Now: left(p.Limits, "five_hour"), Week: left(p.Limits, "seven_day"),
			Last: last[p.Account].Session, Title: last[p.Account].Title}
		acc.Short, acc.Note = windowWords(p, now)
		s.Accounts = append(s.Accounts, acc)
	}
	if _, saved := env.Vault.Find(st.Current); !saved && (st.Current != "" || s.SignedIn && len(s.Accounts) > 0) {
		note := "window.unsaved"
		if st.Current == "" { // signed in with no name for it: nothing would save it, so a switch refuses
			note = "window.unnamed"
		}
		s.Accounts = append(s.Accounts, windowAccount{Name: st.Current, Current: true, Now: -1, Week: -1, Note: i18n.T(note),
			Last: last[st.Account].Session, Title: last[st.Account].Title})
	}

	paintWindow(s, st, env.Vault)

	changes, err := env.History()
	for _, j := range changes {
		s.Changes = append(s.Changes, windowChange{Summary: j.Summary, When: i18n.Ago(j.At, now), Undone: j.Undone})
	}
	return err
}

// paintWindow gives every account its colour, on its card and on its chats. Accounts that have
// chats here but no card get one too, so that they can be told apart.
func paintWindow(s *windowState, st ops.Status, vault store.Vault) {
	var names []string
	card := map[string]int{} // by account id, its place in names
	for _, acc := range s.Accounts {
		names = append(names, acc.Name)
	}
	for i, p := range st.Profiles {
		card[p.Account] = i
	}
	if _, known := card[st.Account]; !known && len(s.Accounts) > len(st.Profiles) {
		card[st.Account] = len(st.Profiles) // the one in use, not saved yet
	}
	for _, l := range st.Lists {
		if _, known := card[l.Account]; !known {
			card[l.Account] = len(names)
			names = append(names, l.Account)
		}
	}
	colours := vault.Colours(names)
	for i := range s.Accounts {
		s.Accounts[i].Colour = colours[i]
	}
	for i, l := range st.Lists {
		s.Lists[i].Colour = colours[card[l.Account]]
	}
}

// left is how much of one limit is there, 0 to 1, or -1 when nobody has seen it yet.
func left(limits []store.Limit, kind string) float64 {
	i := slices.IndexFunc(limits, func(l store.Limit) bool { return l.Kind == kind })
	if i < 0 {
		return -1
	}
	return limits[i].Left() / 100
}

// windowWords is what a card says about an account: a few words while it waits in the stack, and
// a line under its name while it is in use.
func windowWords(p ops.Profile, now time.Time) (short, note string) {
	chats := i18n.T("count.chats", "n", p.Chats)
	_, least := ops.Left(p.Limits, now)
	short, note = chats, chats
	if len(p.Limits) > 0 {
		short = i18n.T("window.left", "n", int(math.Round(least)))
	}
	var next, back time.Time // when the short limit refills, and until when the account is out
	for _, l := range p.Limits {
		if l.Kind == "five_hour" {
			next = l.Resets
		}
		if (l.Kind == "five_hour" || l.Kind == "seven_day") && l.Left() < 1 && l.Resets.After(back) {
			back = l.Resets
		}
	}
	switch {
	case !back.IsZero():
		short = i18n.T("window.until", "time", i18n.Clock(back.Local(), now))
		note = short
	case !next.IsZero():
		note = i18n.T("window.refills", "time", i18n.Clock(next.Local(), now))
	}
	return short, note
}

type windowUsage struct {
	Total    string        `json:"total"`
	Sessions string        `json:"sessions"`
	Days     []windowShare `json:"days"` // of output, oldest first; shares are of the busiest day
	Models   []windowShare `json:"models"`
	Projects []windowShare `json:"projects"`
}

type windowShare struct {
	Name   string  `json:"name"`
	Amount string  `json:"amount"`
	Share  float64 `json:"share"`
}

const (
	windowDays = 30
	windowRows = 5 // models and projects
)

func (a *app) windowUsage(*cobra.Command, []string) error {
	env, err := a.open()
	if err != nil {
		return err
	}
	stats, err := env.Usage(func(int, int) {})
	if err != nil {
		return err
	}
	var all transcript.Usage
	for _, u := range stats.ByModel {
		all = all.Add(u)
	}
	total := i18n.T("window.usage.none")
	if all.Total() > 0 {
		total = i18n.Compact(all.Total())
	}
	return a.json(windowUsage{Total: total, Sessions: i18n.T("count.sessions", "n", stats.Sessions),
		Days: windowChart(stats.ByDay, time.Now()),
		Models: windowShares(stats.ByModel, all.Total(), func(id string) string {
			name := transcript.ModelName(id)
			return strings.ToUpper(name[:1]) + name[1:] // ids are ASCII
		}),
		Projects: windowShares(stats.ByProject, all.Total(), transcript.Folder)})
}

func windowChart(byDay map[string]transcript.Usage, today time.Time) []windowShare {
	out := make([]windowShare, windowDays)
	var most int64
	for i := range out {
		day := today.AddDate(0, 0, i-windowDays+1)
		n := byDay[day.Format(time.DateOnly)].Output
		most = max(most, n)
		out[i] = windowShare{Name: i18n.T("window.day", "month", i18n.T("month."+strconv.Itoa(int(day.Month()))), "day", day.Day()), Amount: i18n.Compact(n), Share: float64(n)}
	}
	for i := range out {
		out[i].Share /= float64(max(most, 1))
	}
	return out
}

// windowShares is the biggest entries, each with its share of all.
func windowShares(m map[string]transcript.Usage, all int64, name func(string) string) []windowShare {
	out := []windowShare{}
	keys := slices.SortedFunc(maps.Keys(m), func(x, y string) int {
		return cmp.Or(cmp.Compare(m[y].Total(), m[x].Total()), cmp.Compare(x, y))
	})
	for _, k := range keys[:min(windowRows, len(keys))] {
		share := float64(m[k].Total()) / float64(max(all, 1))
		out = append(out, windowShare{Name: name(k), Amount: fmt.Sprintf("%d%%", int(math.Round(share*100))), Share: share})
	}
	return out
}
