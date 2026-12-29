#!/bin/sh
# Installs the packed window with `claude-switcher window --install` from a release served on this
# computer, opens it on made-up accounts and takes a picture of the screen into window/pictures.
# Fails when the window does not stay open. For CI: it writes to the user's own folders.
# Run window-archive.sh and window-pictures.sh first.
set -eu
cd "$(dirname "$0")/.."
case "$(uname -s)" in
  Darwin) exe= programs="$HOME/.local/bin" python=python3 ;;
  *) exe=.exe programs="$(cygpath "$LOCALAPPDATA")/Programs/claude-switcher" python=python ;;
esac
version=0.0.1
release="window/dist/release/download/v$version"
mkdir -p "$release" "$programs"
cp window/dist/claude-switcher-window_* "$release/"
(cd "$release" && shasum -a 256 claude-switcher-window_* | sed 's/ \*/  /' > checksums.txt)
"$python" -m http.server 8765 --bind 127.0.0.1 --directory window/dist/release > /dev/null 2>&1 &
server=$!
trap 'kill $server' EXIT
module=github.com/nyxon-tech/claude-switcher/v3/internal/update
go build -ldflags "-X main.version=$version -X $module.Releases=http://127.0.0.1:8765" -o "$programs/claude-switcher$exe" ./cmd/claude-switcher
sleep 1
"$programs/claude-switcher$exe" window --install

demo="$PWD/window/pictures/demo"
shot="$PWD/window/pictures/opened.png"
if [ -z "$exe" ]; then
  app="$HOME/Applications/Claude Switcher.app"
  ls -l "$app/Contents/MacOS"
  otool -L "$app/Contents/MacOS/claude-switcher-window"
  defaults read com.apple.universalaccess || true
  open "$app" --args --data-dir "$demo/claude" --vault-dir "$demo/vault" --projects-dir "$demo/projects"
  sleep 10
  screencapture -x "$shot"
  pgrep -fl claude-switcher-window
else
  ls -l "$programs" "$programs/window"
  objdump -p "$programs/window/claude-switcher-window.exe" | grep -i "dll name\|subsystem"
  demo=$(cygpath -w "$demo")
  "$programs/window/claude-switcher-window.exe" --data-dir "$demo\\claude" --vault-dir "$demo\\vault" --projects-dir "$demo\\projects" &
  sleep 10
  SHOT=$(cygpath -w "$shot") powershell -NoProfile -Command '
    $ErrorActionPreference = "Stop"
    Add-Type -AssemblyName System.Windows.Forms, System.Drawing
    $s = [Windows.Forms.SystemInformation]::VirtualScreen
    $b = New-Object Drawing.Bitmap $s.Width, $s.Height
    [Drawing.Graphics]::FromImage($b).CopyFromScreen($s.Location, [Drawing.Point]::Empty, $s.Size)
    $b.Save($env:SHOT)
    Get-Process claude-switcher-window | Format-List MainWindowTitle, Path, FileVersion, WorkingSet64'
fi
