package store

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrLocked is returned by Lock while another Claude Switcher is changing something.
var ErrLocked = errors.New("another claude switcher is working")

// Lock keeps every other Claude Switcher from changing anything until unlock is called: the app,
// a script and the button inside Claude can all be used at once, and two switches at the same time
// would mix two logins. The OS lets go of the lock when the process ends, however it ends.
func (v Vault) Lock() (unlock func(), err error) {
	if err := os.MkdirAll(v.Dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(v.Dir, "_lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(f); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return func() { f.Close() }, nil
}
