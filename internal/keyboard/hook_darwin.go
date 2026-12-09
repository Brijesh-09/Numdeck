//go:build darwin

package keyboard

import (
	"log/slog"

	"numdeck/internal/platform/macos"
	"numdeck/internal/platform/win32"
)

// Hook is a Quartz keyboard event tap (CGEventTap at the session level). It
// needs the Accessibility permission. Macs have no Num Lock state, so the
// engine uses a soft Num Lock that starts on and is toggled by the keypad's
// Clear key (Num Lock on PC keyboards).
type Hook struct {
	eng     *Engine
	log     *slog.Logger
	resumed func()
}

// ErrUnsupported is never returned on macOS; kept for API parity.
var ErrUnsupported = macos.ErrNoAccessibility

// NewHook prepares the event tap.
func NewHook(loop *win32.Loop, eng *Engine, log *slog.Logger) *Hook {
	eng.UseSoftNumLock()
	eng.SetNumLock(true)
	return &Hook{eng: eng, log: log}
}

// OnResume registers a callback run after the tap is reinstalled.
func (h *Hook) OnResume(fn func()) { h.resumed = fn }

// Install creates the event tap. It fails with macos.ErrNoAccessibility
// until the user grants the permission.
func (h *Hook) Install() error {
	err := macos.RunTap(
		func(code uint16, down, autorepeat bool, flags uint64, userData int64) bool {
			return h.eng.DecideMac(code, down, flags, userData == macos.Marker)
		},
		func(flags uint64, userData int64) {
			if userData != macos.Marker {
				h.eng.SyncMacModifiers(flags)
			}
		},
		func() {
			// Runs on the tap thread, which owns the engine's held-key state.
			// Key-ups may have been missed while the tap was off.
			h.eng.ResetKeys()
			h.log.Warn("keyboard event tap was disabled by macOS and re-enabled")
		},
	)
	if err != nil {
		return err
	}
	h.log.Info("keyboard event tap installed")
	return nil
}

// Reinstall recreates the tap (also used once Accessibility is granted).
func (h *Hook) Reinstall(reason string) {
	h.log.Info("reinstalling keyboard event tap", "reason", reason)
	h.Uninstall()
	if err := h.Install(); err != nil {
		h.log.Warn("event tap", "err", err)
		return
	}
	if h.resumed != nil {
		go h.resumed()
	}
}

// Uninstall removes the tap, restoring normal keyboard behaviour.
func (h *Hook) Uninstall() {
	if macos.TapRunning() {
		macos.StopTap()
		for i := 0; i < 50 && macos.TapRunning(); i++ {
			sleepMs(10)
		}
	}
}

// Installed reports whether the tap is active.
func (h *Hook) Installed() bool { return macos.TapRunning() }
