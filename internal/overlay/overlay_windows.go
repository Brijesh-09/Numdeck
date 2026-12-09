//go:build windows

package overlay

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"numdeck/internal/platform/win32"
	"numdeck/internal/storage"
)

// Overlay owns two native windows on the loop thread: the docked handle and
// the deck. Both are layered, topmost tool windows with WS_EX_NOACTIVATE, so
// they never take focus or appear in the taskbar or Alt+Tab. The deck is
// click-through (WS_EX_TRANSPARENT) only with the dock switched off.
// Public methods only post to the loop.
type Overlay struct {
	loop     *win32.Loop
	log      *slog.Logger
	iconFont string

	// loop thread only
	deck, handle  uintptr
	opts          storage.OverlaySettings
	state         State
	handlers      Handlers
	open          bool // opened from the handle, hotkey or "keep visible"
	transient     bool // shown briefly
	highlight     int
	hlOK          bool
	glow          int // 0 none, 1 ran, 2 failed
	hideAt, hlAt  time.Time
	dpi           uint32 // of the display the deck is on
	scale         float64
	deckRect      Rect
	handleRect    Rect
	gripX, gripY  int
	interactive   bool
	hover, press  int // deck keys under the mouse / pressed
	closeDown     bool
	resizing      bool
	resizeStart   win32.POINT
	resizeFrom    Rect
	resizeScale   float64
	mouse         win32.POINT // last deck client position
	hHover, hDown bool
	hDragging     bool
	hStart        win32.POINT
	hFrom         Rect
	winShown      bool // the NumDeck window is open (see SetWindowVisible)
	iconInHeader  bool // the icon sits in the open deck's header
}

// New creates an overlay bound to the native loop.
func New(loop *win32.Loop, log *slog.Logger) *Overlay {
	o := &Overlay{loop: loop, log: log, dpi: 96, scale: 1, iconFont: "Segoe MDL2 Assets", gripX: 1, gripY: 1}
	if windows.RtlGetVersion().BuildNumber >= 22000 {
		o.iconFont = "Segoe Fluent Icons"
	}
	loop.OnExit(func() {
		for _, h := range []*uintptr{&o.deck, &o.handle} {
			if *h != 0 {
				win32.DestroyWindow(*h)
				*h = 0
			}
		}
	})
	return o
}

// SetHandlers sets what clicking a key, moving the handle and resizing do.
func (o *Overlay) SetHandlers(h Handlers) { _ = o.loop.Post(func() { o.handlers = h }) }

// Configure applies settings.
func (o *Overlay) Configure(opts storage.OverlaySettings) {
	_ = o.loop.Post(func() {
		o.opts = opts
		if !opts.Enabled {
			o.open, o.transient = false, false
		} else if opts.Persistent {
			o.open = true
		}
		o.render()
	})
}

// Show displays the deck briefly unless it is open.
func (o *Overlay) Show(st State) {
	_ = o.loop.Post(func() {
		o.state = st
		if o.opts.Enabled && !o.open {
			o.transient = true
			o.armHide()
		}
		o.render()
	})
}

// Toggle opens or closes the deck.
func (o *Overlay) Toggle(st State) {
	_ = o.loop.Post(func() {
		o.state = st
		if !o.opts.Enabled {
			return
		}
		o.open = !(o.open || o.transient)
		o.transient = false
		o.render()
	})
}

// Update refreshes the contents.
func (o *Overlay) Update(st State) {
	_ = o.loop.Post(func() {
		o.state = st
		o.render()
	})
}

// Highlight shows that key ran: the handle glows and the key flashes if the
// deck is visible. With the dock off the deck pops up briefly, as before.
func (o *Overlay) Highlight(key int, ok bool) {
	_ = o.loop.Post(func() {
		if !o.opts.Enabled {
			return
		}
		o.highlight, o.hlOK, o.glow = key, ok, 1
		if !ok {
			o.glow = 2
		}
		if o.popsUp() && !o.open {
			o.transient = true
			o.armHide()
		}
		at := time.Now().Add(700 * time.Millisecond)
		o.hlAt = at
		time.AfterFunc(700*time.Millisecond, func() {
			_ = o.loop.Post(func() {
				if o.hlAt.Equal(at) {
					o.highlight, o.glow = 0, 0
					o.render()
				}
			})
		})
		o.render()
	})
}

