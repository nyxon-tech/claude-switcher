#!/bin/sh
# Packs the window for the system this runs on into window/dist: a folder for Windows, an app for
# the Mac. The release carries both; `claude-switcher window` downloads the right one.
#   scripts/window-archive.sh [version]      Needs Blood on the PATH: https://github.com/anomalyco/blood
set -eu
cd "$(dirname "$0")/../window"
version=${1:-0.0.0}
version=${version#v}
numbers=${version%%-*} # 4.0.0-rc.1 is 4.0.0 to Windows and the Mac, which know numbers only
rm -rf dist
mkdir -p dist

cp package.blood dist/package.saved
trap 'mv -f dist/package.saved package.blood' EXIT
sed "s/version: \"[^\"]*\"/version: \"$numbers\"/" dist/package.saved > package.blood
build() { blood build switcher.main --release -o "$1"; }

case "$(uname -s)" in
  Darwin)
    app="dist/Claude Switcher.app/Contents"
    mkdir -p "$app/MacOS" "$app/Resources"
    build "$app/MacOS/claude-switcher-window"
    cp -R fonts "$app/MacOS/fonts"
    cp icon/icon.icns "$app/Resources/icon.icns"
    sed "s/VERSION/$numbers/" Info.plist > "$app/Info.plist"
    plutil -lint "$app/Info.plist"
    COPYFILE_DISABLE=1 tar -czf dist/claude-switcher-window_darwin_arm64.tar.gz -C dist "Claude Switcher.app" ;;
  MINGW* | MSYS*)
    mkdir -p dist/window
    build dist/window/claude-switcher-window.exe
    cp -R fonts dist/window/fonts
    # Not every Windows has Microsoft's C runtime. An app may bring its own copy.
    ls -d "/c/Program Files/Microsoft Visual Studio"/*/*/VC/Redist/MSVC/*/x64/Microsoft.VC*.CRT/vcruntime140.dll | sort | tail -1 |
      while read -r dll; do cp "$dll" dist/window/; done
    test -f dist/window/vcruntime140.dll
    (cd dist/window && 7z a -tzip ../claude-switcher-window_windows_amd64.zip . > /dev/null) ;;
  *) echo "The window is made for Windows and for Macs with Apple silicon." >&2; exit 1 ;;
esac
ls -l dist
