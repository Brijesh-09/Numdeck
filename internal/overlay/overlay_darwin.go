//go:build darwin

package overlay

import (
	"log/slog"
	"sync"
	"time"

	"numdeck/internal/platform/macos"
	"numdeck/internal/platform/win32"
	"numdeck/internal/storage"
)

// Overlay drives two borderless non-activating NSPanels (the docked handle
// and the deck) that float above full-screen apps on every Space and never
// take focus. The native side only draws and reports clicks, drags and
// resizes; all decisions are made here.
type Overlay struct {
	log       *slog.Logger
	mu        sync.Mutex
	opts      storage.OverlaySettings
	state     State
	open      bool // deck opened from the handle, hotkey or "keep visible"
	transient bool // deck shown briefly (preview, activation, legacy mode)
	highlight int
	hlOK      bool
	glow      int  // handle glow: 0 none, 1 ran, 2 failed
	winShown  bool // the NumDeck window is open (see SetWindowVisible)
	hideTimer *time.Timer
	hlTimer   *time.Timer
	handlers  Handlers
}

// New creates the overlay; the panels are created on first render.
func New(loop *win32.Loop, log *slog.Logger) *Overlay {
	o := &Overlay{log: log}
	macos.SetOverlayHandler(o.onNative)
	loop.OnExit(macos.HideOverlay)
	return o
}

// SetHandlers sets what clicking a key, moving the handle and resizing the
// deck do.
func (o *Overlay) SetHandlers(h Handlers) {
	o.mu.Lock()
	o.handlers = h
	o.mu.Unlock()
}

type cellModel struct {
	Key      int    `json:"key"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Color    string `json:"color"`
	Assigned bool   `json:"assigned"`
}

type handleModel struct {
	Show   bool    `json:"show"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	W      float64 `json:"w"`
	H      float64 `json:"h"`
	Edge   string  `json:"edge"`
	Active bool    `json:"active"`
	Open   bool    `json:"open"`
	Glow   int     `json:"glow"`
	Size   float64 `json:"size"` // icon size in points
}

