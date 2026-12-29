package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/nyxon-tech/claude-switcher/v4/internal/files"
)

// SaveLogin makes the profile a copy of Desktop's login items in dataDir. The whole copy is made
// next to the profile first and then takes its place, so a login that cannot be read (Desktop or
// an antivirus holds a file) leaves the last good one as it was.
func (v Vault) SaveLogin(name, dataDir string, items []string) error {
	if v.Dir == "" || dataDir == "" || name == "" {
		return errors.New("save login: empty path")
	}
	stage, err := makeStage(v.Dir)
	if err != nil {
		return err
	}
	dest, fresh, old := filepath.Join(v.Dir, name), filepath.Join(stage, "new"), filepath.Join(stage, "old")
	err = copyItems(dataDir, fresh, items)
	if err == nil {
		err = copyItems(dest, fresh, []string{accountFile, colourFile})
	}
	if err == nil {
		err = moveIfThere(dest, old)
	}
	if err == nil {
		if err = files.Rename(fresh, dest); err != nil {
			if uerr := moveIfThere(old, dest); uerr != nil {
				return errors.Join(err, notPutBack(old, uerr))
			}
		}
	}
	_ = removeAll(stage)
	return err
}

// RestoreLogin makes dataDir signed in as the profile: every login item is replaced by the
// profile's copy, and items the profile lacks are removed, so nothing of the previous account
// lingers. When any item cannot be replaced, all of them go back to what they were.
func (v Vault) RestoreLogin(name, dataDir string, items []string) error {
	if v.Dir == "" || dataDir == "" || name == "" {
		return errors.New("restore login: empty path")
	}
	return swapLogin(filepath.Join(v.Dir, name), dataDir, items)
}

// ClearLogin removes every login item from dataDir, so Desktop opens signed out, or none of them
// when one cannot be removed: with config.json gone and cookies left, Desktop would look signed
// out while the old login lingers.
func ClearLogin(dataDir string, items []string) error {
	if dataDir == "" {
		return errors.New("clear login: empty path")
	}
	if !files.Exists(dataDir) {
		return nil
	}
	return swapLogin("", dataDir, items)
}

// swapLogin replaces dataDir's login items by from's, or by nothing when from is "". The new
// items are copied in full before the first old one moves aside.
func swapLogin(from, dataDir string, items []string) error {
	stage, err := makeStage(dataDir)
	if err != nil {
		return err
	}
	fresh, old := filepath.Join(stage, "new"), filepath.Join(stage, "old")
	if from != "" {
		err = copyItems(from, fresh, items)
	}
	if err == nil {
		err = os.Mkdir(old, 0o700)
	}
	if err != nil {
		_ = removeAll(stage)
		return err
	}
	for i, item := range items {
		live := filepath.Join(dataDir, item)
		err := moveIfThere(live, filepath.Join(old, item))
		if err == nil {
			err = moveIfThere(filepath.Join(fresh, item), live)
		}
		if err == nil {
			continue
		}
		if uerr := putBack(old, dataDir, items[:i+1]); uerr != nil {
			return errors.Join(err, notPutBack(old, uerr))
		}
		_ = removeAll(stage)
		return err
	}
	_ = removeAll(stage)
	return nil
}

// putBack returns the items moved to old, last first, dropping what took their place.
func putBack(old, dataDir string, items []string) error {
	var errs []error
	for i := len(items) - 1; i >= 0; i-- {
		live, was := filepath.Join(dataDir, items[i]), filepath.Join(old, items[i])
		// The item that failed may never have moved: then live is still the original.
		if i == len(items)-1 && !files.Exists(was) {
			continue
		}
		if err := os.RemoveAll(live); err != nil {
			errs = append(errs, err)
			continue
		}
		errs = append(errs, moveIfThere(was, live))
	}
	return errors.Join(errs...)
}

// notPutBack says where the login is when it could not return to its place: that folder is kept.
func notPutBack(old string, err error) error {
	return fmt.Errorf("the login could not be put back; its files are in %s: %w", old, err)
}

// removeAll clears away what a login change was prepared in, and is swapped by tests. Whether the
// change went well is settled by then: a file an antivirus still holds must not turn a switch that
// happened into one that failed. What stays is found by Unfinished.
var removeAll = os.RemoveAll

// stagePrefix starts the name of the folder a login change is prepared in.
const stagePrefix = "_switching-"

// Unfinished lists the folders in dir that a login change left behind when it was cut short, by a
// power cut for example. They can hold a login.
func Unfinished(dir string) []string {
	found, _ := filepath.Glob(filepath.Join(dir, stagePrefix+"*"))
	return found
}

// makeStage makes a folder in dir to prepare a change in, on the same disk so that moving things
// out of it is a rename. Its name starts with "_", which no profile's does.
func makeStage(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return os.MkdirTemp(dir, stagePrefix+"*")
}

// copyItems copies the items from has into the folder to. A login can lack any of them.
func copyItems(from, to string, items []string) error {
	if err := os.MkdirAll(to, 0o700); err != nil {
		return err
	}
	for _, item := range items {
		if err := files.CopyTree(filepath.Join(from, item), filepath.Join(to, item)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func moveIfThere(from, to string) error {
	if err := files.Rename(from, to); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
