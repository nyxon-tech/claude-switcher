package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/nyxon-tech/claude-switcher/v3/internal/i18n"
	"github.com/nyxon-tech/claude-switcher/v3/internal/ops"
	"github.com/nyxon-tech/claude-switcher/v3/internal/platform"
	"github.com/nyxon-tech/claude-switcher/v3/internal/store"
)

// A switch asked for inside Claude Desktop (by the mod, or by Claude itself) cannot run there:
// it closes Desktop, and everything started from Desktop goes with it. So `switch --background`
// checks everything it can, starts switchNowCommand outside Desktop and returns.
const switchNowCommand = "_switch"

// startOutside is swapped by tests.
var startOutside = platform.StartOutside

var (
	// settle leaves whoever asked for the switch the time to say so before Desktop closes.
	settle = 1500 * time.Millisecond
	// closingWait is how long Desktop gets to close. Its Cowork machine shuts down slowly.
	closingWait = time.Minute
	// staleSwitch is when a background switch that never finished no longer counts as running.
	staleSwitch = 3 * time.Minute
)

type switchFlags struct {
	background bool
	bring      string // the Claude Code session to have in the other account too
}

func (f *switchFlags) register(cmd *cobra.Command, a *app) {
	cmd.Flags().BoolVar(&f.background, "background", false, a.txt(i18n.T("cli.flag.background")))
	cmd.Flags().StringVar(&f.bring, "bring", "", a.txt(i18n.T("cli.flag.bring")))
}

// switchLater starts a background switch to name.
func (a *app) switchLater(env *ops.Env, name, bring string) error {
	if _, err := env.CanSwitch(name); err != nil {
		return err
	}
	if b, ok := env.Vault.Background(); ok && b.Running(time.Now(), staleSwitch) {
		return &ops.Error{Code: ops.Busy}
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// Started outside, it does not get our environment on Windows, so it is told where things are.
	args := []string{switchNowCommand, name, "--bring", bring, "--vault-dir", absolute(env.Vault.Dir), "--projects-dir", absolute(env.Projects)}
	if a.flags.dataDir != "" {
		args = append(args, "--data-dir", absolute(a.flags.dataDir))
	}
	if a.flags.noLaunch {
		args = append(args, "--no-launch")
	}
	state := store.Background{To: name, State: store.SwitchStarting, At: time.Now()}
	if err := env.Vault.SetBackground(state); err != nil {
		return err
	}
	if err := startOutside(exe, args...); err != nil {
		state.State, state.Error = store.SwitchFailed, err.Error()
		return errors.Join(err, env.Vault.SetBackground(state))
	}
	return a.result(map[string]any{"profile": name, "changed": true, "background": true}, "cli.switch.background", "name", name)
}

func absolute(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// switchNow is the part of a background switch that runs outside Desktop. Nobody sees its
// output: it leaves what became of it in the vault, and Desktop opens again either way.
func (a *app) switchNow(cmd *cobra.Command, args []string, bring string) error {
	env, err := a.open()
	if err != nil {
		return err
	}
	state := store.Background{To: args[0], State: store.SwitchRunning, At: time.Now()}
	if err := env.Vault.SetBackground(state); err != nil {
		return err
	}
	time.Sleep(settle)
	closed, err := a.switchClosed(cmd.Context(), env, args[0], bring)
	state.State, state.At = store.SwitchDone, time.Now()
	if err != nil {
		state.State, state.Error = store.SwitchFailed, err.Error()
	}
	if closed && !a.flags.noLaunch {
		a.relaunch = env // once the outcome is written, for the mod to read when it is back
	}
	return errors.Join(err, env.Vault.SetBackground(state))
}

// switchClosed closes Desktop and switches. closed is false when Desktop refused to quit.
func (a *app) switchClosed(ctx context.Context, env *ops.Env, name, bring string) (closed bool, err error) {
	if err := env.Desktop.Quit(); err != nil {
		if errors.Is(err, platform.ErrManualQuit) {
			err = &ops.Error{Code: ops.DesktopRunning}
		}
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, closingWait)
	defer cancel()
	if err := env.WaitClosed(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			err = &ops.Error{Code: ops.DesktopRunning}
		}
		return true, err
	}
	return true, env.SwitchWith(name, bring)
}

// recordLimits keeps what Claude Code told the mod about an account's usage limits, so every
// account's can be shown side by side, also the ones not in use.
func (a *app) recordLimits(_ *cobra.Command, args []string) error {
	l := store.Limits{Seen: time.Now()}
	if err := json.Unmarshal([]byte(args[1]), &l.Limits); err != nil {
		return err
	}
	return a.vault.SetLimits(args[0], l)
}

// modCommands are for the mod in Claude Code and for switchLater, not for people.
func (a *app) modCommands() []*cobra.Command {
	var bring string
	now := &cobra.Command{Use: switchNowCommand + " <profile>", Hidden: true, Args: nargs(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error { return a.switchNow(cmd, args, bring) }}
	now.Flags().StringVar(&bring, "bring", "", "")
	limits := &cobra.Command{Use: "_limits <account> <json>", Hidden: true, Args: nargs(2, 2), RunE: a.recordLimits}
	return []*cobra.Command{now, limits}
}
