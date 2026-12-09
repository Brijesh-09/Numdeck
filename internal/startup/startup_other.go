//go:build !windows && !darwin

// Package startup manages launch-on-login. Only Windows is implemented.
package startup

import "errors"

// Set fails off Windows.
func Set(enabled bool) error {
	if !enabled {
		return nil
	}
	return errors.New("launch on startup requires Windows")
}

// Enabled is always false off Windows.
func Enabled() bool { return false }
