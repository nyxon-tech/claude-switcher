// Package files writes and moves files so that a crash, a full disk or another program holding a
// file open never leaves half of one behind. Everything Claude Switcher writes goes through it.
package files

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Write replaces path with data in one step: a reader sees the old file or the new one, never a
// part. The file is readable only by the user.
func Write(path string, data []byte) error {
	return replace(path, func(f *os.File) error {
		_, err := f.Write(data)
		return err
	})
}

// Copy makes dst a copy of the file src, in one step like Write.
func Copy(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	return replace(dst, func(f *os.File) error {
		_, err := io.Copy(f, in)
		return err
	})
}

// CopyTree copies the file or folder src to dst, which must not exist yet. Links and devices
// inside a folder are left out.
func CopyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o700)
		case d.Type().IsRegular():
			return Copy(path, target)
		}
		return nil
	})
}

// Exists reports whether something is at path, a dangling link included.
func Exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func replace(path string, fill func(*os.File) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp") // CreateTemp makes it 0600
	if err != nil {
		return err
	}
	err = fill(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

// How long Rename keeps trying while another program holds the file.
const (
	renameTries = 20
	renamePause = 50 * time.Millisecond
)

// Rename is os.Rename that waits out a short hold on the file: on Windows an antivirus or the
// search indexer often opens a file the moment it is written, and the rename fails until it lets go.
func Rename(from, to string) error {
	for try := 1; ; try++ {
		err := os.Rename(from, to)
		if err == nil || !heldOpen(err) || try == renameTries {
			return err
		}
		time.Sleep(renamePause)
	}
}
