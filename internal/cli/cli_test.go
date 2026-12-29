package cli

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/nyxon-tech/claude-switcher/v4/internal/i18n"
	"github.com/nyxon-tech/claude-switcher/v4/internal/rtl"
)

func TestProfiles(t *testing.T) {
	f := newFixture(t)
	f.signIn(work, "work")
	f.ok("save", "work")
	if f.read(filepath.Join(f.vault, "work", "_account")) != work || f.read(filepath.Join(f.vault, "_current_profile")) != "work" {
		t.Fatal("save should record the account and the profile in use")
	}
	f.ok("add", "personal")
	if exist(filepath.Join(f.data, "config.json")) {
		t.Fatal("add should leave Desktop signed out")
	}
	if r := f.ok("list"); !strings.Contains(r.out, "personal") || !strings.Contains(r.out, "not saved yet") {
		t.Errorf("list should show the profile in use that is not saved yet:\n%s", r.out)
	}

	f.signIn(pers, "personal")
	f.ok("switch", "work")
	if f.read(filepath.Join(f.vault, "personal", "_account")) != pers || !strings.Contains(f.read(filepath.Join(f.data, "config.json")), work) {
		t.Fatal("switch should save the account it leaves and restore work")
	}
	if r := f.ok("switch", "WORK"); !strings.Contains(r.out, "already") {
		t.Errorf("switching to the profile in use is fine: %q", r.out)
	}

	f.put(filepath.Join(f.data, "config.json"), `{"lastKnownAccountUuid":"33333333-3333-4333-8333-333333333333"}`)
	before := hash(f.data)
	r := f.run("switch", "personal")
	f.want(r, exitRefused, "switch after signing in by hand")
	if hash(f.data) != before || !strings.Contains(r.err, "✗") || !strings.Contains(r.err, "different account") {
		t.Errorf("a refused switch changes nothing and says why:\n%s", r.err)
	}
	f.signIn(work, "work")

	f.want(f.run("switch", "nobody"), exitNotFound, "switch nobody")
	f.want(f.run("save", "_hidden"), exitUsage, "save _hidden")
	f.want(f.run("remove", "work"), exitRefused, "remove the profile in use")
	r = f.run("remove", "personal")
	f.want(r, exitRefused, "remove without --yes and without a terminal")
	if !strings.Contains(r.err, "--yes") || !exist(filepath.Join(f.vault, "personal")) {
		t.Errorf("an unconfirmed remove must refuse with a hint and keep the profile:\n%s", r.err)
	}

	f.ok("rename", "work", "کار")
	if !exist(filepath.Join(f.vault, "کار", "config.json")) {
		t.Fatal("profiles can take Persian names")
	}
	f.ok("rename", "کار", "work")
	f.ok("remove", "personal", "--yes")
	if exist(filepath.Join(f.vault, "personal")) {
		t.Error("remove --yes should forget the profile")
	}
}

func TestListJSON(t *testing.T) {
	f := chatFixture(t)
	v := decode[map[string]any](t, f.ok("list", "--json"))
	if got := keys(v); !slices.Equal(got, []string{"account", "current", "dataDir", "desktopRunning", "lists", "profiles"}) {
		t.Fatalf("keys = %v", got)
	}
	profiles := v["profiles"].([]any)
	first := profiles[0].(map[string]any)
	if len(profiles) != 2 || !slices.Equal(keys(first), []string{"account", "chats", "current", "left", "limits", "name", "notSavedYet", "saved", "signedIn"}) {
		t.Fatalf("profiles = %v", profiles)
	}
	lists := v["lists"].([]any)
	if len(lists) != 2 || v["current"] != "work" || v["account"] != work {
		t.Errorf("list = %v", v)
	}
}