// popsUp reports whether a key press shows the deck briefly: always for the
// click-through display or the undocked pop-up; a clickable docked deck
// only opens from its icon.
func (o *Overlay) popsUp() bool { return !o.opts.Dock || o.opts.ClickThrough }

// SetWindowVisible tells the overlay whether the NumDeck window is open, so
// the icon can hide while it is (HideIconWithWindow).
func (o *Overlay) SetWindowVisible(v bool) {
	_ = o.loop.Post(func() {
		if o.winShown != v {
			o.winShown = v
			o.render()
		}
	})
}

// Hide hides a briefly shown deck; an open deck stays.
func (o *Overlay) Hide() {
	_ = o.loop.Post(func() {
		o.transient = false
		o.render()
	})
}

func (o *Overlay) armHide() {
	d := o.opts.DurationMs
	if d <= 0 {
		d = 2500
	}
	at := time.Now().Add(time.Duration(d) * time.Millisecond)
	o.hideAt = at
	time.AfterFunc(time.Duration(d)*time.Millisecond, func() {
		_ = o.loop.Post(func() {
			if o.hideAt.Equal(at) {
				o.transient = false
				o.render()
			}
		})
	})
}

func toRect(r win32.RECT) Rect {
	return Rect{float64(r.Left), float64(r.Top), float64(r.Right), float64(r.Bottom)}
}

// dockMonitor is the display the handle lives on (1-based index, else the
// primary display).
func dockMonitor(n int) (Rect, uint32) {
	mons := win32.Monitors()
	if n >= 1 && n <= len(mons) {
		return toRect(mons[n-1].Work), mons[n-1].DPI
	}
	for _, m := range mons {
		if m.Primary {
			return toRect(m.Work), m.DPI
		}
	}
	if len(mons) > 0 {
		return toRect(mons[0].Work), mons[0].DPI
	}
	return Rect{0, 0, 1280, 720}, 96
}

// popupMonitor picks the display for the pop-up deck (dock off).
func (o *Overlay) popupMonitor() (Rect, uint32) {
	mons := win32.Monitors()
	switch {
	case o.opts.Monitor == -1:
		h := win32.MonitorFromPoint(win32.CursorPos(), win32.MONITOR_DEFAULTTONEAREST)
		for _, m := range mons {
			if m.Handle == h {
				return toRect(m.Work), m.DPI
			}
		}
	case o.opts.Monitor >= 1 && o.opts.Monitor <= len(mons):
		return toRect(mons[o.opts.Monitor-1].Work), mons[o.opts.Monitor-1].DPI
	}
	return dockMonitor(0)
}

func (o *Overlay) window(h *uintptr, class string, ex uint32) bool {
	if *h != 0 {
		return true
	}
	hwnd, err := win32.CreateWindow(class, "NumDeck", ex, win32.WS_POPUP, 0, 0, 10, 10, o.proc)
	if err != nil {
		o.log.Error("overlay window", "class", class, "err", err)
		return false
	}
	*h = hwnd
	return true
}

func ri(v float64) int32 { return int32(math.Round(v)) }

