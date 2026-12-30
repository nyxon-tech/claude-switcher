<p align="center">
  <img src="./assets/readme/hero.webp" width="100%" alt="Claude Switcher in use: a press on another account turns the window to its colours, then a chat is copied to that account and the message has an Undo button">
</p>

<h1 align="center">Claude Switcher</h1>

<p align="center">
  All your Claude Desktop accounts in one small window.<br>
  Switch with a click, take your chats along, and see what is left of every limit.
</p>

<p align="center">
  <a href="https://github.com/nyxon-tech/claude-switcher/releases/latest"><img src="https://img.shields.io/github/v/release/nyxon-tech/claude-switcher?style=flat-square&color=a8b2ff&labelColor=303345&label=release" alt="Latest release"></a>
  <a href="https://github.com/nyxon-tech/claude-switcher/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/nyxon-tech/claude-switcher/ci.yml?branch=main&style=flat-square&color=a8b2ff&labelColor=303345&label=tests" alt="Tests"></a>
  <img src="https://img.shields.io/badge/Windows%20%C2%B7%20macOS%20%C2%B7%20Linux-a8b2ff?style=flat-square&labelColor=303345" alt="Windows, macOS and Linux">
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-a8b2ff?style=flat-square&labelColor=303345" alt="MIT license"></a>
</p>

<p align="center">
  <b>English</b> &nbsp;·&nbsp; <a href="./README.fa.md">فارسی</a>
</p>

<p align="center">
  <a href="#install">Install</a> &nbsp;·&nbsp;
  <a href="#the-window">Window</a> &nbsp;·&nbsp;
  <a href="#inside-claude">Inside Claude</a> &nbsp;·&nbsp;
  <a href="#in-the-terminal">Terminal</a> &nbsp;·&nbsp;
  <a href="#how-it-works">How it works</a>
</p>

Claude Desktop is signed into one account at a time. Changing it means logging out and in again, and every account has its own Code sidebar, so the chats you had a minute ago look gone.

**Claude Switcher** keeps each login and changes between them in seconds. Your Code chats from every account are in one list, and any of them can go where you need it. Every change to a chat can be undone. It all happens on your computer, with files that are already there.

## Install

**Windows** (PowerShell)

```powershell
irm https://raw.githubusercontent.com/nyxon-tech/claude-switcher/main/install.ps1 | iex
```

**macOS and Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/nyxon-tech/claude-switcher/main/install.sh | sh
```

Then open **Claude Switcher** from the Start menu, or from the Applications folder in your home folder on a Mac. In a terminal it is `claude-switcher`.

The scripts take the latest release, check it against its SHA-256 checksums and install it for you alone, with no admin rights. The window runs on Windows and on Macs with Apple silicon and macOS 15 or later; the terminal app runs on those, on Intel Macs and on Linux. Coming from an older version? Run the same line. Your saved logins stay as they are.

## The window

<p align="center">
  <img src="./assets/readme/pages.webp" width="100%" alt="Three pages of the window: the chats of every account, one chat with the accounts it can go to, and usage by day, model and project">
</p>

- **Press an account to switch.** Claude closes, its login changes, and Claude opens again. For the first seconds you can still cancel.
- **Your last chat comes along**, so you go on where you were. One switch turns that off.
- **Every chat, one search.** Coloured dots show which accounts have a chat. Copy it, move it, or save it as a web page.
- **Tidy up in one press.** Make every account show the same chats, or bring back the ones that fell out of the sidebar.
- **Undo** is in the message after each change to a chat, and later under Activity.

It opens as Liquid Glass. The other theme is coloured cards, and both come light and dark.

<p align="center">
  <img src="./assets/readme/themes.webp" width="100%" alt="The two themes, Liquid Glass and coloured cards, each in dark and light">
</p>

### Small and fast

<p align="center">
  <a href="https://github.com/anomalyco/blood"><img src="./assets/readme/blood.svg" width="230" alt="Blood"></a>
</p>

The window is written in [Blood](https://github.com/anomalyco/blood), a young language that makes one small native program and draws straight on the graphics card. There is no browser inside.

| 2 MB | under 1 ms | 0.1% | 0 |
| :-: | :-: | :-: | :-: |
| the whole window | to build a frame, where a 60 Hz screen waits 16.7 ms for one | of the processor while it is open and at rest | reads while another window is in front |

<sub>Processor and reads were measured on a laptop with Windows 11. Settings shows how fast your own computer builds a frame.</sub>

The window reads nothing of Claude's itself: the program behind it does, the same one you use in the terminal. The window is new, so if something in it goes wrong, please [tell us](https://github.com/nyxon-tech/claude-switcher/issues); the terminal app does the same work.

## Inside Claude

There is a button for Claude Desktop itself, as a plugin for Claude Code. It puts one line above the prompt with what is left of your limits and a list of your accounts. Type this into Claude Code once:

```text
/plugin install switch-account --marketplace nyxon-tech/claude-switcher
```

Pick an account there, or type `/switch work`, and the chat you are in comes along. This is also what tells the window how much is left of each account.

## In the terminal

<p align="center">
  <img src="./assets/readme/terminal.webp" width="100%" alt="The terminal app: chats of every account in one searchable list, with a preview of the selected one">
</p>

`claude-switcher` opens a full-screen app with everything the window does, and more: a preview of any chat, a check of your setup, and what each change did. It takes the keyboard and the mouse. Every action is also a command, with `--json` output and stable exit codes.

Titles in Persian, Arabic and Hebrew read correctly, letters joined and from right to left, even in terminals that cannot do that themselves, such as Windows Terminal.

<details>
<summary><b>All commands</b></summary>

```text
claude-switcher                                 open the app
claude-switcher window                          open the window
claude-switcher list                            saved accounts and chat lists
claude-switcher switch <profile>                switch Claude Desktop to a saved account
claude-switcher save <name>                     save the account Desktop is signed into
claude-switcher add <name>                      get Desktop ready to sign into another account
claude-switcher rename <old> <new>              rename a saved account
claude-switcher remove <name>                   forget a saved account; its chats stay

