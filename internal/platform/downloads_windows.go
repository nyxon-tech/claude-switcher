package platform

import "golang.org/x/sys/windows"

// Downloads is the folder browsers save to, which people do move to another drive.
func Downloads() string {
	if dir, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0); err == nil {
		return dir
	}
	return homeFolder("Downloads")
}
