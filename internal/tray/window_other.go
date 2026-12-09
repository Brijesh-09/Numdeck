//go:build !windows

package tray

// HookMinimizeToTray is a no-op off Windows.
func HookMinimizeToTray(className string, enabled func() bool, onMinimize func(), onState func(bool)) bool {
	return false
}
