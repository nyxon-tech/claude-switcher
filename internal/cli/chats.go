package cli

import (
	"context"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/nyxon-tech/claude-switcher/v3/internal/i18n"
	"github.com/nyxon-tech/claude-switcher/v3/internal/ops"
)

func (a *app) chatCommands() []*cobra.Command {
	var lost bool
	var limit int
	chats := a.command("chats [list]", "chats", "chats", nargs(0, 1), func(_ *cobra.Command, args []string) error {
		return a.chats(args, lost, limit)
	})
	chats.Flags().BoolVar(&lost, "lost", false, a.txt(i18n.T("cli.flag.lost")))
	chats.Flags().IntVar(&limit, "limit", 0, a.txt(i18n.T("cli.flag.limit")))

	var to string
	sync := a.forceQuitFlag(a.command("sync --to <list>", "sync", "chats", nargs(0, 0), func(cmd *cobra.Command, _ []string) error {
		if to == "" {
			return usageError(errText("cli.err.sync"), cmd)
		}
		env, err := a.open()
		if err != nil {
			return err
		}
		dst, err := env.FindList(to)
		if err != nil {
			return err
		}
		plan, err := env.PlanSync(dst)
		if err != nil {
			return err
		}
		return a.apply(cmd.Context(), env, plan)
	}))
	sync.Flags().StringVar(&to, "to", "", a.txt(i18n.T("cli.flag.to")))

	return []*cobra.Command{chats, a.transfer(false), a.transfer(true), sync, a.rescueCommand(), a.exportCommand(),
		a.forceQuitFlag(a.command("undo", "undo", "chats", nargs(0, 0), a.undo)), a.historyCommand()}
}

type chatJSON struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Project    string    `json:"project"`
	Cwd        string    `json:"cwd"`
	Session    string    `json:"session"`
	Prior      []string  `json:"prior"`
	Model      string    `json:"model"`
	Created    time.Time `json:"created,omitzero"`
	LastUsed   time.Time `json:"lastUsed,omitzero"`
	Archived   bool      `json:"archived"`
	HasHistory bool      `json:"hasHistory"`
	List       string    `json:"list"`
	Account    string    `json:"account"`
	Org        string    `json:"org"`
}

func (a *app) chats(args []string, lost bool, limit int) error {
	env, err := a.open()
	if err != nil {
		return err
	}
	if lost {
		return a.lostChats(env, limit)
	}
	lists, err := env.Lists()
	if len(args) == 1 {
		var l ops.List
		l, err = env.FindList(args[0])
		lists = []ops.List{l}
	}
	if err != nil {
		return err
	}
	chats, err := allChats(env, lists)
	if err != nil {
		return err
	}
	total := len(chats)
	if limit > 0 && total > limit {
		chats = chats[:limit]
	}
	if a.flags.json {
		out := make([]chatJSON, 0, len(chats))
		for _, c := range chats {
			out = append(out, chatJSON{ID: c.ID, Title: c.Title, Project: c.Project, Cwd: c.Cwd, Session: c.Session,
				Prior: append([]string{}, c.Prior...), Model: c.Model, Created: c.Created, LastUsed: c.Last, Archived: c.Archived,
				HasHistory: c.HasHistory, List: c.List.Label, Account: c.List.Account, Org: c.List.Org})
		}
		return a.json(out)
	}
	if total == 0 {
		a.note(a.out, i18n.T("cli.chats.none"))
		return nil
	}
	a.printChats(chats, len(lists) > 1)
	if len(chats) < total {
		a.note(a.out, i18n.T("cli.chats.shown", "shown", len(chats), "n", total))
	}
	return nil
}

func (a *app) printChats(chats []ops.Chat, withList bool) {
	now := time.Now()
	project := a.width >= 72 // a narrow window has no room for the project
	headers := []string{i18n.T("cli.chats.id"), i18n.T("cli.chats.title")}
	if project {
		headers = append(headers, i18n.T("cli.chats.project"))
	}
	headers = append(headers, i18n.T("cli.chats.last"))
	if withList {
		headers = append(headers, i18n.T("cli.chats.list"))
	}
	rows := make([][]string, len(chats))
	for i, c := range chats {
		row := []string{a.st.muted.Render(shortID(c.ID)), ""}
		if project {
			row = append(row, a.st.muted.Render(a.fit(c.Project, a.labelWidth())))
		}
		row = append(row, a.st.muted.Render(a.txt(ago(c.Last, now))))
		if withList {
			row = append(row, a.st.muted.Render(a.fit(c.List.Label, a.labelWidth())))
		}
		rows[i] = row
	}
	a.fitColumn(headers, rows, 1, func(i, width int) string { return a.chatTitle(chats[i], width) })
	a.print(a.out, a.table(headers, rows))
}

