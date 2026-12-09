//go:build !windows && !darwin

package keyboard

import "numdeck/internal/platform/win32"

// Hotkeys is a stub off Windows.
type Hotkeys struct{}

// NewHotkeys returns a stub.
func NewHotkeys(loop *win32.Loop) *Hotkeys { return &Hotkeys{} }

// Set validates bindings and reports that registration is unsupported.
func (h *Hotkeys) Set(list []HotkeyBinding) map[string]string {
	_, errs := ParseBindings(list)
	return errs
}
