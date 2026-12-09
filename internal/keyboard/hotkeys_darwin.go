//go:build darwin

package keyboard

import (
	"sync"

	"numdeck/internal/platform"
	"numdeck/internal/platform/macos"
	"numdeck/internal/platform/win32"
)

// Hotkeys registers global shortcuts with Carbon's RegisterEventHotKey,
// which needs no permission. "Win" in a chord is the Command key.
type Hotkeys struct {
	mu  sync.Mutex
	ids []int
}

// NewHotkeys creates a hotkey registry.
func NewHotkeys(loop *win32.Loop) *Hotkeys { return &Hotkeys{} }

// Set replaces all registered hotkeys and returns errors by binding name.
func (h *Hotkeys) Set(list []HotkeyBinding) map[string]string {
	chords, errs := ParseBindings(list)
	byName := map[string]HotkeyBinding{}
	for _, b := range list {
		byName[b.Name] = b
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range h.ids {
		macos.UnregisterHotkey(id)
	}
	h.ids = h.ids[:0]
	id := 1
	for name, c := range chords {
		code, ok := platform.MacKeyCode(c.Key)
		if !ok {
			errs[name] = c.String() + " has no equivalent on a Mac keyboard"
			continue
		}
		if err := macos.RegisterHotkey(id, code, c.CarbonModifiers(), byName[name].Fn); err != nil {
			errs[name] = platform.DisplayChord(c.String(), platform.MacOS) + ": " + err.Error()
			continue
		}
		h.ids = append(h.ids, id)
		id++
	}
	return errs
}
