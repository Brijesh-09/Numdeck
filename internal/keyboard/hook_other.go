//go:build !windows && !darwin

package keyboard

import (
	"errors"
	"log/slog"

	"numdeck/internal/platform/win32"
)

// ErrUnsupported is returned off Windows.
var ErrUnsupported = errors.New("global keyboard interception requires Windows")

// Hook is a stub off Windows.
type Hook struct{}

// NewHook returns a stub.
func NewHook(loop *win32.Loop, eng *Engine, log *slog.Logger) *Hook { return &Hook{} }

// OnResume is a no-op.
func (h *Hook) OnResume(fn func()) {}

// Install fails off Windows.
func (h *Hook) Install() error { return ErrUnsupported }

// Reinstall is a no-op.
func (h *Hook) Reinstall(reason string) {}

// Uninstall is a no-op.
func (h *Hook) Uninstall() {}

// Installed is always false.
func (h *Hook) Installed() bool { return false }