claude-switcher chats [list] [--lost]           chats, newest first, or the ones to recover
claude-switcher copy --from A --to B <ids...>   copy chats to another account
claude-switcher move --from A --to B <ids...>   move chats to another account
claude-switcher sync --to <list>                make every chat list match this one
claude-switcher rescue [--to <list>] [--all]    recover chats no sidebar shows
claude-switcher export <id> [--format md]       save a chat as a web page or Markdown
claude-switcher undo                            undo the last change
claude-switcher history                         every change made

claude-switcher usage                           tokens by model and project
claude-switcher doctor                          check the setup
claude-switcher config [get|set|list]           settings
claude-switcher update                          update to the latest release
claude-switcher version                         version and build details
```

`switch` also takes `--bring <session>` to take a chat along, `--background` to switch from inside Claude Desktop, and `--force-quit` for when Desktop does not close.

For every command: `--json`, `--yes`, `--no-launch` (leave Desktop closed), `--theme`, `--rtl auto|app|terminal|off` (how right-to-left titles are drawn). Exit codes: 0 done, 1 error, 2 wrong usage, 3 refused by a safety check, 4 not found, 5 cancelled.

</details>

## How it works

Claude Desktop keeps three things on disk, and Claude Switcher treats each one differently.

<p align="center">
  <img src="./assets/readme/how-it-works.svg" width="100%" alt="Claude Desktop keeps login files, one chat list per account, and a shared chat history. Switching swaps the login files, chat moves edit the per-account lists, and recovery rebuilds entries from the history, which is never modified">
</p>

- **Switching** copies Desktop's login files (`config.json`, cookies, local storage, a few MB) between its data folder and `~/.claude-instances/<profile>`. Desktop rewrites those files when it quits, so it is asked to quit first and opened again after. All of the files change or none do.
- **Chats** live in two places. The history is one file per conversation, shared by every account, and is only ever read. The sidebar is a small record per chat, kept for each account. Copying a chat copies that record. The newer copy always wins.
- **Sync** takes one account as the example: chats you deleted or archived there are deleted or archived everywhere. A chat you went on with somewhere else after that is left alone.
- **Safety.** Before a login is saved over, it checks that Desktop is still signed into that same account, and refuses otherwise. Every change to a chat is written down with a backup first. What it does not know in a record is kept byte for byte.
- **Network.** It asks GitHub once a day whether there is a new release, which you can turn off, and downloads from GitHub when you update it or first open the window. Nothing about you or your chats is sent anywhere.

| | Windows | macOS | Linux |
| --- | --- | --- | --- |
| Desktop data | `%LOCALAPPDATA%\Claude-Data\claude_pzs8sxrjxfjjc` (older builds: `%LOCALAPPDATA%\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming\Claude`; standalone installer: `%APPDATA%\Claude`) | `~/Library/Application Support/Claude` | `~/.config/Claude` |
| Chat history | `%USERPROFILE%\.claude\projects` | `~/.claude/projects` | `~/.claude/projects` |
| Saved logins | `%USERPROFILE%\.claude-instances` | `~/.claude-instances` | `~/.claude-instances` |

## Questions

<details>
<summary><b>Does it log me out of anything?</b></summary>

No. It never presses Log out and never signs in for you. Logging out can end a saved login, which is why adding an account opens Desktop signed out instead.
</details>

<details>
<summary><b>Where are my logins, and is that safe?</b></summary>

In `~/.claude-instances`, as copies of the files Desktop keeps in its own folder, readable only by your user. The cookies in them are encrypted with a key that stays with your user account on this computer, so a copy is useless elsewhere. Do not share or sync that folder.
</details>

<details>
<summary><b>Does it switch by itself when a limit is used up?</b></summary>

No, and it will not. It shows what is left and when a limit refills; switching is always your press. It is for accounts that are yours, such as one from work and one of your own, and does not change what each of them allows.
</details>

<details>
<summary><b>I only use Claude Code in a terminal. Is it any use?</b></summary>

Chats you ran in a terminal show up as lost ones, and you can put them in the sidebar of any account.
</details>

<details>
<summary><b>A Persian or Arabic title looks mirrored in the terminal.</b></summary>

Change *Right-to-left text* in Settings. Most terminals do not join these letters or order them from right to left, so Claude Switcher does it for them, and leaves it to the ones that can (macOS Terminal, iTerm2 3.7 or later, Konsole). If it takes yours for the wrong kind, that setting corrects it.
</details>

## Build from source

```sh
git clone https://github.com/nyxon-tech/claude-switcher
cd claude-switcher
go test ./...
go run ./cmd/claude-switcher
```

`go run ./tools/demodata -out demo` writes a made-up setup, three accounts and a few dozen chats, and prints the flags that point Claude Switcher at it, so you can try everything away from your real Claude folders. The window needs [Blood](https://github.com/anomalyco/blood) as well; `./scripts/window-pictures.sh` builds it and draws every page. [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md) explains how the code is organised.

If Claude Switcher saves you some logging in and out, a star helps others find it.

## Credits

Claude Switcher started as a fork of **[claude-profile-switcher](https://github.com/NeezerGu/claude-profile-switcher) by [@NeezerGu](https://github.com/NeezerGu)**, which worked out which of Desktop's files make up a login and how to swap them safely around the Cowork VM. Thank you for building it and sharing it under MIT; this project would not exist without it.

Two forks of this project gave back to it. Sync comes from **[@Xxx00xxX33](https://github.com/Xxx00xxX33/claude-switcher)**, and the login changes that happen whole or not at all from **[@JittoJoseph](https://github.com/JittoJoseph/claude-switcher)**.

The terminal app is built with [Bubble Tea, Lip Gloss and Fang](https://github.com/charmbracelet) by Charm, the window with [Blood](https://github.com/anomalyco/blood) and Nyxon, our own typeface. The files in [window/fonts](./window/fonts/LICENSE.txt) have licences of their own; everything else is under the [MIT License](./LICENSE).

Unofficial. Not affiliated with or endorsed by Anthropic. Claude is a trademark of Anthropic.

<p align="center">
  <a href="https://github.com/nyxon-tech"><img src="./assets/readme/made-by-nyxon.svg" width="220" alt="Made by Nyxon"></a>
  &nbsp;
  <a href="https://github.com/Emadhabibnia1385"><img src="./assets/readme/powered-by-emad.svg" width="220" alt="Powered by Emad Habibnia"></a>
  &nbsp;
  <a href="https://github.com/Parsa5436"><img src="./assets/readme/powered-by-parsa.svg" width="290" alt="Powered by Parsa Amirabadi Zadeh"></a>
</p>
