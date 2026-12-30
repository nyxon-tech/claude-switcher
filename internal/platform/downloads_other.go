//go:build !windows

package platform

// Downloads is the folder browsers save to.
func Downloads() string { return homeFolder("Downloads") }