func TestChats(t *testing.T) {
	f := chatFixture(t)
	r := f.ok("chats", "work")
	if i, j := strings.Index(r.out, "Design review"), strings.Index(r.out, "Release notes"); i < 0 || j < i {
		t.Errorf("chats should list newest first:\n%s", r.out)
	}
	r = f.ok("chats")
	if !strings.Contains(r.out, persianTitle) || !strings.Contains(r.out, "Design review") {
		t.Errorf("chats without a list shows every list:\n%s", r.out)
	}
	if r = f.ok("chats", "--limit", "1"); !strings.Contains(r.out, "Showing 1 of 3 chats") || strings.Contains(r.out, "Release notes") {
		t.Errorf("--limit:\n%s", r.out)
	}

	chats := decode[[]map[string]any](t, f.ok("chats", "--json"))
	if len(chats) != 3 || chats[0]["title"] != persianTitle || chats[0]["id"] != "local_c3" {
		t.Fatalf("chats = %v", chats)
	}
	want := []string{"account", "archived", "created", "cwd", "hasHistory", "id", "lastUsed", "list", "model", "org", "prior", "project", "session", "title"}
	if got := keys(chats[0]); !slices.Equal(got, want) {
		t.Errorf("chat keys = %v, want %v", got, want)
	}
	f.want(f.run("chats", "nowhere"), exitNotFound, "chats nowhere")
}

func TestCopyMoveUndo(t *testing.T) {
	f := chatFixture(t)
	workDir, persDir := f.listDir(work), f.listDir(pers)
	workBefore := hash(workDir)

	f.want(f.run("copy", "--from", "work", "--to", "personal", "c1"), exitRefused, "copy without --yes")
	if exist(filepath.Join(persDir, "local_c1.json")) {
		t.Fatal("an unconfirmed copy must change nothing")
	}
	r := f.ok("copy", "--from", "work", "--to", "personal", "c1", "--yes")
	if !exist(filepath.Join(persDir, "local_c1.json")) || hash(workDir) != workBefore {
		t.Fatal("copy puts the chat in the target and leaves the source alone")
	}
	if !strings.Contains(r.err, "1 new · 0 updated · 0 already newer there") || !strings.Contains(r.out, "✓ Copied 1 chat") {
		t.Errorf("copy should show the plan and the result:\n%s%s", r.err, r.out)
	}
	f.ok("undo", "--yes")
	if exist(filepath.Join(persDir, "local_c1.json")) {
		t.Fatal("undo removes the copied chat")
	}

	f.ok("move", "--from", "work", "--to", "personal", "--chat", "c2", "--yes")
	if !exist(filepath.Join(persDir, "local_c2.json")) || exist(filepath.Join(workDir, "local_c2.json")) {
		t.Fatal("move puts the chat in the target and removes it from the source")
	}
	f.ok("undo", "--yes")
	if hash(workDir) != workBefore || exist(filepath.Join(persDir, "local_c2.json")) {
		t.Fatal("undo of a move restores the source byte for byte")
	}

	r = f.run("move", "--from", "work", "--to", "personal", "nothing-like-this", "--yes")
	f.want(r, exitNotFound, "move an unknown chat")
	if hash(workDir) != workBefore || !strings.Contains(r.err, "nothing-like-this") {
		t.Errorf("an unknown chat id changes nothing:\n%s", r.err)
	}
	f.want(f.run("copy", "--from", "work", "c1"), exitUsage, "copy without --to")

	v := decode[map[string]any](t, f.ok("copy", "--from", "work", "--to", "personal", "c1", "--yes", "--json"))
	if got := keys(v); !slices.Equal(got, []string{"created", "from", "kind", "removed", "skipped", "summary", "to", "undoable", "updated"}) || v["created"] != 1.0 || v["undoable"] != true {
		t.Errorf("copy --json = %v", v)
	}
	r = f.ok("copy", "--from", "work", "--to", "personal", "c1", "--yes")
	if !strings.Contains(r.out, "Nothing to do") {
		t.Errorf("copying onto a copy as new changes nothing:\n%s", r.out)
	}

	history := decode[[]map[string]any](t, f.ok("history", "--json"))
	if len(history) != 3 || history[0]["action"] != "copy" || history[1]["undone"] != true {
		t.Errorf("history = %v", history)
	}
	if r := f.ok("log"); !strings.Contains(r.out, "undone") {
		t.Errorf("history marks undone changes:\n%s", r.out)
	}
}

