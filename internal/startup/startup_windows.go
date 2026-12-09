//go:build windows

// Package startup manages "launch on Windows startup" through the per-user
// Run registry key (HKCU\Software\Microsoft\Windows\CurrentVersion\Run),
// which needs no administrator rights.
package startup

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	runKey    = `Software\Microsoft\Windows\CurrentVersion\Run`
	valueName = "NumDeck"
)

// Command returns the command line registered for startup.
func Command() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return `"` + exe + `" --minimized`, nil
}

// Set enables or disables launch on startup.
func Set(enabled bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !enabled {
		if err := k.DeleteValue(valueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	cmd, err := Command()
	if err != nil {
		return err
	}
	return k.SetStringValue(valueName, cmd)
}

// Enabled reports whether a startup entry pointing at this executable exists.
func Enabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(valueName)
	if err != nil {
		return false
	}
	want, _ := Command()
	return strings.EqualFold(v, want)
}
