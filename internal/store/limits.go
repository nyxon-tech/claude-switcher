package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/nyxon-tech/claude-switcher/v4/internal/files"
)

// Limit is how much of one usage limit of an account is used.
type Limit struct {
	Kind   string    `json:"kind"`            // as Claude Code names it: five_hour, seven_day, spend_limit
	Used   float64   `json:"used"`            // percent
	Resets time.Time `json:"resets,omitzero"` // zero when unknown
}

// Left is how much of the limit is still there, in percent.
func (l Limit) Left() float64 { return min(100, max(0, 100-l.Used)) }

// Limits is what Claude Code last said about an account's limits.
type Limits struct {
	Seen   time.Time `json:"seen"`
	Limits []Limit   `json:"limits"`
}

// At is the limits as they stand at now: one that has reset since is unused again.
func (l Limits) At(now time.Time) []Limit {
	out := make([]Limit, len(l.Limits))
	for i, x := range l.Limits {
		if !x.Resets.IsZero() && !now.Before(x.Resets) {
			x.Used, x.Resets = 0, time.Time{}
		}
		out[i] = x
	}
	return out
}

var accountID = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// SetLimits records an account's limits. The mod in Claude Code hands them over, so the account
// id is checked before it becomes a file name.
func (v Vault) SetLimits(account string, l Limits) error {
	if !accountID.MatchString(account) {
		return errors.New("not an account id: " + account)
	}
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	return files.Write(v.limitsPath(account), data)
}

// Limits returns an account's limits, zero when none are recorded.
func (v Vault) Limits(account string) Limits {
	var l Limits
	if data, err := os.ReadFile(v.limitsPath(account)); err == nil && json.Unmarshal(data, &l) != nil {
		return Limits{}
	}
	return l
}

func (v Vault) limitsPath(account string) string {
	return filepath.Join(v.Dir, "_limits", account+".json")
}
