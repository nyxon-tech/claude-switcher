package files

import (
	"errors"

	"golang.org/x/sys/windows"
)

// heldOpen reports whether a rename failed because another program has the file open.
func heldOpen(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION) ||
		errors.Is(err, windows.ERROR_ACCESS_DENIED)
}
