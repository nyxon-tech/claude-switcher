package cli

import (
	"context"
	"net/http"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/nyxon-tech/claude-switcher/v3/internal/i18n"
	"github.com/nyxon-tech/claude-switcher/v3/internal/update"
)

func (a *app) windowCommand() *cobra.Command {
	var install bool
	c := a.command("window", "window", "more", nargs(0, 0), func(cmd *cobra.Command, _ []string) error {
		return a.openWindow(cmd.Context(), install)
	})
	c.Flags().BoolVar(&install, "install", false, a.txt(i18n.T("cli.flag.window-install")))
	return c
}

// openWindow opens the window, and gets it first when it is not here or came with another
// release. With install it only gets it, without asking: the installers run that.
func (a *app) openWindow(ctx context.Context, install bool) error {
	w, ok := update.FindWindow()
	if !ok {
		return errText("cli.err.no-window")
	}
	have, want := w.Version(), a.build.Version
	if have == "" && !install {
		if err := a.confirm(ctx, i18n.T("cli.window.ask")); err != nil {
			return err
		}
	}
	if have == "" || have != want && want != "dev" {
		if err := a.getWindow(ctx, w, want); err != nil {
			return err
		}
	}
	if install {
		return a.result(map[string]any{"installed": w.Exe}, "cli.window.installed")
	}
	cmd := exec.Command(w.Exe)
	if app := w.App(); app != "" {
		cmd = exec.Command("open", app)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// getWindow downloads the window of a release; a development build takes the latest one.
func (a *app) getWindow(ctx context.Context, w update.Window, version string) error {
	engine, err := os.Executable()
	if err != nil {
		return err
	}
	return a.spin(ctx, func() string { return i18n.T("cli.window.downloading") }, func(ctx context.Context) (err error) {
		if version == "dev" {
			if version, err = update.Latest(ctx, http.DefaultClient); err != nil {
				return err
			}
		}
		return w.Install(ctx, http.DefaultClient, version, engine)
	})
}