// render applies the current state to both windows (loop thread).
func (o *Overlay) render() {
	dock := o.opts.Enabled && o.opts.Dock
	deckShown := o.opts.Enabled && (o.open || o.transient)
	if !o.resizing {
		o.scale = ClampScale(o.opts.Scale)
	}
	var deck Rect
	if o.opts.Enabled && dock {
		work, dpi := dockMonitor(o.opts.DockMonitor)
		ui := float64(dpi) / 96
		l := DockLayout(work, o.opts.DockEdge, o.opts.DockOffset, o.scale, ui)
		o.handleRect, deck, o.gripX, o.gripY, o.dpi = l.Handle, l.Deck, l.GripX, l.GripY, dpi
		// Open: the icon moves into the deck's header as a minimise button.
		if deckShown {
			o.handleRect = l.HeaderIcon
		}
	} else if o.opts.Enabled {
		work, dpi := o.popupMonitor()
		o.dpi = dpi
		ui := float64(dpi) / 96
		w, h := BaseW*o.scale*ui, BaseH*o.scale*ui
		x, y := PlacementRect(o.opts.Position, ri(work.L), ri(work.T), ri(work.R), ri(work.B), ri(w), ri(h), ri(24*ui))
		deck = Rect{float64(x), float64(y), float64(x) + w, float64(y) + h}
	}
	o.interactive = dock && !o.opts.ClickThrough
	o.iconInHeader = dock && deckShown
	iconShown := dock && (deckShown || !(o.opts.HideIconWithWindow && o.winShown))

	// Handle.
	if iconShown && o.window(&o.handle, "NumDeckHandle", win32.WS_EX_LAYERED|win32.WS_EX_TOPMOST|win32.WS_EX_TOOLWINDOW|win32.WS_EX_NOACTIVATE) {
		if !o.hDragging {
			r := o.handleRect
			win32.SetWindowPos(o.handle, win32.HWND_TOPMOST, ri(r.L), ri(r.T), ri(r.W()), ri(r.H()), win32.SWP_NOACTIVATE|win32.SWP_SHOWWINDOW)
			win32.ClearWindowRegion(o.handle)
		}
		win32.SetLayeredColorKey(o.handle, tabKey, byte(math.Round(o.opts.Opacity*255)))
		win32.ShowWindow(o.handle, win32.SW_SHOWNOACTIVATE)
		win32.InvalidateRect(o.handle)
	} else if o.handle != 0 {
		win32.ShowWindow(o.handle, win32.SW_HIDE)
	}

	// Deck.
	if deckShown && o.window(&o.deck, "NumDeckOverlay", win32.WS_EX_LAYERED|win32.WS_EX_TOPMOST|win32.WS_EX_TOOLWINDOW|win32.WS_EX_NOACTIVATE) {
		win32.SetExStyleBit(o.deck, win32.WS_EX_TRANSPARENT, !o.interactive)
		if !o.resizing {
			o.deckRect = deck
			win32.SetWindowPos(o.deck, win32.HWND_TOPMOST, ri(deck.L), ri(deck.T), ri(deck.W()), ri(deck.H()), win32.SWP_NOACTIVATE|win32.SWP_SHOWWINDOW)
			win32.SetWindowRoundRegion(o.deck, ri(deck.W()), ri(deck.H()), o.ds(2*DeckRound))
		}
		win32.SetLayeredAlpha(o.deck, byte(math.Round(o.opts.Opacity*255)))
		win32.ShowWindow(o.deck, win32.SW_SHOWNOACTIVATE)
		win32.InvalidateRect(o.deck)
		if o.iconInHeader && o.handle != 0 {
			// Keep the icon above the deck whose header it sits in.
			win32.SetWindowPos(o.handle, win32.HWND_TOPMOST, 0, 0, 0, 0, win32.SWP_NOACTIVATE|win32.SWP_NOSIZE|swpNoMove)
		}
	} else if o.deck != 0 {
		o.hover, o.press = 0, 0
		win32.ShowWindow(o.deck, win32.SW_HIDE)
	}
}

// revealed reports whether the icon is in its hovered/open look.
func (o *Overlay) revealed() bool {
	return o.hHover || o.hDown || o.hDragging || o.open || o.transient
}

// tabKey is the colour-key background of the tab window: it is transparent
// and click-through, so only the icon shows.
var tabKey = win32.RGB(0x01, 0x00, 0x01)

// us scales a handle size by DPI; ds scales a deck size by DPI and deck scale.
func (o *Overlay) us(v float64) int32 { return ri(v * float64(o.dpi) / 96) }
func (o *Overlay) ds(v float64) int32 { return ri(v * float64(o.dpi) / 96 * o.scale) }

// base converts deck client pixels to scale-1 points.
func (o *Overlay) base(x, y int32) (float64, float64) {
	f := float64(o.dpi) / 96 * o.scale
	return float64(x) / f, float64(y) / f
}

func in(x, y float64, r Rect) bool { return x >= r.L && x < r.R && y >= r.T && y < r.B }

var keyOrder = []int{7, 8, 9, 4, 5, 6, 1, 2, 3}

const swpNoMove = 0x0002

// closable reports whether the deck shows its own close button: only a
// clickable deck without the icon (which minimises it) in its header.
func (o *Overlay) closable() bool { return o.interactive && o.open && !o.iconInHeader }

func (o *Overlay) closeRect() Rect {
	return Rect{BaseW - DeckPad - 16, DeckPad + 2, BaseW - DeckPad, DeckPad + 18}
}
func (o *Overlay) gripRect() Rect {
	x, y := 0.0, 0.0
	if o.gripX > 0 {
		x = BaseW - 18
	}
	if o.gripY > 0 {
		y = BaseH - 18
	}
	return Rect{x, y, x + 18, y + 18}
}