func TestSync(t *testing.T) {
	f := chatFixture(t)
	workDir, persDir := f.listDir(work), f.listDir(pers)
	f.card(pers, "c1", s1, "Design review (older copy)", time.Now().Add(-100*time.Hour))
	workBefore, persBefore := hash(workDir), hash(persDir)
	r := f.ok("sync", "--to", "work", "--yes")
	if !strings.Contains(r.err, i18n.T("cli.plan.sync.counts", "pull", 1, "create", 1, "update", 1, "archive", 0, "unarchive", 0, "delete", 0, "unmark", 0, "conflict", 0, "to", "work")) {
		t.Errorf("sync prints its counts first:\n%s", r.err)
	}
	if !exist(filepath.Join(workDir, "local_c3.json")) || strings.Contains(f.read(filepath.Join(workDir, "local_c1.json")), "older copy") {
		t.Fatal("sync pulls what the target is missing and never an older copy")
	}
	if strings.Contains(f.read(filepath.Join(persDir, "local_c1.json")), "older copy") || !exist(filepath.Join(persDir, "local_c2.json")) {
		t.Fatal("sync pushes the target's cards to the other lists")
	}
	f.ok("undo", "--yes")
	if hash(workDir) != workBefore || hash(persDir) != persBefore {
		t.Fatal("undo of a sync restores every list")
	}
	f.want(f.run("sync"), exitUsage, "sync without --to")
	f.want(f.run("merge", "--to", "work"), exitUsage, "merge is gone")

	older := filepath.Join(f.listDir(pers), "local_c1.json")
	r = f.ok("copy", "--from", "work", "--to", "personal", "c1", "--yes")
	if !strings.Contains(r.err, "0 new · 1 updated") || strings.Contains(f.read(older), "older copy") {
		t.Fatalf("copy brings an older copy in the target up to date:\n%s", r.err)
	}
	f.ok("undo", "--yes")
	if !strings.Contains(f.read(older), "older copy") {
		t.Error("undo puts the older copy back")
	}
}

func TestSyncPreview(t *testing.T) {
	f := chatFixture(t)
	f.card(pers, "c1", s1, "Design review (older copy)", time.Now().Add(-100*time.Hour))
	workDir, persDir := f.listDir(work), f.listDir(pers)
	workBefore, persBefore := hash(workDir), hash(persDir)

	r := f.run("sync", "--to", "work")
	f.want(r, exitRefused, "sync without --yes and no terminal to ask on")
	if hash(workDir) != workBefore || hash(persDir) != persBefore {
		t.Fatal("sync writes nothing before it is confirmed")
	}
	// Each group has a heading, and each line names the chat, its project and the list it changes.
	for _, want := range []struct{ heading, title, list string }{
		{"Pull into work (1)", persianTitle, "work"},
		{"New in other lists (1)", "Release notes", "personal"},
		{"Update (1)", "Design review", "personal"},
	} {
		at := strings.Index(r.err, want.heading)
		if at < 0 {
			t.Fatalf("preview lacks group %q:\n%s", want.heading, r.err)
		}
		line := strings.SplitN(r.err[at:], "\n", 3)[1]
		if !strings.Contains(line, want.title) || !strings.Contains(line, "proj") || !strings.Contains(line, want.list) {
			t.Errorf("group %q line = %q, want title, project and list", want.heading, line)
		}
	}
	for _, empty := range []string{"Delete (", "Archive (", "Unarchive (", "Conflict"} {
		if strings.Contains(r.err, empty) {
			t.Errorf("preview shows empty group %q:\n%s", empty, r.err)
		}
	}
}

