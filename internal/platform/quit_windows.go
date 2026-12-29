package platform

import (
	"slices"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// quitTime is how long Desktop gets to save its state and end once it agreed to quit.
const quitTime = 10 * time.Second

// Quit closes Desktop the way Windows does when an installer needs an app closed. Closing its
// window would only hide it in the tray, but on the end of a session it quits as if the user had
// chosen Quit there. When it refuses or does not go, the user has to: ErrManualQuit.
func (desktop) Quit() error {
	all, err := processes()
	if err != nil {
		return err
	}
	ps := appProcesses(all)
	if len(ps) > 0 && !endSession(ps) {
		return ErrManualQuit
	}
	for deadline := time.Now().Add(quitTime); len(ps) > 0; ps = appProcesses(all) {
		if time.Now().After(deadline) {
			return ErrManualQuit
		}
		time.Sleep(100 * time.Millisecond)
		if all, err = processes(); err != nil {
			return err
		}
	}
	return nil
}

var procSendMessageTimeout = windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")

const (
	wmQueryEndSession  = 0x0011
	wmEndSession       = 0x0016
	endSessionCloseApp = 0x1
	smtoAbortIfHung    = 0x2
	replyTime          = 5 * time.Second
)

// endSession asks every top-level window of ps, hidden ones too, whether its session may end and
// then tells them that it does, or that it goes on when one refused. It reports whether they
// agreed. https://learn.microsoft.com/windows/win32/rstmgr/guidelines-for-applications
func endSession(ps []Proc) bool {
	hwnds := windowsOf(ps)
	agreed := len(hwnds) > 0
	for _, h := range hwnds {
		if answer, answered := send(h, wmQueryEndSession, 0); answered && answer == 0 {
			agreed = false
		}
	}
	var ending uintptr
	if agreed {
		ending = 1
	}
	for _, h := range hwnds {
		send(h, wmEndSession, ending)
	}
	return agreed
}

// send delivers an end-of-session message and waits for the window's answer, not longer than
// replyTime and not at all for a window that hangs.
func send(h windows.HWND, msg, wParam uintptr) (answer uintptr, answered bool) {
	ok, _, _ := procSendMessageTimeout.Call(uintptr(h), msg, wParam, endSessionCloseApp,
		smtoAbortIfHung, uintptr(replyTime.Milliseconds()), uintptr(unsafe.Pointer(&answer)))
	return answer, ok != 0
}

// collectWindow adds a window to the slice its second argument points to. Callbacks are never
// freed, so there is one for the whole program.
var collectWindow = windows.NewCallback(func(h windows.HWND, found *[]windows.HWND) uintptr {
	*found = append(*found, h)
	return 1 // go on
})

func windowsOf(ps []Proc) []windows.HWND {
	var all []windows.HWND
	_ = windows.EnumWindows(collectWindow, unsafe.Pointer(&all)) // what it found before an error still counts
	return slices.DeleteFunc(all, func(h windows.HWND) bool {
		var pid uint32
		_, _ = windows.GetWindowThreadProcessId(h, &pid)
		return !slices.ContainsFunc(ps, func(p Proc) bool { return p.PID == int(pid) })
	})
}
