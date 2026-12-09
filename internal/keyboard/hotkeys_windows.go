//go:build windows

package keyboard

import (
	"sync"

	"numdeck/internal/platform"
	"numdeck/internal/platform/win32"
)

// Hotkeys registers global shortcuts with RegisterHotKey on the loop's host
// window. WM_HOTKEY callbacks are dispatched on a new goroutine so the native
// thread never blocks.
type Hotkeys struct {
	loop *win32.Loop
	mu   sync.Mutex
	fns  map[int]func()
	ids  []int
	once sync.Once
}

// NewHotkeys creates a hotkey registry.
func NewHotkeys(loop *win32.Loop) *Hotkeys {
	return &Hotkeys{loop: loop, fns: map[int]func(){}}
}

// Set replaces all registered hotkeys and returns errors by binding name
// (for example when another application already owns a chord).
func (h *Hotkeys) Set(list []HotkeyBinding) map[string]string {
	h.once.Do(func() {
		h.loop.Handle(win32.WM_HOTKEY, func(wp, lp uintptr) {
			h.mu.Lock()
			fn := h.fns[int(wp)]
			h.mu.Unlock()
			if fn != nil {
				go fn()
			}
		})
		h.loop.OnExit(h.clearOnThread)
	})
	chords, errs := ParseBindings(list)
	byName := map[string]HotkeyBinding{}
	for _, b := range list {
		byName[b.Name] = b
	}
	err := h.loop.Invoke(func() {
		h.clearOnThread()
		id := 1
		for name, c := range chords {
			if e := win32.RegisterHotKey(h.loop.HostWindow(), id, c.Modifiers()|platform.ModNoRepeat, c.Key); e != nil {
				errs[name] = c.String() + " is in use by another application or reserved by Windows"
				continue
			}
			h.mu.Lock()
			h.fns[id] = byName[name].Fn
			h.mu.Unlock()
			h.ids = append(h.ids, id)
			id++
		}
	})
	if err != nil {
		for _, b := range list {
			errs[b.Name] = err.Error()
		}
	}
	return errs
}

func (h *Hotkeys) clearOnThread() {
	for _, id := range h.ids {
		win32.UnregisterHotKey(h.loop.HostWindow(), id)
	}
	h.ids = nil
	h.mu.Lock()
	h.fns = map[int]func(){}
	h.mu.Unlock()
}
