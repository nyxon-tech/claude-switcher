package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/nyxon-tech/claude-switcher/v3/internal/files"
)

// The states of a switch that runs in the background, in order.
const (
	SwitchStarting = "starting"
	SwitchRunning  = "running"
	SwitchDone     = "done"
	SwitchFailed   = "failed"
)

// Background is the last switch that ran in the background. Nobody watches such a switch: it
// closes the app it was started from, so what became of it is read here afterwards.
type Background struct {
	To    string    `json:"to"`
	State string    `json:"state"`
	Error string    `json:"error,omitempty"`
	At    time.Time `json:"at"`
}

// Running reports whether the switch is still under way at now. One that says so for longer than
// stale was cut short, by a restart for example.
func (b Background) Running(now time.Time, stale time.Duration) bool {
	return (b.State == SwitchStarting || b.State == SwitchRunning) && now.Sub(b.At) < stale
}

// SetBackground records where a background switch stands.
func (v Vault) SetBackground(b Background) error {
	data, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return files.Write(v.backgroundPath(), data)
}

// Background returns the last background switch, and false when there was none.
func (v Vault) Background() (b Background, ok bool) {
	data, err := os.ReadFile(v.backgroundPath())
	return b, err == nil && json.Unmarshal(data, &b) == nil
}

func (v Vault) backgroundPath() string { return filepath.Join(v.Dir, "_background.json") }
