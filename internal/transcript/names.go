package transcript

import "strings"

// ModelName names a model the way people say it: "claude-opus-4-1-20250805" is "opus 4.1" and
// "claude-3-5-sonnet-20241022" is "sonnet 3.5". Other names stay as they are.
func ModelName(id string) string {
	rest, ok := strings.CutPrefix(id, "claude-")
	if !ok {
		return id
	}
	var words, version []string
	for _, part := range strings.Split(rest, "-") {
		switch {
		case len(part) == 8 && digitsOnly(part): // the release date
		case digitsOnly(part):
			version = append(version, part)
		case part != "":
			words = append(words, part)
		}
	}
	if len(words) == 0 {
		return id
	}
	name := words[0]
	if len(version) > 0 {
		name += " " + strings.Join(version, ".")
	}
	return strings.Join(append([]string{name}, words[1:]...), " ")
}

func digitsOnly(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// Folder is the last part of a path written on any OS: transcripts keep the cwd as it was.
func Folder(path string) string {
	path = strings.TrimRight(path, `/\`)
	return path[strings.LastIndexAny(path, `/\`)+1:]
}
