package store

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// hold keeps path open the way an antivirus does, sharing nothing, until release is called.
func hold(t *testing.T, path string) (release func()) {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	must(t, err)
	h, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0)
	must(t, err)
	return func() { windows.CloseHandle(h) }
}

// Whichever item another program holds, a login change that fails leaves everything as it was.
func TestHeldItemChangesNothing(t *testing.T) {
	for _, item := range []string{"config.json", "Preferences", filepath.Join("Network", "Cookies")} {
		t.Run(item, func(t *testing.T) {
			v, data := Vault{Dir: t.TempDir()}, t.TempDir()
			fillLogin(t, data, "work")
			must(t, v.SaveLogin("work", data, items))
			fillLogin(t, data, "personal")
			live, saved := login(t, data), hash(t, filepath.Join(v.Dir, "work"))

			release := hold(t, filepath.Join(data, item))
			errs := []error{v.SaveLogin("work", data, items), v.RestoreLogin("work", data, items), ClearLogin(data, items)}
			release()
			for i, err := range errs {
				if err == nil {
					t.Errorf("change %d went through while %s was held", i, item)
				}
			}
			if login(t, data) != live || hash(t, filepath.Join(v.Dir, "work")) != saved {
				t.Error("a failed change left something changed")
			}
			if left := append(Unfinished(v.Dir), Unfinished(data)...); len(left) > 0 {
				t.Errorf("left behind: %v", left)
			}
		})
	}
}
