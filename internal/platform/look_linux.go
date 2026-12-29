package platform

import (
	"os/exec"
	"strings"
)

// SystemLook reads the settings GNOME and the desktops that follow it share. Elsewhere it is
// light, with motion.
func SystemLook() Look {
	return Look{Dark: preference("color-scheme") == "prefer-dark", Still: preference("enable-animations") == "false"}
}

func preference(key string) string {
	out, _ := exec.Command("gsettings", "get", "org.gnome.desktop.interface", key).Output()
	return strings.Trim(strings.TrimSpace(string(out)), "'")
}
