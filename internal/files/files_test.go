package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestWriteReplacesAndLeavesNothingBehind(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "a.json")
	for _, text := range []string{"first", "second"} {
		if err := Write(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(path); string(got) != text {
			t.Fatalf("got %q, want %q", got, text)
		}
	}
	if got := names(t, filepath.Dir(path)); len(got) != 1 {
		t.Errorf("left behind: %v", got)
	}
}

func TestFailedWriteKeepsWhatWasThere(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a")
	if err := os.MkdirAll(filepath.Join(path, "child"), 0o700); err != nil { // a folder cannot be replaced by a file
		t.Fatal(err)
	}
	if Write(path, []byte("x")) == nil {
		t.Fatal("writing over a folder should fail")
	}
	if got := names(t, dir); len(got) != 1 || !Exists(filepath.Join(path, "child")) {
		t.Errorf("the folder changed, or a temp file stayed: %v", got)
	}
}

func TestCopyTree(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "copy")
	if err := Write(filepath.Join(src, "deep", "er", "f"), []byte("x")); err != nil {
		t.Fatal(err)
	}
	if os.Symlink(filepath.Join(src, "deep"), filepath.Join(src, "link")) != nil {
		t.Log("no symlinks here; the link case is not checked")
	}
	if err := CopyTree(src, dst); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dst, "deep", "er", "f")); string(got) != "x" {
		t.Error("a file deep in the folder was not copied")
	}
	if Exists(filepath.Join(dst, "link")) {
		t.Error("a link was copied")
	}
	if err := CopyTree(filepath.Join(src, "none"), dst); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("copying nothing: %v", err)
	}
}