func (o *Overlay) keyAt(x, y float64) int {
	for i, k := range keyOrder {
		if in(x, y, cellAt(i)) && o.state.Cells[k-1].Assigned {
			return k
		}
	}
	return 0
}

func (o *Overlay) proc(hwnd uintptr, msg uint32, wp, lp uintptr) (uintptr, bool) {
	switch msg {
	case win32.WM_MOUSEACTIVATE:
		return win32.MA_NOACTIVATE, true
	case win32.WM_ERASEBKGND:
		return 1, true
	case win32.WM_PAINT:
		if hwnd == o.handle {
			o.paintHandle(hwnd)
		} else {
			o.paintDeck(hwnd)
		}
		return 0, true
	case win32.WM_DPICHANGED:
		return 0, true // sizes are set explicitly on every render
	}
	if hwnd == o.handle {
		return o.handleMouse(hwnd, msg, lp)
	}
	if hwnd == o.deck && o.interactive {
		return o.deckMouse(hwnd, msg, lp)
	}
	return 0, false
}

func (o *Overlay) handleMouse(hwnd uintptr, msg uint32, lp uintptr) (uintptr, bool) {
	switch msg {
	case win32.WM_SETCURSOR:
		if o.hDragging {
			win32.SetCursorShape(win32.IDC_SIZEALL)
		} else {
			win32.SetCursorShape(win32.IDC_HAND)
		}
		return 1, true
	case win32.WM_LBUTTONDOWN:
		win32.SetCapture(hwnd)
		o.hDown, o.hDragging = true, false
		o.hStart, o.hFrom = win32.CursorPos(), o.handleRect
		win32.InvalidateRect(hwnd)
		return 0, true
	case win32.WM_MOUSEMOVE:
		if !o.hHover {
			o.hHover = true
			win32.TrackMouseLeave(hwnd)
			win32.InvalidateRect(hwnd)
		}
		if o.hDown {
			p := win32.CursorPos()
			dx, dy := p.X-o.hStart.X, p.Y-o.hStart.Y
			if !o.hDragging && dx*dx+dy*dy >= 16 {
				o.hDragging = true
			}
			if o.hDragging {
				win32.SetWindowPos(hwnd, win32.HWND_TOPMOST, ri(o.hFrom.L)+dx, ri(o.hFrom.T)+dy, 0, 0, win32.SWP_NOACTIVATE|win32.SWP_NOSIZE)
			}
		}
		return 0, true
	case win32.WM_MOUSELEAVE:
		o.hHover = false
		win32.InvalidateRect(hwnd)
		return 0, true
	case win32.WM_LBUTTONUP:
		if !o.hDown {
			return 0, true
		}
		dragged := o.hDragging
		o.hDown, o.hDragging = false, false
		win32.ReleaseCapture()
		if !dragged {
			o.open = !(o.open || o.transient)
			o.transient = false
			o.render()
			return 0, true
		}
		p := win32.CursorPos()
		cx := (o.hFrom.L+o.hFrom.R)/2 + float64(p.X-o.hStart.X)
		cy := (o.hFrom.T+o.hFrom.B)/2 + float64(p.Y-o.hStart.Y)
		n := 0
		for i, m := range win32.Monitors() {
			if in(cx, cy, toRect(m.Bounds)) {
				n = i + 1
			}
		}
		work, dpi := dockMonitor(n)
		edge, off := SnapToEdge(work, cx, cy, float64(dpi)/96)
		o.opts.DockEdge, o.opts.DockOffset, o.opts.DockMonitor = edge, off, n
		o.render()
		if h := o.handlers.Moved; h != nil {
			go h(edge, off, n)
		}
		return 0, true
	case win32.WM_CAPTURECHANGED:
		if o.hDragging {
			o.hDown, o.hDragging = false, false
			o.render()
		}
		return 0, true
	}
	return 0, false
}