type deckModel struct {
	Show        bool    `json:"show"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	W           float64 `json:"w"`
	H           float64 `json:"h"`
	Scale       float64 `json:"scale"`
	MinScale    float64 `json:"minScale"`
	MaxScale    float64 `json:"maxScale"`
	Interactive bool    `json:"interactive"`
	Closable    bool    `json:"closable"`
	GripX       int     `json:"gripX"`
	GripY       int     `json:"gripY"`
	IconHeader  bool    `json:"iconHeader"` // leave room for the icon in the header
}

type model struct {
	Handle    handleModel `json:"handle"`
	Deck      deckModel   `json:"deck"`
	Profile   string      `json:"profile"`
	Active    bool        `json:"active"`
	Status    string      `json:"status"`
	Cells     []cellModel `json:"cells"`
	Highlight int         `json:"highlight"`
	OK        bool        `json:"ok"`
	Opacity   float64     `json:"opacity"`
}

func screenRect(s macos.Screen) Rect { return Rect{s.Work[0], s.Work[1], s.Work[2], s.Work[3]} }

// dockScreen is the display the handle lives on: DockMonitor n (1-based) if
// it exists, otherwise the main display.
func dockScreen(screens []macos.Screen, n int) Rect {
	for _, s := range screens {
		if s.Index == n {
			return screenRect(s)
		}
	}
	for _, s := range screens {
		if s.Primary {
			return screenRect(s)
		}
	}
	return Rect{0, 25, 1440, 900}
}

// popupScreen picks the display for the legacy pop-up deck.
func popupScreen(screens []macos.Screen, monitor int) Rect {
	for _, s := range screens {
		if (monitor == -1 && s.HasMouse) || (monitor >= 1 && s.Index == monitor) {
			return screenRect(s)
		}
	}
	return dockScreen(screens, 0)
}

// render draws the current state. Call with o.mu held.
func (o *Overlay) render() {
	dock := o.opts.Enabled && o.opts.Dock
	iconShown := dock && !(o.opts.HideIconWithWindow && o.winShown)
	interactive := dock && !o.opts.ClickThrough
	deckShown := o.opts.Enabled && (o.open || o.transient)
	m := model{Profile: o.state.Profile, Active: o.state.Active, Status: o.state.Status, Highlight: o.highlight,
		OK: o.hlOK, Opacity: o.opts.Opacity}
	for _, c := range o.state.Cells {
		m.Cells = append(m.Cells, cellModel{Key: c.Key, Name: c.Name, Symbol: Symbol(c.Icon), Color: c.Color, Assigned: c.Assigned})
	}
	scale := ClampScale(o.opts.Scale)
	m.Deck = deckModel{Show: deckShown, Scale: scale, MinScale: storage.MinOverlayScale, MaxScale: storage.MaxOverlayScale,
		Interactive: interactive, GripX: 1, GripY: 1}
	if o.opts.Enabled {
		screens := macos.Screens()
		var deck Rect
		if dock {
			l := DockLayout(dockScreen(screens, o.opts.DockMonitor), o.opts.DockEdge, o.opts.DockOffset, scale, 1)
			// Closed: the icon sits on the edge. Open: it moves into the
			// deck's header and works as a minimise button.
			h, edge, size := l.Handle, o.opts.DockEdge, 20.0
			if deckShown {
				h, edge, size = l.HeaderIcon, "header", HeaderIconSize*scale
				m.Deck.IconHeader = true
			}
			m.Handle = handleModel{Show: iconShown || deckShown, X: h.L, Y: h.T, W: h.W(), H: h.H(), Edge: edge,
				Active: o.state.Active, Open: deckShown, Glow: o.glow, Size: size}
			deck, m.Deck.GripX, m.Deck.GripY = l.Deck, l.GripX, l.GripY
		} else {
			work := popupScreen(screens, o.opts.Monitor)
			w, h := BaseW*scale, BaseH*scale
			x, y := PlacementRect(o.opts.Position, int32(work.L), int32(work.T), int32(work.R), int32(work.B), int32(w), int32(h), 24)
			deck = Rect{float64(x), float64(y), float64(x) + w, float64(y) + h}
		}
		m.Deck.X, m.Deck.Y, m.Deck.W, m.Deck.H = deck.L, deck.T, deck.W(), deck.H()
	}
	if err := macos.RenderOverlay(m); err != nil {
		o.log.Error("overlay", "err", err)
	}
}

// Configure applies settings.
func (o *Overlay) Configure(s storage.OverlaySettings) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.opts = s
	if !s.Enabled {
		o.open, o.transient = false, false
	} else if s.Persistent {
		o.open = true
	}
	o.render()
}

// Show displays the deck briefly (unless it is already open).
func (o *Overlay) Show(st State) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.state = st
	if !o.opts.Enabled || o.open {
		o.render()
		return
	}
	o.transient = true
	o.startHideTimer()
	o.render()
}

// Toggle opens or closes the deck until toggled again.
func (o *Overlay) Toggle(st State) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.state = st
	if !o.opts.Enabled {
		return
	}
	o.open = !(o.open || o.transient)
	o.transient = false
	o.render()
}

func (o *Overlay) startHideTimer() {
	if o.hideTimer != nil {
		o.hideTimer.Stop()
	}
	d := o.opts.DurationMs
	if d <= 0 {
		d = 2500
	}
	o.hideTimer = time.AfterFunc(time.Duration(d)*time.Millisecond, o.Hide)
}

// Update refreshes the content.
func (o *Overlay) Update(st State) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.state = st
	o.render()
}

// Highlight shows that key ran (red when ok is false): the handle glows,
// and the key flashes if the deck is visible. The deck pops up briefly
// when it is a click-through display or undocked (popsUp).
func (o *Overlay) Highlight(key int, ok bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.opts.Enabled {
		return
	}
	o.highlight, o.hlOK = key, ok
	o.glow = 1
	if !ok {
		o.glow = 2
	}
	if o.popsUp() && !o.open {
		o.transient = true
		o.startHideTimer()
	}
	if o.hlTimer != nil {
		o.hlTimer.Stop()
	}
	o.hlTimer = time.AfterFunc(700*time.Millisecond, func() {
		o.mu.Lock()
		defer o.mu.Unlock()
		o.highlight, o.glow = 0, 0
		o.render()
	})
	o.render()
}

// popsUp reports whether a key press shows the deck briefly: always for the
// click-through display or the undocked pop-up; a clickable docked deck
// only opens from its icon.
func (o *Overlay) popsUp() bool { return !o.opts.Dock || o.opts.ClickThrough }

// SetWindowVisible tells the overlay whether the NumDeck window is open, so
// the icon can hide while it is (HideIconWithWindow).
func (o *Overlay) SetWindowVisible(v bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.winShown == v {
		return
	}
	o.winShown = v
	o.render()
}

// Hide hides a briefly shown deck. An open deck stays.
func (o *Overlay) Hide() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.hideTimer != nil {
		o.hideTimer.Stop()
	}
	o.transient = false
	o.render()
}

// onNative handles events from the panels (on its own goroutine).
func (o *Overlay) onNative(ev macos.OverlayEvent) {
	o.mu.Lock()
	h := o.handlers
	switch ev.Kind {
	case macos.OverlayHandleClick:
		o.open = !(o.open || o.transient)
		o.transient = false
		o.render()
	case macos.OverlayClose:
		o.open, o.transient = false, false
		o.render()
	case macos.OverlayDrop:
		screens := macos.Screens()
		n := 0
		for _, s := range screens {
			r := screenRect(s)
			if ev.X >= r.L && ev.X < r.R && ev.Y >= r.T && ev.Y < r.B {
				n = s.Index
			}
		}
		edge, off := SnapToEdge(dockScreen(screens, n), ev.X, ev.Y, 1)
		o.opts.DockEdge, o.opts.DockOffset, o.opts.DockMonitor = edge, off, n
		o.render() // snap now; the saved settings come back through Configure
		o.mu.Unlock()
		if h.Moved != nil {
			h.Moved(edge, off, n)
		}
		return
	case macos.OverlayResize:
		o.opts.Scale = ClampScale(ev.X)
		o.render()
		o.mu.Unlock()
		if h.Resized != nil {
			h.Resized(o.opts.Scale)
		}
		return
	case macos.OverlayRun:
		o.mu.Unlock()
		if h.Run != nil && ev.Key >= 1 && ev.Key <= 9 {
			h.Run(ev.Key)
		}
		return
	}
	o.mu.Unlock()
}

// Monitors lists displays for the settings UI.
func Monitors() []MonitorInfo {
	var out []MonitorInfo
	for _, s := range macos.Screens() {
		out = append(out, MonitorInfo{Index: s.Index, Label: s.Label, Primary: s.Primary})
	}
	return out
}
