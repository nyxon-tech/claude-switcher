package transcript

import "testing"

func TestModelName(t *testing.T) {
	for in, want := range map[string]string{
		"claude-opus-5":              "opus 5",
		"claude-opus-4-1-20250805":   "opus 4.1",
		"claude-sonnet-4-5-20250929": "sonnet 4.5",
		"claude-3-5-sonnet-20241022": "sonnet 3.5",
		"claude-3-7-sonnet-latest":   "sonnet 3.7 latest",
		"claude-haiku-4-5":           "haiku 4.5",
		"gpt-4o":                     "gpt-4o",
		"claude-20250101":            "claude-20250101",
	} {
		if got := ModelName(in); got != want {
			t.Errorf("ModelName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFolder(t *testing.T) {
	for in, want := range map[string]string{
		"/work/api": "api", `C:\Users\me\site\`: "site", "notes": "notes", "": "",
	} {
		if got := Folder(in); got != want {
			t.Errorf("Folder(%q) = %q, want %q", in, got, want)
		}
	}
}
