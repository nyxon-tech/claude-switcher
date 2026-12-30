# Architecture

Claude Switcher is a Go program that switches Claude Desktop between saved accounts and manages the
Code-tab chats of every account. It is the only part that reads or writes anything of Claude's, and the
terminal app is built into it. The window (`window/`, written in Blood) and the button inside Claude
(`mod/`, a plugin for Claude Code) run it with `--json` and draw what it answers.

It only touches files on this machine. It asks GitHub for the latest release once a day, which can be
turned off, and downloads from there for `update` and for the window; both check the release's
`checksums.txt`.

```
cmd/claude-switcher        main: builds the CLI and runs it
internal/platform          where Claude Desktop lives on each OS, its processes, quit and launch
internal/claude            Desktop's chat records ("cards") and chat lists ("spaces")
internal/transcript        Claude Code transcripts: metadata, messages, export, usage
internal/store             our own state: saved logins, current profile, journal, limits, settings
internal/files             how files are written and swapped: whole or not at all
internal/ops               every action (switch, copy, rescue, undo...). The only writer of Claude data
internal/rtl               right-to-left user data in terminals: letter joining and right-to-left order
internal/i18n              the English catalogs of every text, numbers, dates, relative time
internal/ui                theme, brand, layout helpers and the full-screen app (Bubble Tea)
internal/update            finds, checks and installs a release, and the window that comes with it
internal/cli               commands (Cobra + Fang); every UI action is also a command
window                     the window, in Blood; its fonts are made by scripts/window-fonts.py
mod                        the plugin for Claude Code: a line above the prompt, and /switch
```

Dependencies point downwards only: `cli` and `ui` use `ops`; `ops` uses `platform`, `claude`,
`transcript` and `store`; `claude` uses `transcript`; `rtl` and `i18n` use nothing of ours. `window`
and `mod` import nothing: the command line is all they know.

## Data on disk

| What | Where |
|---|---|
| Desktop data folder | Windows MSIX `%LOCALAPPDATA%\Claude-Data\claude_pzs8sxrjxfjjc` (older builds: `%LOCALAPPDATA%\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming\Claude`), Windows classic `%APPDATA%\Claude`, macOS `~/Library/Application Support/Claude`, Linux `~/.config/Claude` |
| Chat lists | `<data>/claude-code-sessions/<accountUuid>/<orgUuid>/local_<uuid>.json` (one card per chat), `deleted_<cliSessionId>` tombstones |
| Transcripts | `~/.claude/projects/<slug>/<cliSessionId>.jsonl` (or `$CLAUDE_CONFIG_DIR/projects`), shared by every account |
| Signed-in account | `<data>/config.json` key `lastKnownAccountUuid` |
| Our vault | `~/.claude-instances/` (same layout as v2): `<profile>/` login snapshot + `_account`, `_current_profile`, `_journal/<stamp>/journal.json`, `settings.json`, `cache/`, and since v4 `<profile>/_colour`, `_archived.json`, `_limits/<accountUuid>.json`, `_background.json` (how the last switch from inside Claude went) and `_lock` |

Login items swapped per profile (missing ones are skipped): `config.json`, `Preferences`, `DIPS`,
`DIPS-wal`, `SharedStorage`, `SharedStorage-wal`, `InterestGroups`, `InterestGroups-wal`, `Cookies`,
`Cookies-journal`, `ant-did`, `buddy-tokens.json`, `plan-usage-history.json`,
`cowork-enabled-cli-ops.json` and the folders `Local Storage`, `Session Storage`, `Network`,
`IndexedDB`, `WebStorage`, `Shared Dictionary`.

Never touched: `Local State` (holds the cookie encryption key), `claude_desktop_config.json`,
`vm_bundles`, `claude-code*`, `claude-code-sessions` (already per account), the macOS Keychain,
`~/.claude/.credentials.json`, `~/.claude/config.json`.

## Rules every change must keep

1. **Claude's data is only written by `ops`, and only while Desktop is closed.** Every write goes
   through the journal first, so `undo` restores the exact bytes.
