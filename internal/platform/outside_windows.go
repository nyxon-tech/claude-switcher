package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

// createHidden has Windows itself start the command line in outsideCommand, with no window.
const createHidden = `$ErrorActionPreference = 'Stop'
$hidden = New-CimInstance -CimClass (Get-CimClass Win32_ProcessStartup) -Property @{ ShowWindow = [uint16]0 } -ClientOnly
$made = Invoke-CimMethod Win32_Process Create -Arguments @{ CommandLine = $env:` + outsideCommand + `; ProcessStartupInformation = $hidden }
exit $made.ReturnValue`

const outsideCommand = "CLAUDE_SWITCHER_COMMAND"

// StartOutside starts a program that keeps running when Desktop, and everything started from
// inside it, goes away. A child of ours would not: Desktop ends its process tree when it quits,
// and its Store package keeps children in its container. So WMI starts it, as a child of nobody.
// It gets the user's own environment, not ours.
func StartOutside(exe string, args ...string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return fmt.Errorf("start in the background: %w", err)
	}
	cmd := exec.Command(filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"),
		"-NoProfile", "-NonInteractive", "-Command", createHidden)
	cmd.Env = append(os.Environ(), outsideCommand+"="+windows.ComposeCommandLine(append([]string{exe}, args...)))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("start in the background: %w: %s", err, out)
	}
	return nil
}
