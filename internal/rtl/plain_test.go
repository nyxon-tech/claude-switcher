package rtl

import (
	"strings"
	"testing"
	"unicode"
)

// Chat titles come from files, so a terminal code in one must not reach the terminal.
func TestTitlesCannotSendTerminalCodes(t *testing.T) {
	for _, mode := range []Mode{Off, Terminal, App, Auto} {
		for _, title := range []string{
			"title\x1b]52;c;Y29weQ==\x07 end", // fills the clipboard
			"title\x1b[2J end",
			"title\x1b]8;;https://example.invalid\x1b\\link\x1b]8;;\x1b\\ end",
			"title\x07\x00\u009b end",
		} {
			for _, shown := range []string{mode.Line(title, LTR), mode.Fit(title, 80, LTR), mode.Fit(title, 6, LTR)} {
				if strings.ContainsFunc(shown, unicode.IsControl) {
					t.Errorf("mode %v shows %q as %q", mode, title, shown)
				}
			}
		}
		if got := mode.Line("a\x1b[31mred\x1b[0m\tline\n", LTR); got != "ared line " {
			t.Errorf("mode %v: %q", mode, got)
		}
	}
}