// labelWidth is the room for a project folder or a list label in a table of chats.
func (a *app) labelWidth() int { return min(20, max(8, (a.width-40)/3)) }

// chatTitle is a chat's title cut to width, marked when its history is gone and dimmed when it
// is archived.
func (a *app) chatTitle(c ops.Chat, width int) string {
	var tag string
	if !c.HasHistory {
		tag = a.st.warn.Render(a.txt(i18n.T("cli.chats.no-history")))
		width -= lipgloss.Width(tag) + 3 // "! " before and a space after the title
	}
	title := a.fit(c.Title, max(width, 4))
	if c.Title == "" {
		title = a.st.dim.Render(a.txt(i18n.T("cli.chats.untitled")))
	}
	switch {
	case tag != "":
		return a.line(a.st.warn.Render("!"), title, tag)
	case c.Archived:
		return a.st.dim.Render(title)
	}
	return title
}

// shortID is the part of a chat id people type: 8 characters after "local_".
func shortID(id string) string {
	id = strings.TrimPrefix(id, "local_")
	return id[:min(8, len(id))]
}

func ago(t, now time.Time) string {
	if t.IsZero() {
		return i18n.T("time.never")
	}
	return i18n.Ago(t, now)
}

// allChats reads the chats of every list given, newest first.
func allChats(env *ops.Env, lists []ops.List) ([]ops.Chat, error) {
	var out []ops.Chat
	for _, l := range lists {
		chats, err := env.Chats(l)
		if err != nil {
			return nil, err
		}
		out = append(out, chats...)
	}
	slices.SortStableFunc(out, func(x, y ops.Chat) int { return y.Last.Compare(x.Last) })
	return out, nil
}

// transfer is copy, or move when move is set.
func (a *app) transfer(move bool) *cobra.Command {
	name := map[bool]string{false: "copy", true: "move"}[move]
	var from, to string
	var ids []string
	cmd := a.forceQuitFlag(a.command(name+" <chat ids...>", name, "chats", nargs(0, -1),
		func(cmd *cobra.Command, args []string) error {
			refs := append(ids, args...)
			if from == "" || to == "" || len(refs) == 0 {
				return usageError(errText("cli.err.transfer"), cmd)
			}
			env, err := a.open()
			if err != nil {
				return err
			}
			src, err := env.FindList(from)
			if err != nil {
				return err
			}
			dst, err := env.FindList(to)
			if err != nil {
				return err
			}
			plan, err := env.PlanTransfer(src, dst, refs, move)
			if err != nil {
				return err
			}
			return a.apply(cmd.Context(), env, plan)
		}))
	cmd.Flags().StringVar(&from, "from", "", a.txt(i18n.T("cli.flag.from")))
	cmd.Flags().StringVar(&to, "to", "", a.txt(i18n.T("cli.flag.to")))
	cmd.Flags().StringSliceVar(&ids, "chat", nil, a.txt(i18n.T("cli.flag.chat")))
	return cmd
}

// pointer is the › that leads a plan or a fix.
func (a *app) pointer() string { return a.st.accent.Render("›") }

// apply shows a plan, asks, and carries it out once Desktop is closed.
func (a *app) apply(ctx context.Context, env *ops.Env, p ops.Plan) error {
	a.say(a.err, a.pointer(), a.st.plain, i18n.T("cli.plan."+p.Kind, "n", p.Cards(), "from", p.From.Label, "to", p.To.Label))
	if p.Kind == ops.Sync {
		args := []any{"to", p.To.Label}
		for _, act := range ops.SyncOrder {
			args = append(args, string(act), p.Chats(act))
		}
		a.note(a.err, i18n.T("cli.plan.sync.counts", args...))
		a.preview(p)
	} else {
		a.note(a.err, i18n.T("cli.plan.counts", "create", p.Count(ops.Create), "update", p.Count(ops.Update), "skip", p.Count(ops.SkipNewer)))
	}
	// The command line never decides a conflict: it is reported and left alone.
	writes := p.Cards()
	if p.Kind != ops.Move { // a move still removes the source cards when the target has newer copies
		writes -= p.Count(ops.SkipNewer)
	}
	if writes == 0 {
		if p.Kind == ops.Sync { // nothing to write, but the archive record must exist
			if err := env.RecordSync(p.To); err != nil {
				return err
			}
		}
		if p.Chats(ops.Conflict) > 0 && !a.flags.json {
			a.leftAlone(p) // only conflicts remain: the warning says it all
			return nil
		}
		if err := a.changed(p.Kind, p.From.Label, p.To.Label, ops.Result{Summary: nothing(p), Skipped: len(p.Steps)}, false, syncSteps(p)...); err != nil {
			return err
		}
		a.leftAlone(p)
		return nil
	}
	if err := a.confirm(ctx, i18n.T("cli.confirm.proceed")); err != nil {
		return err
	}
	w := p
	w.Steps = slices.DeleteFunc(slices.Clone(p.Steps), func(s ops.Step) bool { return s.Action == ops.Conflict })
	var res ops.Result
	err := a.write(ctx, env, false, func() (err error) {
		res, err = env.Apply(w)
		return err
	})
	if err != nil {
		return err
	}
	if err := a.changed(p.Kind, p.From.Label, p.To.Label, res, true, syncSteps(p)...); err != nil {
		return err
	}
	a.leftAlone(p)
	return nil
}

