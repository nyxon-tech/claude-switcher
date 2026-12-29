package platform

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// answerEnv makes the test binary act as an app with one hidden window, which answers
// "may your session end?" with the variable's value and prints what it is told afterwards.
const answerEnv = "CLAUDE_SWITCHER_TEST_WINDOW"

func TestMain(m *testing.M) {
	if answer := os.Getenv(answerEnv); answer != "" {
		windowApp(answer == "yes")
		return
	}
	os.Exit(m.Run())
}

func TestEndSession(t *testing.T) {
	for _, c := range []struct {
		answer, told string
		agreed       bool
	}{{"yes", "ends", true}, {"no", "goes on", false}} {
		t.Run(c.answer, func(t *testing.T) {
			app := exec.Command(os.Args[0])
			app.Env = append(os.Environ(), answerEnv+"="+c.answer)
			out, err := app.StdoutPipe()
			if err == nil {
				err = app.Start()
			}
			if err != nil {
				t.Fatal(err)
			}
			defer app.Wait()
			defer app.Process.Kill()
			lines := bufio.NewScanner(out)
			lines.Scan() // the window is there

			if got := endSession([]Proc{{PID: app.Process.Pid}}); got != c.agreed {
				t.Errorf("agreed = %v, want %v", got, c.agreed)
			}
			lines.Scan()
			if got := strings.TrimSpace(lines.Text()); got != c.told {
				t.Errorf("the window was told %q, want %q", got, c.told)
			}
		})
	}
}

func TestEndSessionWithoutWindows(t *testing.T) {
	if endSession([]Proc{{PID: 0x7ffffff0}}) {
		t.Error("nobody was there to agree")
	}
}

type wndClass struct {
	size, style                        uint32
	proc                               uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background windows.Handle
	menu, name                         *uint16
	iconSmall                          windows.Handle
}

func windowApp(mayEnd bool) {
	runtime.LockOSThread()
	user32 := windows.NewLazySystemDLL("user32.dll")
	defProc := user32.NewProc("DefWindowProcW")
	name, _ := windows.UTF16PtrFromString("ClaudeSwitcherTest")
	class := wndClass{name: name, proc: windows.NewCallback(func(h, msg, w, l uintptr) uintptr {
		switch {
		case msg == wmQueryEndSession && mayEnd:
			return 1
		case msg == wmQueryEndSession:
			return 0
		case msg == wmEndSession && w == 1:
			fmt.Println("ends")
			return 0
		case msg == wmEndSession:
			fmt.Println("goes on")
			return 0
		}
		r, _, _ := defProc.Call(h, msg, w, l)
		return r
	})}
	class.size = uint32(unsafe.Sizeof(class))
	if ok, _, err := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		fmt.Println(err)
		return
	}
	n := uintptr(unsafe.Pointer(name))
	if h, _, err := user32.NewProc("CreateWindowExW").Call(0, n, n, 0, 0, 0, 0, 0, 0, 0, 0, 0); h == 0 {
		fmt.Println(err)
		return
	}
	fmt.Println("ready")
	var msg [64]byte // a MSG is 48 bytes; nothing here reads it
	for {
		if r, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0); int32(r) <= 0 {
			return
		}
	}
}
