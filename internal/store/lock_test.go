package store

import (
	"errors"
	"testing"
)

func TestLockKeepsOthersOutUntilUnlocked(t *testing.T) {
	v := Vault{Dir: t.TempDir()}
	for range 2 { // the second round shows that unlocking lets go
		unlock, err := v.Lock()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := v.Lock(); !errors.Is(err, ErrLocked) {
			t.Fatalf("second lock: %v, want ErrLocked", err)
		}
		unlock()
	}
}
