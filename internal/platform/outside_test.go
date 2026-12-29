package platform

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// programs are what the test binary runs as when a test starts it with their name.
var programs = map[string]func(args []string){
	"outside": func(args []string) { // writes the arguments after the first to the file it names
		part := args[0] + ".tmp"
		if err := os.WriteFile(part, []byte(strings.Join(args[1:], "\n")), 0o600); err == nil {
			_ = os.Rename(part, args[0])
		}
	},
}

func TestMain(m *testing.M) {
	if len(os.Args) > 2 && programs[os.Args[1]] != nil {
		programs[os.Args[1]](os.Args[2:])
		return
	}
	os.Exit(m.Run())
}

func TestStartOutside(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	said := filepath.Join(t.TempDir(), "said")
	args := []string{"switch", "my work", `a "quoted" one\`, "حساب", ""}
	if err := StartOutside(exe, append([]string{"outside", said}, args...)...); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		if data, err := os.ReadFile(said); err == nil {
			if got := strings.Split(string(data), "\n"); !slices.Equal(got, args) {
				t.Fatalf("arguments = %q, want %q", got, args)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the program did not run")
}

func TestStartOutsideMissing(t *testing.T) {
	if err := StartOutside(filepath.Join(t.TempDir(), "nothing.exe")); err == nil {
		t.Fatal("starting a program that is not there reported no error")
	}
}