func (o *Overlay) deckMouse(hwnd uintptr, msg uint32, lp uintptr) (uintptr, bool) {
	switch msg {
	case win32.WM_SETCURSOR:
		x, y := o.base(o.mouse.X, o.mouse.Y)
		switch {
		case o.resizing || in(x, y, o.gripRect()):
			if o.gripX == o.gripY {
				win32.SetCursorShape(win32.IDC_SIZENWSE)
			} else {
				win32.SetCursorShape(win32.IDC_SIZENESW)
			}
		case o.keyAt(x, y) != 0 || (o.closable() && in(x, y, o.closeRect())):
			win32.SetCursorShape(win32.IDC_HAND)
		default:
			win32.SetCursorShape(win32.IDC_ARROW)
		}
		return 1, true
	case win32.WM_LBUTTONDOWN:
		mx, my := win32.MouseXY(lp)
		o.mouse = win32.POINT{X: mx, Y: my}
		x, y := o.base(mx, my)
		win32.SetCapture(hwnd)
		switch {
		case in(x, y, o.gripRect()):
			o.resizing = true
			o.resizeStart, o.resizeFrom, o.resizeScale = win32.CursorPos(), o.deckRect, o.scale
		case o.closable() && in(x, y, o.closeRect()):
			o.closeDown = true
		default:
			o.press = o.keyAt(x, y)
		}
		win32.InvalidateRect(hwnd)
		return 0, true
	case win32.WM_MOUSEMOVE:
		mx, my := win32.MouseXY(lp)
		o.mouse = win32.POINT{X: mx, Y: my}
		if o.resizing {
			p := win32.CursorPos()
			ui := float64(o.dpi) / 96
			dx := float64(p.X-o.resizeStart.X) * float64(o.gripX)
			dy := float64(p.Y-o.resizeStart.Y) * float64(o.gripY)
			s := ClampScale(o.resizeScale + (dx/(BaseW*ui)+dy/(BaseH*ui))/2)
			w, h := BaseW*s*ui, BaseH*s*ui
			f := o.resizeFrom
			x, y := f.L, f.T
			if o.gripX < 0 {
				x = f.R - w
			}
			if o.gripY < 0 {
				y = f.B - h
			}
			o.scale = s
			win32.SetWindowPos(hwnd, win32.HWND_TOPMOST, ri(x), ri(y), ri(w), ri(h), win32.SWP_NOACTIVATE)
			win32.SetWindowRoundRegion(hwnd, ri(w), ri(h), o.ds(20))
			win32.InvalidateRect(hwnd)
			return 0, true
		}
		win32.TrackMouseLeave(hwnd)
		if k := o.keyAt(o.base(mx, my)); k != o.hover {
			o.hover = k
			win32.InvalidateRect(hwnd)
		}
		return 0, true
	case win32.WM_MOUSELEAVE:
		if o.hover != 0 {
			o.hover = 0
			win32.InvalidateRect(hwnd)
		}
		return 0, true
	case win32.WM_LBUTTONUP:
		win32.ReleaseCapture()
		x, y := o.base(win32.MouseXY(lp))
		switch {
		case o.resizing:
			o.resizing = false
			s := o.scale
			o.opts.Scale = s
			o.render()
			if h := o.handlers.Resized; h != nil && math.Abs(s-o.resizeScale) > 0.001 {
				go h(s)
			}
		case o.closeDown:
			o.closeDown = false
			if in(x, y, o.closeRect()) {
				o.open, o.transient = false, false
				o.render()
			}
		case o.press != 0:
			k := o.press
			o.press = 0
			if o.keyAt(x, y) == k {
				if h := o.handlers.Run; h != nil {
					go h(k)
				}
			}
		}
		win32.InvalidateRect(hwnd)
		return 0, true
	case win32.WM_CAPTURECHANGED:
		if o.resizing {
			o.resizing = false
			o.render()
		}
		o.press, o.closeDown = 0, false
		return 0, true
	}
	return 0, false
}

var (
	colBg     = win32.RGB(0x12, 0x12, 0x16)
	colBorder = win32.RGB(0x2c, 0x2c, 0x34)
	colCell   = win32.RGB(0x1c, 0x1c, 0x22)
	colText   = win32.RGB(0xf4, 0xf4, 0xf5)
	colMuted  = win32.RGB(0x8a, 0x8a, 0x96)
	colDim    = win32.RGB(0x4a, 0x4a, 0x55)
	colOn     = win32.RGB(0x22, 0xc5, 0x5e)
	colFail   = win32.RGB(0xef, 0x44, 0x44)
	colViolet = win32.RGB(0x8b, 0x5c, 0xf6)
)

func blend(base [3]byte, r, g, b byte, t float64) uint32 {
	return win32.RGB(mix(base[0], r, t), mix(base[1], g, t), mix(base[2], b, t))
}

