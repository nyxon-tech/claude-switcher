//go:build !windows

package files

// heldOpen is never the reason here: an open file does not stop a rename.
func heldOpen(error) bool { return false }