func TestSyncJSON(t *testing.T) {
	f := chatFixture(t)
	f.card(pers, "c1", s1, "Design review (older copy)", time.Now().Add(-100*time.Hour))
	type stepJSON struct{ Action, ID, Title, Project, List string }
	out := decode[struct {
		Kind  string
		Steps []stepJSON
	}](t, f.ok("sync", "--to", "work", "--yes", "--json"))
	got := map[string]string{}
	for _, s := range out.Steps {
		if s.Project != "proj" {
			t.Errorf("step %+v lacks its project", s)
		}
		got[s.Action] += s.Title + "@" + s.List + ";"
	}
	want := map[string]string{"pull": persianTitle + "@work;", "create": "Release notes@personal;", "update": "Design review@personal;"}
	if out.Kind != "sync" || !maps.Equal(got, want) {
		t.Errorf("sync --json steps = %v, want %v", got, want)
	}
}

// The counts and the groups count chats, not the lists each one writes: a chat pushed to two
// lists is one line naming both, and an update that also changes the archived state says so.
func TestSyncCountsChats(t *testing.T) {
	f := chatFixture(t)
	const third = "33333333-3333-4333-8333-333333333333"
	archived := func(account, id, session, title string, last time.Time) {
		path := f.card(account, id, session, title, last)
		f.put(path, strings.TrimSuffix(f.read(path), "}")+`,"isArchived":true}`)
	}
	hour := time.Now().Add(-time.Hour)
	f.card(work, "c1", s1, "Design review", hour) // as new as the archived copies elsewhere
	archived(pers, "c1", s1, "Design review", hour)
	archived(third, "c1", s1, "Design review", hour)
	archived(third, "c3", s3, "Holiday, older", hour)
	// A record of the chats as they are: nothing changed since the last sync, so work's state wins.
	f.put(filepath.Join(f.vault, "_archived.json"), `{"`+work+"/"+org+`":{"local_c1":false},"`+pers+"/"+org+`":{"local_c1":true},"`+
		third+"/"+org+`":{"local_c1":true,"local_c3":true}}`)
	r := f.run("sync", "--to", "work")
	if !strings.Contains(r.err, i18n.T("cli.plan.sync.counts", "pull", 1, "create", 1, "update", 1, "archive", 0, "unarchive", 1, "delete", 0, "unmark", 0, "conflict", 0, "to", "work")) {
		t.Errorf("sync counts chats:\n%s", r.err)
	}
	for _, want := range []struct{ heading, title, lists, also string }{
		{"New in other lists (1)", "Release notes", "personal, account 33333333", ""},
		{"Unarchive (1)", "Design review", "personal, account 33333333", ""},
		{"Update (1)", persianTitle, "account 33333333", i18n.T("cli.sync.also.unarchive", "list", "account 33333333")},
	} {
		at := strings.Index(r.err, want.heading)
		if at < 0 {
			t.Fatalf("preview lacks group %q:\n%s", want.heading, r.err)
		}
		rest := strings.SplitN(r.err[at:], "\n", 4)
		line := rest[1]
		if !strings.Contains(line, want.title) || !strings.Contains(line, want.lists) || strings.Contains(rest[2], want.title) {
			t.Errorf("group %q line = %q, want one line for %q naming %s", want.heading, line, want.title, want.lists)
		}
		if want.also != "" && !strings.Contains(line, want.also) {
			t.Errorf("group %q line = %q, want it marked %q", want.heading, line, want.also)
		}
	}
	type stepJSON struct{ Action, ID, List, Also string }
	out := decode[struct{ Steps []stepJSON }](t, f.ok("sync", "--to", "work", "--yes", "--json"))
	if !slices.Contains(out.Steps, stepJSON{Action: "update", ID: "local_c3", List: "account 33333333", Also: "unarchive"}) {
		t.Errorf("sync --json marks the update that unarchives: %+v", out.Steps)
	}
}