func (o *Overlay) paintDeck(hwnd uintptr) {
	c := win32.BeginCanvas(hwnd)
	defer c.End()
	s := func(v int32) int32 { return o.ds(float64(v)) }
	rect := func(r Rect) win32.RECT {
		return win32.RECT{Left: o.ds(r.L), Top: o.ds(r.T), Right: o.ds(r.R), Bottom: o.ds(r.B)}
	}
	c.Fill(win32.RECT{Right: c.W, Bottom: c.H}, colBg)
	c.RoundRect(win32.RECT{Right: c.W, Bottom: c.H}, s(2*DeckRound), colBg, int64(colBorder), 1)

	pad := s(DeckPad)
	title := c.Font("Segoe UI Variable Display", s(12), win32.FW_SEMIBOLD)
	small := c.Font("Segoe UI", s(10), win32.FW_NORMAL)
	tiny := c.Font("Segoe UI", s(9), win32.FW_NORMAL)
	label := c.Font("Segoe UI", s(10), win32.FW_SEMIBOLD)
	icon := c.Font(o.iconFont, s(16), win32.FW_NORMAL)
	letter := c.Font("Segoe UI Variable Display", s(15), win32.FW_SEMIBOLD)

	// Header: profile name and a status dot (green = shortcuts on, amber =
	// needs permission, grey = off).
	closable := o.closable()
	right := c.W - pad
	if closable {
		right -= s(22)
	}
	titleX := pad + s(2)
	if o.iconInHeader {
		titleX = s(HeaderTitleX)
	}
	c.Text(o.state.Profile, win32.RECT{Left: titleX, Top: pad, Right: right - s(14), Bottom: pad + s(20)}, title, colText,
		win32.DT_LEFT|win32.DT_VCENTER|win32.DT_SINGLELINE|win32.DT_END_ELLIPSIS)
	dot := colDim
	switch {
	case o.state.Active:
		dot = colOn
	case strings.Contains(o.state.Status, "ermission"):
		dot = win32.RGB(0xf5, 0x9e, 0x0b)
	}
	c.Ellipse(win32.RECT{Left: right - s(8), Top: pad + s(6), Right: right - s(1), Bottom: pad + s(13)}, dot)
	if closable {
		cr := rect(o.closeRect())
		fill := win32.RGB(0x26, 0x26, 0x2e)
		if o.closeDown {
			fill = win32.RGB(0x3a, 0x3a, 0x44)
		}
		c.Ellipse(cr, fill)
		c.Text("✕", cr, small, colMuted, win32.DT_CENTER|win32.DT_VCENTER|win32.DT_SINGLELINE)
	}

	cellBase := [3]byte{0x1c, 0x1c, 0x22}
	for i, key := range keyOrder {
		r := rect(cellAt(i))
		cell := o.state.Cells[key-1]
		ar, ag, ab := parseHex(cell.Color)
		accent := win32.RGB(ar, ag, ab)
		fill, border, bw := colCell, int64(-1), s(2)
		switch {
		case o.highlight == key || o.press == key:
			hr, hg, hb := ar, ag, ab
			if o.highlight == key && !o.hlOK {
				hr, hg, hb = 0xef, 0x44, 0x44
			}
			fill, border = blend(cellBase, hr, hg, hb, 0.35), int64(win32.RGB(hr, hg, hb))
		case o.hover == key:
			fill, border, bw = blend(cellBase, ar, ag, ab, 0.12), int64(accent), 1
		}
		c.RoundRect(r, s(20), fill, border, bw)
		c.Text(strconv.Itoa(key), win32.RECT{Left: r.Left + s(6), Top: r.Top + s(3), Right: r.Left + s(22), Bottom: r.Top + s(15)},
			tiny, colMuted, win32.DT_LEFT|win32.DT_SINGLELINE)
		if !cell.Assigned {
			c.Text("—", r, small, colDim, win32.DT_CENTER|win32.DT_VCENTER|win32.DT_SINGLELINE)
			continue
		}
		iconRect := win32.RECT{Left: r.Left, Top: r.Top + s(7), Right: r.Right, Bottom: r.Top + s(31)}
		if g := Glyph(cell.Icon); g != 0 {
			c.Text(string(g), iconRect, icon, accent, win32.DT_CENTER|win32.DT_VCENTER|win32.DT_SINGLELINE)
		} else {
			first := "?"
			for _, ch := range cell.Name {
				first = string(ch)
				break
			}
			c.Text(first, iconRect, letter, accent, win32.DT_CENTER|win32.DT_VCENTER|win32.DT_SINGLELINE)
		}
		c.Text(cell.Name, win32.RECT{Left: r.Left + s(4), Top: r.Bottom - s(19), Right: r.Right - s(4), Bottom: r.Bottom - s(4)},
			label, colText, win32.DT_CENTER|win32.DT_VCENTER|win32.DT_SINGLELINE|win32.DT_END_ELLIPSIS)
	}

	if o.interactive {
		// Resize grip: three dots along the diagonal of the grip corner.
		g := o.gripRect()
		cx, cy := g.R-5, g.B-5
		if o.gripX < 0 {
			cx = g.L + 5
		}
		if o.gripY < 0 {
			cy = g.T + 5
		}
		col := colDim
		if o.resizing {
			col = colMuted
		}
		for i := 0; i < 3; i++ {
			d := float64(i) * 3.5
			x := cx - d*float64(o.gripX)
			y := cy - (7-d)*float64(o.gripY)
			c.Ellipse(win32.RECT{Left: o.ds(x - 1.2), Top: o.ds(y - 1.2), Right: o.ds(x + 1.2), Bottom: o.ds(y + 1.2)}, col)
		}
	}
}

