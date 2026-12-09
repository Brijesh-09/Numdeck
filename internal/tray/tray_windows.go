//go:build windows

package tray

import (
	"log/slog"
	"sync"

	"numdeck/internal/platform/win32"
)

const (
	wmTray      = win32.WM_APP + 10
	trayID      = 1
	cmdOpen     = 100
	cmdToggle   = 101
	cmdOverlay  = 102
	cmdSettings = 103
	cmdQuit     = 104
	cmdProfile0 = 1000
)

// Tray is the notification-area icon.
type Tray struct {
	loop *win32.Loop
	cb   Callbacks
	log  *slog.Logger

	mu      sync.Mutex
	active  bool
	tooltip string

	// loop thread only
	added      bool
	iconOn     uintptr
	iconOff    uintptr
	taskbarMsg uint32
	profileIDs []string
}

// New creates the tray (not yet shown).
func New(loop *win32.Loop, cb Callbacks, log *slog.Logger) *Tray {
	return &Tray{loop: loop, cb: cb, log: log, tooltip: "NumDeck"}
}

// Start adds the icon and wires its messages.
func (t *Tray) Start() error {
	return t.loop.Invoke(func() {
		size := int(win32.GetSystemMetrics(win32.SM_CXSMICON))
		if size <= 0 {
			size = 16
		}
		t.iconOn = win32.IconFromPixels(size, size, iconPixels(size, true))
		t.iconOff = win32.IconFromPixels(size, size, iconPixels(size, false))
		t.taskbarMsg = win32.RegisterWindowMessage("TaskbarCreated")
		t.loop.Handle(wmTray, func(wp, lp uintptr) { t.onTray(uint32(lp)) })
		// Explorer restarted: the notification area is new and our icon gone.
		t.loop.Handle(t.taskbarMsg, func(wp, lp uintptr) {
			t.log.Info("taskbar recreated, re-adding tray icon")
			t.added = false
			t.apply()
		})
		t.loop.OnExit(t.removeOnThread)
		t.apply()
	})
}

// SetState updates the icon and tooltip.
func (t *Tray) SetState(active bool, tooltip string) {
	t.mu.Lock()
	t.active, t.tooltip = active, tooltip
	t.mu.Unlock()
	_ = t.loop.Post(t.apply)
}

// Notify shows a balloon/toast notification from the tray icon.
func (t *Tray) Notify(title, text string) {
	_ = t.loop.Post(func() {
		if !t.added {
			return
		}
		d := win32.NOTIFYICONDATAW{Wnd: t.loop.HostWindow(), ID: trayID, Flags: win32.NIF_INFO, InfoFlags: win32.NIIF_INFO}
		win32.UTF16Into(d.InfoTitle[:], title)
		win32.UTF16Into(d.Info[:], text)
		win32.ShellNotifyIcon(win32.NIM_MODIFY, &d)
	})
}

func (t *Tray) apply() {
	t.mu.Lock()
	active, tip := t.active, t.tooltip
	t.mu.Unlock()
	d := win32.NOTIFYICONDATAW{Wnd: t.loop.HostWindow(), ID: trayID, Flags: win32.NIF_MESSAGE | win32.NIF_ICON | win32.NIF_TIP,
		CallbackMessage: wmTray, Icon: t.iconOff}
	if active {
		d.Icon = t.iconOn
	}
	win32.UTF16Into(d.Tip[:], tip)
	if !t.added {
		if win32.ShellNotifyIcon(win32.NIM_ADD, &d) {
			t.added = true
		} else {
			t.log.Warn("Shell_NotifyIcon add failed; will retry when the taskbar is recreated")
		}
		return
	}
	win32.ShellNotifyIcon(win32.NIM_MODIFY, &d)
}

func (t *Tray) removeOnThread() {
	if t.added {
		d := win32.NOTIFYICONDATAW{Wnd: t.loop.HostWindow(), ID: trayID}
		win32.ShellNotifyIcon(win32.NIM_DELETE, &d)
		t.added = false
	}
	win32.DestroyIcon(t.iconOn)
	win32.DestroyIcon(t.iconOff)
	t.iconOn, t.iconOff = 0, 0
}

func (t *Tray) onTray(event uint32) {
	switch event {
	case win32.WM_LBUTTONUP, win32.WM_LBUTTONDBLCLK:
		if t.cb.Open != nil {
			go t.cb.Open()
		}
	case win32.WM_RBUTTONUP, win32.WM_CONTEXTMENU:
		t.showMenu()
	}
}

func (t *Tray) showMenu() {
	st := MenuState{}
	if t.cb.State != nil {
		st = t.cb.State()
	}
	m := win32.NewPopupMenu()
	defer m.Destroy()
	m.Item(cmdOpen, "Open NumDeck", false, false)
	m.Separator()
	m.Item(cmdToggle, "Shortcut mode enabled", st.Enabled, false)
	m.Item(cmdOverlay, "Open or close the deck", false, false)
	m.Separator()
	activeName := ""
	sub := win32.NewPopupMenu()
	t.profileIDs = t.profileIDs[:0]
	for i, p := range st.Profiles {
		sub.Item(cmdProfile0+i, p.Name, p.ID == st.ActiveID, false)
		t.profileIDs = append(t.profileIDs, p.ID)
		if p.ID == st.ActiveID {
			activeName = p.Name
		}
	}
	m.Item(0, "Profile: "+activeName, false, true)
	m.Sub("Switch profile", sub)
	m.Separator()
	m.Item(cmdSettings, "Settings", false, false)
	m.Item(cmdQuit, "Quit NumDeck", false, false)

	cmd := m.Track(t.loop.HostWindow())
	switch {
	case cmd == cmdOpen && t.cb.Open != nil:
		go t.cb.Open()
	case cmd == cmdToggle && t.cb.ToggleEnabled != nil:
		go t.cb.ToggleEnabled()
	case cmd == cmdOverlay && t.cb.ShowOverlay != nil:
		go t.cb.ShowOverlay()
	case cmd == cmdSettings && t.cb.Settings != nil:
		go t.cb.Settings()
	case cmd == cmdQuit && t.cb.Quit != nil:
		go t.cb.Quit()
	case cmd >= cmdProfile0 && cmd-cmdProfile0 < len(t.profileIDs) && t.cb.SwitchProfile != nil:
		id := t.profileIDs[cmd-cmdProfile0]
		go t.cb.SwitchProfile(id)
	}
}
