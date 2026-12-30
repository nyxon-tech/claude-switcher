#!/bin/sh
# Draws every screen of the window on made-up accounts into window/pictures, to look at after a
# change. Needs Go, and Blood on the PATH: https://github.com/anomalyco/blood
set -eu
cd "$(dirname "$0")/.."
case "$(go env GOOS)" in windows) exe=.exe ;; *) exe= ;; esac
go build -o "window/claude-switcher$exe" ./cmd/claude-switcher
demo=window/pictures/demo
rm -rf window/pictures
mkdir -p window/pictures
go run ./tools/demodata -out "$demo"
on="--data-dir pictures/demo/claude --vault-dir pictures/demo/vault --projects-dir pictures/demo/projects"
cd window
for id in $("./claude-switcher$exe" $on chats work --json | sed -n 's/.*"id": "\(local_[^"]*\)".*/\1/p' | head -2); do
  "./claude-switcher$exe" $on copy --from work --to personal --yes "$id" >/dev/null # so there is some activity
done
blood build switcher.main -o "switcher$exe"
for theme in glass cards; do
  for look in dark light; do
    "./claude-switcher$exe" $on config set window-theme $theme >/dev/null
    "./claude-switcher$exe" $on config set window-look $look >/dev/null
    for show in accounts chats usage activity settings add account chat tidy search; do
      page=
      [ $show != chat ] || page="--show chats" # the page a chat opens from
      "./switcher$exe" --headless-render "pictures/$theme-$look-$show.png" --frames 60 $on $page --show $show >/dev/null
    done
  done
done
