package platform

import (
	"os"
	"path/filepath"
)

// homeFolder is a folder of the person's home, or the home itself when there is no such folder.
func homeFolder(name string) string {
	home, _ := os.UserHomeDir()
	if dir := filepath.Join(home, name); isDir(dir) {
		return dir
	}
	return home
}
