package platform

import (
	"os/exec"
	"strings"
)

// SystemLook reads the macOS settings. A setting nobody touched has no value, which reads as off.
func SystemLook() Look {
	return Look{
		Dark:  preference("-g", "AppleInterfaceStyle") == "Dark",
		Still: preference("com.apple.universalaccess", "reduceMotion") == "1",
		Solid: preference("com.apple.universalaccess", "reduceTransparency") == "1",
	}
}

func preference(domain, key string) string {
	out, _ := exec.Command("defaults", "read", domain, key).Output()
	return strings.TrimSpace(string(out))
}
