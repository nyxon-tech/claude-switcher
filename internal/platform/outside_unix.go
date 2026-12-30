//go:build darwin || linux

package platform

import (
	"fmt"
	"os/exec"
	"syscall"
)

// StartOutside starts a program that keeps running when Desktop, and everything started from
// inside it, goes away: it gets a session of its own.
func StartOutside(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start in the background: %w", err)
	}
	return cmd.Process.Release()
}