// A list sync writes a chat into loses its own deletion marker for it, shown as its own group and
// step; undo brings the marker back.
func TestSyncRemovesMarkersOfChatsItWrites(t *testing.T) {
	f := chatFixture(t)
	marker := filepath.Join(f.listDir(pers), "deleted_"+s2)
	f.put(marker, "1")
	persBefore := hash(f.listDir(pers))
	r := f.run("sync", "--to", "work")
	if !strings.Contains(r.err, i18n.T("cli.plan.sync", "n", 3, "to", "work")) {
		t.Errorf("the plan counts the cards it writes, not the markers:\n%s", r.err)
	}
	if !strings.Contains(r.err, i18n.T("cli.plan.sync.counts", "pull", 1, "create", 2, "update", 0, "archive", 0, "unarchive", 0, "delete", 0, "unmark", 1, "conflict", 0, "to", "work")) {
		t.Errorf("sync counts the chats whose markers go:\n%s", r.err)
	}
	heading := i18n.T("cli.sync.group.unmark", "n", 1, "to", "work")
	at := strings.Index(r.err, heading)
	if at < 0 {
		t.Fatalf("preview lacks group %q:\n%s", heading, r.err)
	}
	if line := strings.SplitN(r.err[at:], "\n", 3)[1]; !strings.Contains(line, "Release notes") || !strings.Contains(line, "personal") {
		t.Errorf("unmark line = %q, want the chat and the list", line)
	}
	type stepJSON struct {
		Action, ID, List string
		Markers          []string
	}
	out := decode[struct {
		Unmarked int
		Steps    []stepJSON
	}](t, f.ok("sync", "--to", "work", "--yes", "--json"))
	if out.Unmarked != 1 {
		t.Errorf("sync --json counts the markers removed: %d", out.Unmarked)
	}
	if !slices.ContainsFunc(out.Steps, func(s stepJSON) bool {
		return s.Action == "unmark" && s.ID == "local_c2" && s.List == "personal" && slices.Equal(s.Markers, []string{s2})
	}) {
		t.Errorf("sync --json lists the unmark step: %+v", out.Steps)
	}
	if exist(marker) {
		t.Fatal("sync should remove personal's marker for the chat it wrote there")
	}
	f.ok("undo", "--yes")
	if hash(f.listDir(pers)) != persBefore {
		t.Fatal("undo restores the marker")
	}
}

func TestSyncSkipsConflicts(t *testing.T) {
	f := chatFixture(t)
	// work deleted c3 two days ago; personal has used it since.
	f.put(filepath.Join(f.listDir(work), "deleted_"+s3), strconv.FormatInt(time.Now().Add(-48*time.Hour).UnixMilli(), 10))
	persC3 := filepath.Join(f.listDir(pers), "local_c3.json")
	before := f.read(persC3)
	r := f.ok("sync", "--to", "work", "--yes")
	if at := strings.Index(r.err, "Conflict"); at < 0 || !strings.Contains(r.err[at:], persianTitle) {
		t.Errorf("preview lists the conflict:\n%s", r.err)
	}
	if exist(filepath.Join(f.listDir(work), "local_c3.json")) || f.read(persC3) != before {
		t.Fatal("sync --yes never applies a conflict")
	}
	if !strings.Contains(r.out, "1 conflict left alone") {
		t.Errorf("sync reports the conflicts it skipped:\n%s", r.out)
	}
}

func TestRescue(t *testing.T) {
	f := chatFixture(t)
	f.transcript(o1, persianTitle+" ۲", "fix the translation bug", time.Now().Add(-48*time.Hour))
	f.transcript(o2, "", "build the login page", time.Now().Add(-24*time.Hour))
	r := f.ok("rescue")
	if !strings.Contains(r.out, "2 chats are on disk but in no chat list") || strings.Contains(r.out, "Design review") {
		t.Errorf("rescue lists only the lost chats:\n%s", r.out)
	}
	lost := decode[map[string]any](t, f.ok("chats", "--lost", "--json"))
	if len(lost["lost"].([]any)) != 2 {
		t.Fatalf("chats --lost = %v", lost)
	}

	before := len(cards(t, f.listDir(work)))
	f.ok("rescue", "--to", "work", "--all", "--yes")
	if got := len(cards(t, f.listDir(work))); got != before+2 {
		t.Fatalf("rescue --all wrote %d cards, want 2", got-before)
	}
	if r := f.ok("chats", "--lost"); !strings.Contains(r.out, "Every chat on disk is in a chat list") {
		t.Errorf("nothing is left to rescue:\n%s", r.out)
	}
	f.ok("undo", "--yes")
	if got := len(cards(t, f.listDir(work))); got != before {
		t.Errorf("undo takes the recovery back: %d cards", got)
	}
	f.want(f.run("rescue", "ffffffff", "--yes"), exitNotFound, "rescue an unknown id")
}

