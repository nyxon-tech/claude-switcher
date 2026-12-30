// Package store keeps Claude Switcher's own state in the vault (~/.claude-instances), in the same
// layout v2 used: one folder per saved login, _account, _current_profile, _journal, settings.json.
package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/nyxon-tech/claude-switcher/v4/internal/files"
)

// Vault is the folder that holds our state.
type Vault struct{ Dir string }

// accountFile, in a profile's folder, names the account its login belongs to.
const accountFile = "_account"

// colourFile, in a profile's folder, holds the number of its colour in the window.
const colourFile = "_colour"

// Profile is one saved login.
type Profile struct {
	Name    string
	Account string    // account uuid the login belongs to, "" when unknown
	Dir     string    // the profile's folder
	Saved   time.Time // when the login was last saved
}

// Profiles lists every saved login: folders not starting with "_" that hold config.json.
func (v Vault) Profiles() ([]Profile, error) {
	entries, err := os.ReadDir(v.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Profile
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		dir := filepath.Join(v.Dir, e.Name())
		st, err := os.Stat(filepath.Join(dir, "config.json"))
		if err != nil {
			continue
		}
		out = append(out, Profile{Name: e.Name(), Account: readLine(filepath.Join(dir, accountFile)), Dir: dir, Saved: st.ModTime()})
	}
	return out, nil
}

// Find returns the profile called name. Names match without regard to case, as they do in the
// Windows file system.
func (v Vault) Find(name string) (Profile, bool) {
	ps, _ := v.Profiles()
	for _, p := range ps {
		if strings.EqualFold(p.Name, name) {
			return p, true
		}
	}
	return Profile{}, false
}

// Current is the profile Desktop is meant to be signed into, "" before the first save.
func (v Vault) Current() string { return readLine(filepath.Join(v.Dir, "_current_profile")) }

// SetCurrent records the profile in use.
func (v Vault) SetCurrent(name string) error {
	return files.Write(filepath.Join(v.Dir, "_current_profile"), []byte(name))
}

// SetAccount records which account a profile's login belongs to.
func (v Vault) SetAccount(name, account string) error {
	return files.Write(filepath.Join(v.Dir, name, accountFile), []byte(account))
}

// Rename renames a profile, and the current profile with it.
func (v Vault) Rename(old, name string) error {
	if err := files.Rename(filepath.Join(v.Dir, old), filepath.Join(v.Dir, name)); err != nil {
		return err
	}
	if v.Current() == old {
		return v.SetCurrent(name)
	}
	return nil
}

// Colours gives each profile a colour, numbered from 0, that it keeps: people know an account by
// its colour, so neither a new name nor a neighbour that goes may change it. One that has none yet
// gets the lowest number free, and keeps it once its login is saved.
func (v Vault) Colours(names []string) []int {
	out, taken := make([]int, len(names)), map[int]bool{}
	for i, name := range names {
		n, err := strconv.Atoi(readLine(filepath.Join(v.Dir, name, colourFile)))
		if err != nil || n < 0 || taken[n] {
			n = -1
		}
		out[i], taken[n] = n, true
	}
	free := 0
	for i, name := range names {
		if out[i] >= 0 {
			continue
		}
		for taken[free] {
			free++
		}
		out[i], taken[free] = free, true
		if _, saved := v.Find(name); saved {
			// Without it the next look picks a number again, most likely the same one.
			_ = files.Write(filepath.Join(v.Dir, name, colourFile), []byte(strconv.Itoa(free)))
		}
	}
	return out
}

// Remove deletes a saved login.
func (v Vault) Remove(name string) error { return os.RemoveAll(filepath.Join(v.Dir, name)) }

func readLine(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// nameRule is v2's rule, widened to combining marks and ZWNJ inside a name (Persian needs it).
var nameRule = regexp.MustCompile(`^[\p{L}\p{N}](?:[\p{L}\p{M}\p{N} ._\x{200C}-]{0,38}[\p{L}\p{M}\p{N}_-])?$`)

// ValidName reports whether name can be a profile: up to 40 letters, digits, spaces, dots,
// dashes or underscores, starting with a letter or digit, and not a name Windows reserves.
func ValidName(name string) bool {
	if !nameRule.MatchString(name) || strings.EqualFold(name, "cache") { // our own cache folder
		return false
	}
	base, _, _ := strings.Cut(name, ".")
	switch base = strings.ToUpper(strings.TrimSpace(base)); base {
	case "CON", "PRN", "AUX", "NUL":
		return false
	}
	return !(len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '0' && base[3] <= '9')
}
