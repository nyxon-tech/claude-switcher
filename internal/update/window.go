package update

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Window is the app that does what the terminal does with a mouse. It is written in Blood (see
// window/) and comes as an archive of its own beside the release's others.
type Window struct {
	Exe   string // what opens it
	dir   string // where its archive goes
	asset string
}

// FindWindow tells where the window goes on this computer. ok is false where there is none:
// it is built for Windows and for Macs with Apple silicon.
func FindWindow() (w Window, ok bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Window{}, false
	}
	local, err := os.UserCacheDir() // %LocalAppData% on Windows
	if err != nil {
		return Window{}, false
	}
	return windowFor(runtime.GOOS, runtime.GOARCH, home, local)
}

func windowFor(goos, goarch, home, local string) (Window, bool) {
	switch {
	case goos == "windows": // Windows on ARM runs the x64 build
		dir := filepath.Join(local, "Programs", "claude-switcher", "window")
		return Window{dir: dir, Exe: filepath.Join(dir, "claude-switcher-window.exe"), asset: "claude-switcher-window_windows_amd64.zip"}, true
	case goos == "darwin" && goarch == "arm64":
		dir := filepath.Join(home, "Applications")
		return Window{dir: dir, Exe: filepath.Join(dir, "Claude Switcher.app", "Contents", "MacOS", "claude-switcher-window"),
			asset: "claude-switcher-window_darwin_arm64.tar.gz"}, true
	}
	return Window{}, false
}

// App is the folder a Mac opens as an app, "" elsewhere.
func (w Window) App() string {
	app, _, ok := strings.Cut(w.Exe, "/Contents/")
	if !ok {
		return ""
	}
	return app
}

// Version is the release the window here came with, "" when it is not installed.
func (w Window) Version() string {
	if _, err := os.Stat(w.Exe); err != nil {
		return ""
	}
	v, _ := os.ReadFile(w.stamp())
	return string(v)
}

func (w Window) stamp() string { return filepath.Join(filepath.Dir(w.Exe), "version") }

// Install puts the window of a release in its place, over the one that is there. engine is this
// program: an app on a Mac does not see the PATH of a terminal, so it is told where to find it.
func (w Window) Install(ctx context.Context, client *http.Client, version, engine string) error {
	files, err := fetch(ctx, client, version, w.asset)
	if err != nil {
		return err
	}
	for name, data := range files {
		if !filepath.IsLocal(name) {
			return fmt.Errorf("%s holds a file outside its folder: %s", w.asset, name)
		}
		file := filepath.Join(w.dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := replace(file, data); err != nil {
			return err
		}
		Cleanup(file) // the program itself stays aside until it is closed
	}
	if _, err := os.Stat(w.Exe); err != nil {
		return errors.New("no executable in " + w.asset)
	}
	if w.App() != "" {
		link := filepath.Join(filepath.Dir(w.Exe), "claude-switcher")
		_ = os.Remove(link)
		if err := os.Symlink(engine, link); err != nil {
			return err
		}
	}
	return os.WriteFile(w.stamp(), []byte(version), 0o644)
}