func cards(t *testing.T, dir string) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(dir, "local_*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestExport(t *testing.T) {
	f := chatFixture(t)
	out := filepath.Join(t.TempDir(), "chat.md")
	f.ok("export", "c3", "--format", "md", "-o", out)
	if md := f.read(out); !strings.Contains(md, persianTitle) || !strings.Contains(md, "hello") {
		t.Errorf("markdown export:\n%s", md)
	}
	if r := f.ok("export", "c1", "--format", "md", "-o", "-"); !strings.Contains(r.out, "Design review") {
		t.Errorf("-o - writes to stdout:\n%s", r.out)
	}

	t.Chdir(t.TempDir())
	f.ok("export", "c1")
	f.ok("export", "local_c1")
	if !exist("Design review.html") || !exist("Design review (2).html") {
		t.Error("export names the file after the chat and never overwrites one")
	}
	folder := t.TempDir()
	f.ok("export", "c1", "-o", folder)
	if !exist(filepath.Join(folder, "Design review.html")) {
		t.Error("-o with a folder names the file after the chat too")
	}
	f.want(f.run("export", "c1", "--format", "pdf"), exitUsage, "export as pdf")
	f.want(f.run("export", "zzz"), exitNotFound, "export an unknown chat")
	f.want(f.run("export", "c"), exitUsage, "export an ambiguous id")
}

func TestDoctor(t *testing.T) {
	f := chatFixture(t)
	checks := decode[[]map[string]any](t, f.ok("doctor", "--json"))
	if len(checks) == 0 || checks[0]["level"] != "ok" || checks[0]["title"] == "" {
		t.Fatalf("doctor = %v", checks)
	}
	if r := f.ok("doctor"); !strings.Contains(r.out, "✓") {
		t.Errorf("doctor shows icons:\n%s", r.out)
	}
	linked := filepath.Join(f.data, "claude-code-sessions", "44444444-4444-4444-8444-444444444444", org)
	os.MkdirAll(filepath.Dir(linked), 0o700)
	makeLink(t, f.listDir(pers), linked)
	r := f.run("doctor")
	f.want(r, exitError, "doctor with a linked chat list")
	if !strings.Contains(r.out, "✗") || !strings.Contains(r.out, "junction") {
		t.Errorf("doctor flags a linked chat list:\n%s", r.out)
	}
}

func TestUsage(t *testing.T) {
	f := chatFixture(t)
	v := decode[map[string]any](t, f.ok("usage", "--json"))
	if v["totalTokens"] != 3*11110.0 || v["sessions"] != 3.0 || v["byModel"].(map[string]any)["claude-opus-5"] == nil {
		t.Errorf("usage --json = %v", v)
	}
	if r := f.ok("usage", "--days", "7"); !strings.Contains(r.out, "claude-opus-5") || !strings.Contains(r.out, "last 7 days") {
		t.Errorf("usage:\n%s", r.out)
	}
}

func TestConfig(t *testing.T) {
	f := newFixture(t)
	v := decode[map[string]any](t, f.ok("config", "--json"))
	want := map[string]any{"theme": "auto", "rtl": "auto", "updateCheck": true,
		"windowTheme": "glass", "windowLook": "auto", "windowBring": true}
	if !maps.Equal(v, want) {
		t.Fatalf("config = %v, want %v", v, want)
	}
	f.ok("config", "set", "theme", "light")
	f.ok("config", "set", "rtl", "terminal")
	f.ok("config", "set", "update-check", "off")
	if r := f.ok("config", "get", "rtl"); r.out != "terminal\n" {
		t.Errorf("config get rtl = %q", r.out)
	}
	s := f.read(filepath.Join(f.vault, "settings.json"))
	if !strings.Contains(s, `"theme":"nyxon-light"`) && !strings.Contains(s, `"theme": "nyxon-light"`) {
		t.Errorf("settings.json keeps the long theme name: %s", s)
	}
	f.want(f.run("config", "set", "theme", "neon"), exitUsage, "config set theme neon")
	f.want(f.run("config", "get", "colour"), exitUsage, "config get colour")

	broken := filepath.Join(f.vault, "settings.json")
	f.put(broken, `{"theme": "plain",`)
	f.want(f.run("config", "set", "update-check", "on"), exitError, "config set over a broken settings file")
	if f.read(broken) != `{"theme": "plain",` {
		t.Error("a settings file that cannot be read must not be replaced by the defaults")
	}
}