2. **Cards are rewritten losslessly.** A card is a `map[string]json.RawMessage`; fields we do not
   own are kept byte for byte. Files are written compact, UTF-8 without a BOM, via a temp file and
   rename.
3. **Newest wins.** When two accounts hold the same chat, the card with the larger `lastActivityAt`
   is the current one. Copy, move and sync never replace a newer card with an older one; a sync
   also writes a card just as new when only its archived state differs. A chat's archived state is
   the one a list changed it to since the last sync (the vault's `_archived.json` records each
   list's state after every sync, journaled); with no such change, or when the list synced from
   changed it, that list's state; with no record of the chat at all, archived if any list has it
   archived. When the list synced from has a `deleted_` marker for one of a chat's transcripts and
   no card of it used after the marker, sync deletes the chat's cards from every list, that one
   included (a card older than its own marker is a leftover), backing each up in the journal first;
   a copy used after the marker is a conflict and left alone. Sync also removes a list's own
   `deleted_` markers for the chats it writes there, journaled the same way.
4. **A chat is several transcripts.** A card's `cliSessionId` is the current part and
   `priorCliSessionIds` lists older parts. Rescue never offers an older part, a tombstoned chat, or
   a chat another card already titles in the same project.
5. **No credentials are read.** Login items are copied as opaque files. Only the
   `lastKnownAccountUuid` key of `config.json` is parsed.
6. **Every string shown in a terminal goes through `rtl`.** The interface is English, but user
   data (chat titles, prompts, project folders, list and profile names) may be Persian, Arabic or
   Hebrew. `rtl` joins its letters and reorders it in terminals that cannot (Windows Terminal,
   conhost, VS Code) and leaves it alone in terminals that can (macOS Terminal, iTerm2 3.7+,
   Konsole).

## The window

`_window` prints everything the window shows as one JSON snapshot, in finished words, so a time or a
count reads the same everywhere; `_window-usage` prints the usage page. Every press runs an ordinary
command and then reads the snapshot again. `windowProtocol` goes up when a window from another release
could misread it.

```
state.blood        what is shown and how each message changes it; no side effects, so tests run it
engine.blood       finds and runs claude-switcher, reads its answers
main.blood         the loop: one job at a time on a thread of its own, the window never waits
look.blood         colours, type, springs; Look is the theme as the pages see it
glass.blood        Liquid Glass, see below
pane.blood         panels of either theme
rtl.blood          Persian and Arabic, joined and ordered as internal/rtl does it, on the same test lines
accounts, chats, pages, sheets, parts        the screens
```

**Glass.** Behind everything hangs a picture of five soft discs of light, worked out from a formula. A
piece of glass is a mesh of triangles that asks the same formula again, at points pushed outward near
its rim, the way a thick curved edge bends what lies behind it. So nothing is read back from the
screen, and it looks the same on every system. Glass never lies on glass. With *reduce
transparency* on it turns nearly solid; with *reduce motion* on the springs are gone.

**Motion** is springs throughout, so everything can be interrupted and goes on from where it is. The
two edges of a card have springs of their own, which is why it stretches on its way.

`scripts/window-pictures.sh` draws every page in both themes, light and dark. CI does that on Windows
and on a Mac, then installs the window from a release served locally, opens it on the desktop and
photographs it.

## Extending

- **A new OS or install type:** add a file in `internal/platform` that returns an `Install` and
  implements `Desktop`.
- **Text:** every string lives in `internal/i18n/locales/en/*.json`; the catalog tests check that
  each key the code names exists. The interface is English only. A language would go in
  `locales/<lang>/` with the same files, keys and placeholders, plus a way to pick it in `i18n`.
- **A new command:** add an `ops` function, then a command in `internal/cli` and, if it needs a
  screen, a screen in `internal/ui`. Commands accept `--json` and return stable exit codes.
- **A theme:** the terminal's palettes are in `internal/ui/theme.go`, the window's in `window/look.blood`.
- **A page of the window:** a `Page` in `state.blood`, its drawing in `pages.blood`, and what it shows in
  `internal/cli/window.go`.
