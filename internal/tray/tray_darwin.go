//go:build darwin

package tray

import (
	"log/slog"
	"sync"

	"numdeck/internal/platform/macos"
	"numdeck/internal/platform/win32"
)

// Menu tags.
const (
	tagOpen = iota + 1
	tagToggle
	tagOverlay
	tagSettings
	tagQuit
	tagProfile0 = 100
)

// Tray is the macOS menu bar item (NSStatusItem) with the same menu as the
// Windows tray icon. The menu is rebuilt whenever the state changes.
type Tray struct {
	cb       Callbacks
	log      *slog.Logger
	mu       sync.Mutex
	started  bool
	active   bool
	tooltip  string
	profiles []string
}

// New prepares the menu bar item.
func New(loop *win32.Loop, cb Callbacks, log *slog.Logger) *Tray {
	t := &Tray{cb: cb, log: log}
	loop.OnExit(macos.RemoveStatus)
	return t
}

// Start shows the menu bar item.
func (t *Tray) Start() error {
	t.mu.Lock()
	t.started = true
	t.mu.Unlock()
	t.render()
	return nil
}

// SetState updates the icon, tooltip and menu.
func (t *Tray) SetState(active bool, tooltip string) {
	t.mu.Lock()
	t.active, t.tooltip = active, tooltip
	started := t.started
	t.mu.Unlock()
	if started {
		t.render()
	}
}

// Notify shows a notification (macOS asks for permission the first time).
func (t *Tray) Notify(title, body string) { macos.Notify(title, body) }

func (t *Tray) render() {
	st := MenuState{}
	if t.cb.State != nil {
		st = t.cb.State()
	}
	items := []macos.MenuItem{
		{Tag: tagOpen, Title: "Open NumDeck", Enabled: true},
		{Tag: -1},
		{Tag: tagToggle, Title: "Shortcut mode enabled", Checked: st.Enabled, Enabled: true},
		{Tag: tagOverlay, Title: "Open or close the deck", Enabled: true},
		{Tag: -1},
		{Tag: 0, Title: "Profiles", Enabled: false},
	}
	var ids []string
	for i, p := range st.Profiles {
		items = append(items, macos.MenuItem{Tag: tagProfile0 + i, Title: p.Name, Checked: p.ID == st.ActiveID, Enabled: true, Indent: 1})
		ids = append(ids, p.ID)
	}
	items = append(items, macos.MenuItem{Tag: -1},
		macos.MenuItem{Tag: tagSettings, Title: "Settings…", Enabled: true},
		macos.MenuItem{Tag: tagQuit, Title: "Quit NumDeck", Enabled: true})
	t.mu.Lock()
	t.profiles = ids
	active, tip := t.active, t.tooltip
	t.mu.Unlock()
	macos.SetStatus(active, tip, items, t.pick)
}

func (t *Tray) pick(tag int) {
	switch {
	case tag == tagOpen && t.cb.Open != nil:
		t.cb.Open()
	case tag == tagToggle && t.cb.ToggleEnabled != nil:
		t.cb.ToggleEnabled()
	case tag == tagOverlay && t.cb.ShowOverlay != nil:
		t.cb.ShowOverlay()
	case tag == tagSettings && t.cb.Settings != nil:
		t.cb.Settings()
	case tag == tagQuit && t.cb.Quit != nil:
		t.cb.Quit()
	case tag >= tagProfile0 && t.cb.SwitchProfile != nil:
		t.mu.Lock()
		i := tag - tagProfile0
		var id string
		if i < len(t.profiles) {
			id = t.profiles[i]
		}
		t.mu.Unlock()
		if id != "" {
			t.cb.SwitchProfile(id)
		}
	}
}
