//go:build !windows && !darwin

package tray

import (
	"errors"
	"log/slog"

	"numdeck/internal/platform/win32"
)

// Tray is a no-op off Windows.
type Tray struct{}

// New returns a no-op tray.
func New(loop *win32.Loop, cb Callbacks, log *slog.Logger) *Tray { return &Tray{} }

// Start fails off Windows.
func (t *Tray) Start() error { return errors.New("system tray requires Windows") }

// SetState is a no-op.
func (t *Tray) SetState(bool, string) {}

// Notify is a no-op.
func (t *Tray) Notify(string, string) {}