func (o *Overlay) paintHandle(hwnd uintptr) {
	c := win32.BeginCanvas(hwnd)
	defer c.End()
	u := func(v float64) int32 { return o.us(v) }
	c.Fill(win32.RECT{Right: c.W, Bottom: c.H}, tabKey)

	// The NumDeck icon: a violet gradient tile with a 3×3 grid. It grows a
	// little when hovered or open, and turns red when a key fails.
	lw := u(20)
	switch {
	case o.iconInHeader:
		lw = o.ds(HeaderIconSize)
	case o.revealed():
		lw = u(22)
	}
	lx, ly := (c.W-lw)/2, (c.H-lw)/2
	logo := win32.RECT{Left: lx, Top: ly, Right: lx + lw, Bottom: ly + lw}
	top, bottom := win32.RGB(0xa7, 0x8b, 0xfa), win32.RGB(0x6d, 0x28, 0xd9)
	switch {
	case o.glow == 2:
		top, bottom = win32.RGB(0xf8, 0x71, 0x71), win32.RGB(0xdc, 0x26, 0x26)
	case o.glow == 1:
		top, bottom = win32.RGB(0xc4, 0xb5, 0xfd), win32.RGB(0x7c, 0x3a, 0xed)
	}
	c.GradientRoundRect(logo, lw*56/100, top, bottom)
	dot, step := lw*15/100, lw*23/100
	if dot < 2 {
		dot = 2
	}
	for i := int32(0); i < 9; i++ {
		x := lx + lw/2 - step - dot/2 + (i%3)*step
		y := ly + lw/2 - step - dot/2 + (i/3)*step
		col := win32.RGB(0xe9, 0xe3, 0xff)
		if i == 4 {
			col = win32.RGB(0xff, 0xff, 0xff)
		}
		c.RoundRect(win32.RECT{Left: x, Top: y, Right: x + dot, Bottom: y + dot}, dot/2, col, -1, 0)
	}

	// Status light on the icon's corner: green while shortcuts are on.
	dc := win32.RGB(0x8a, 0x8a, 0x96)
	if o.state.Active {
		dc = win32.RGB(0x34, 0xd3, 0x99)
	}
	ds := u(5.5)
	dx, dy := logo.Right-ds/2-u(1), logo.Top-ds/2+u(1)
	c.Ellipse(win32.RECT{Left: dx, Top: dy, Right: dx + ds, Bottom: dy + ds}, dc)
}

// Monitors lists displays for the settings UI.
func Monitors() []MonitorInfo {
	var out []MonitorInfo
	for i, m := range win32.Monitors() {
		w, h := m.Bounds.Right-m.Bounds.Left, m.Bounds.Bottom-m.Bounds.Top
		label := fmt.Sprintf("Display %d — %d×%d at %d%%", i+1, w, h, m.DPI*100/96)
		if m.Primary {
			label += " (primary)"
		}
		out = append(out, MonitorInfo{Index: i + 1, Label: label, Primary: m.Primary})
	}
	return out
}