// version starts with the brand, then the build, labels muted and values lined up. It is the
// same in a terminal of any width.
func TestVersion(t *testing.T) {
	f := newFixture(t)
	if r := f.ok("version", "--short"); r.out != "3.0.0\n" {
		t.Errorf("version --short = %q", r.out)
	}
	v := decode[map[string]any](t, f.ok("version", "--json"))
	if got := keys(v); !slices.Equal(got, []string{"arch", "commit", "date", "go", "install", "os", "version"}) || v["commit"] != "abc1234" {
		t.Errorf("version --json = %v", v)
	}
	built := i18n.Date(time.Date(2026, 9, 29, 10, 0, 0, 0, time.UTC).Local())
	installed := i18n.T("cli.install." + (&app{build: Build{Version: "3.0.0"}}).installMethod())
	want := []string{"✦ Claude Switcher 3.0.0  by nyxon", "  commit     abc1234", "  built      " + built,
		"  platform   " + runtime.GOOS + "/" + runtime.GOARCH, "  installed  " + installed}
	for _, r := range []result{f.ok("version"), f.term(rtl.App, 60, "version"), f.term(rtl.App, 120, "version")} {
		if got := strings.Split(strings.TrimRight(ansi.Strip(r.out), "\n"), "\n"); !slices.Equal(got, want) {
			t.Errorf("version =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

// Persian titles print right: joined and in visual order in a terminal that leaves that to us
// (rtl.App), as typed in one that does it itself and when piped, and always as logical UTF-8 in
// --json, whatever the terminal.
func TestPersianTitles(t *testing.T) {
	f := chatFixture(t)
	visual := rtl.Visual(persianTitle, rtl.DirAuto)
	for _, tc := range []struct {
		name string
		r    result
		want string
	}{
		{"app", f.term(rtl.App, 100, "chats"), visual},
		{"terminal", f.term(rtl.Terminal, 100, "chats"), persianTitle},
		{"piped", f.ok("chats"), persianTitle},
	} {
		if !strings.Contains(tc.r.out, tc.want) || tc.want != visual && strings.Contains(tc.r.out, visual) {
			t.Errorf("%s: the title should read %q:\n%s", tc.name, tc.want, tc.r.out)
		}
	}
	for _, r := range []result{f.term(rtl.App, 100, "chats", "--json"), f.ok("chats", "--json")} {
		chats := decode[[]map[string]any](t, r)
		if !utf8.ValidString(r.out) || chats[0]["title"] != persianTitle {
			t.Errorf("--json should keep the title as typed: %v", chats[0]["title"])
		}
	}
}

func TestUsageErrors(t *testing.T) {
	f := newFixture(t)
	for _, args := range [][]string{{"nonsense"}, {"chats", "a", "b"}, {"list", "--theme", "xx"}, {"list", "--nope"}, {"switch"}} {
		r := f.run(args...)
		f.want(r, exitUsage, args...)
		if !strings.HasPrefix(r.err, "✗ ") || !strings.Contains(r.err, "--help") {
			t.Errorf("%v: a usage error says what is wrong and where to look:\n%s", args, r.err)
		}
	}
	r := f.ok("help")
	if !strings.Contains(r.out, "switch <profile>") || !strings.Contains(r.out, "rescue") || !strings.Contains(r.out, "5 cancelled") {
		t.Errorf("help lists the commands and the exit codes:\n%s", r.out)
	}
}

func TestWritesWaitForDesktop(t *testing.T) {
	f := chatFixture(t)
	d := &fakeDesktop{running: true, closeAt: 2}
	withDesktop(t, d)
	r := f.ok("switch", "personal")
	if !strings.Contains(r.err, "tray") || !strings.Contains(r.err, "Claude Desktop is closed") || d.launches != 1 ||
		!strings.Contains(f.read(filepath.Join(f.data, "config.json")), pers) {
		t.Fatalf("switch should wait for Desktop, switch and start it again (launches %d):\n%s", d.launches, r.err)
	}
	f.ok("copy", "--from", "work", "--to", "personal", "c1", "--yes")
	if d.launches != 1 {
		t.Error("a chat change only starts Desktop again when it was running")
	}
	f.ok("switch", "work", "--no-launch")
	if d.launches != 1 {
		t.Error("--no-launch leaves Desktop closed")
	}
	f.ok("switch", "personal")
	if d.launches != 2 {
		t.Error("switch always starts Desktop")
	}
}

func TestUnattendedWriteRefusesWhileDesktopRuns(t *testing.T) {
	f := chatFixture(t)
	d := &fakeDesktop{running: true}
	withDesktop(t, d)
	old := unattendedWait
	unattendedWait = 100 * time.Millisecond
	t.Cleanup(func() { unattendedWait = old })

	before := hash(f.data)
	r := f.run("switch", "personal")
	f.want(r, exitRefused, "switch while Desktop stays open")
	if hash(f.data) != before || !strings.Contains(r.err, "--force-quit") || d.launches != 0 {
		t.Fatalf("nothing changes and the hint names --force-quit (launches %d):\n%s", d.launches, r.err)
	}
	f.ok("switch", "personal", "--force-quit")
	if d.forced != 1 {
		t.Error("--force-quit closes Desktop")
	}
}

// An update line says which lists also get the archived change: work's older archived copy is
// updated as it is, personal's newer unarchived one is updated and archived too.
func TestSyncPreviewSaysWhichListsAlsoArchive(t *testing.T) {
	f := chatFixture(t)
	const third = "33333333-3333-4333-8333-333333333333"
	archived := f.card(work, "c1", s1, "Design review", time.Now().Add(-3*time.Hour))
	f.put(archived, strings.TrimSuffix(f.read(archived), "}")+`,"isArchived":true}`)
	f.card(pers, "c1", s1, "Design review", time.Now().Add(-2*time.Hour))
	f.card(third, "c1", s1, "Design review", time.Now().Add(-time.Hour))
	r := f.run("sync", "--to", "work")
	heading := i18n.T("cli.sync.group.update", "n", 1, "to", "work")
	at := strings.Index(r.err, heading)
	if at < 0 {
		t.Fatalf("preview lacks group %q:\n%s", heading, r.err)
	}
	line := strings.SplitN(r.err[at:], "\n", 3)[1]
	if want := "work, " + i18n.T("cli.sync.also.archive", "list", "personal"); !strings.Contains(line, want) {
		t.Errorf("update line = %q, want %q", line, want)
	}
}

// A plan with only conflicts left never says every list is up to date; it warns about them.
func TestSyncOnlyConflicts(t *testing.T) {
	f := chatFixture(t)
	for _, id := range []string{"c1", "c2"} {
		card := filepath.Join(f.listDir(work), "local_"+id+".json")
		f.put(filepath.Join(f.listDir(pers), "local_"+id+".json"), f.read(card))
	}
	f.put(filepath.Join(f.listDir(work), "deleted_"+s3), strconv.FormatInt(time.Now().Add(-48*time.Hour).UnixMilli(), 10))
	r := f.ok("sync", "--to", "work", "--yes")
	if strings.Contains(r.out+r.err, i18n.T("cli.plan.sync.nothing")) {
		t.Errorf("a conflicts-only sync says nothing is left to do:\n%s%s", r.err, r.out)
	}
	if !strings.Contains(r.out, i18n.T("cli.sync.conflicts", "n", 1)) {
		t.Errorf("a conflicts-only sync warns about the conflict:\n%s", r.out)
	}
}