// leftAlone warns about the conflicts a sync left alone, for the app's preview to decide.
func (a *app) leftAlone(p ops.Plan) {
	if n := p.Chats(ops.Conflict); n > 0 && !a.flags.json {
		a.warn(a.out, i18n.T("cli.sync.conflicts", "n", n))
	}
}

// preview lists a sync's chats grouped by action: each line names the chat, its project and the
// lists the action changes, each marked with an archived change an update also makes there.
func (a *app) preview(p ops.Plan) {
	width := max(a.width-a.labelWidth()*3-10, 12)
	groups := p.ByChat()
	for i, g := range groups {
		if i == 0 || groups[i-1].Action != g.Action {
			style := a.st.plain
			if g.Action == ops.Conflict {
				style = a.st.warn
			}
			a.say(a.err, " ", style, i18n.T("cli.sync.group."+string(g.Action), "n", p.Chats(g.Action), "to", p.To.Label))
		}
		title := a.fit(g.Chat.Title, width)
		if g.Chat.Title == "" {
			title = a.st.dim.Render(a.txt(i18n.T("cli.chats.untitled")))
		}
		lists := make([]string, len(g.Steps))
		for j, s := range g.Steps {
			lists[j] = s.List.Label
			if s.Also != "" {
				lists[j] = i18n.T("cli.sync.also."+string(s.Also), "list", s.List.Label)
			}
		}
		sep := a.st.muted.Render("·")
		a.print(a.err, a.line("   ", title, sep, a.st.muted.Render(a.fit(g.Chat.Project, a.labelWidth())),
			sep, a.st.muted.Render(a.fit(strings.Join(lists, ", "), a.labelWidth()*2))))
	}
}

// nothing is the summary of a plan that writes nothing: the conflicts it leaves alone, if any.
func nothing(p ops.Plan) string {
	if n := p.Chats(ops.Conflict); n > 0 {
		return i18n.T("cli.sync.conflicts", "n", n)
	}
	if p.Kind == ops.Sync {
		return i18n.T("cli.plan.sync.nothing")
	}
	return i18n.T("cli.plan.nothing", "to", p.To.Label)
}

type changeJSON struct {
	Kind     string     `json:"kind"`
	From     string     `json:"from,omitempty"`
	To       string     `json:"to"`
	Summary  string     `json:"summary"`
	Created  int        `json:"created"`
	Updated  int        `json:"updated"`
	Skipped  int        `json:"skipped"`
	Removed  int        `json:"removed"`
	Unmarked int        `json:"unmarked,omitempty"`
	Undoable bool       `json:"undoable"`
	Steps    []stepJSON `json:"steps,omitempty"`
}

// stepJSON is one step of a sync, conflicts included.
type stepJSON struct {
	Action  ops.Action `json:"action"`
	ID      string     `json:"id"`
	Title   string     `json:"title"`
	Project string     `json:"project"`
	List    string     `json:"list"`
	Account string     `json:"account"`
	Org     string     `json:"org"`
	Also    ops.Action `json:"also,omitempty"`    // an update's archived change on the way
	Markers []string   `json:"markers,omitempty"` // an unmark's transcript ids, one deleted_ marker each
}

// syncSteps is every step of a sync plan, for JSON output; other plans give none.
func syncSteps(p ops.Plan) []stepJSON {
	if p.Kind != ops.Sync {
		return nil
	}
	out := make([]stepJSON, len(p.Steps))
	for i, s := range p.Steps {
		out[i] = stepJSON{Action: s.Action, ID: s.Chat.ID, Title: s.Chat.Title, Project: s.Chat.Project,
			List: s.List.Label, Account: s.List.Account, Org: s.List.Org, Also: s.Also, Markers: s.Markers}
	}
	return out
}

// changed reports a finished change; wrote says whether it wrote anything undo can take back.
func (a *app) changed(kind, from, to string, res ops.Result, wrote bool, steps ...stepJSON) error {
	if a.flags.json {
		return a.json(changeJSON{Kind: kind, From: from, To: to, Summary: res.Summary,
			Created: res.Created, Updated: res.Updated, Skipped: res.Skipped, Removed: res.Removed, Unmarked: res.Unmarked, Undoable: wrote, Steps: steps})
	}
	a.done(a.out, res.Summary)
	if wrote {
		a.note(a.out, i18n.T("cli.undo.hint"))
	}
	return nil
}
