package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const spiGetClientAreaAnimation = 0x1042 // Settings, Accessibility, Visual effects, Animation effects

// SystemLook reads the Windows settings. One that cannot be read keeps what Windows starts with.
func SystemLook() Look {
	animate := int32(1)
	call := windows.NewLazySystemDLL("user32.dll").NewProc("SystemParametersInfoW")
	_, _, _ = call.Call(spiGetClientAreaAnimation, 0, uintptr(unsafe.Pointer(&animate)), 0)
	return Look{
		Dark:  personalize("AppsUseLightTheme", 1) == 0,
		Still: animate == 0,
		Solid: personalize("EnableTransparency", 1) == 0,
	}
}

func personalize(name string, fallback uint64) uint64 {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return fallback
	}
	defer key.Close()
	if v, _, err := key.GetIntegerValue(name); err == nil {
		return v
	}
	return fallback
}
