// Package overlay draws the floating 3×3 shortcut overlay.
//
// There are two native windows, drawn without a WebView (GDI on Windows,
// AppKit on macOS), and neither ever takes focus:
//
//   - the handle: a small NumDeck tab docked to a screen edge. Clicking it
//     opens or closes the deck; dragging it moves it to another edge.
//   - the deck: the 3×3 grid of the active profile's keys, beside the
//     handle. Its keys can be clicked, and a corner grip resizes it.
//
// With the dock switched off, the deck alone pops up at a fixed position
// and lets clicks pass through, as in earlier versions.
package overlay

import "numdeck/internal/storage"

// Cell is one key in the overlay.
type Cell struct {
	Key      int    `json:"key"`
	Name     string `json:"name"`
	Icon     string `json:"icon"`
	Color    string `json:"color"`
	Assigned bool   `json:"assigned"`
}

// State is what the overlay displays.
type State struct {
	Profile string
	Active  bool
	Status  string  // short status text, e.g. "Shortcuts on"
	Cells   [9]Cell // index = key-1
}

// MonitorInfo describes a display for the settings UI.
type MonitorInfo struct {
	Index   int    `json:"index"`
	Label   string `json:"label"`
	Primary bool   `json:"primary"`
}

// glyphs maps Lucide icon names used by the UI to Segoe MDL2 Assets /
// Segoe Fluent Icons code points (identical in both fonts).
var glyphs = map[string]rune{
	"Globe": 0xE774, "AppWindow": 0xE737, "FolderOpen": 0xE838, "Folder": 0xE8B7, "SquareTerminal": 0xE756,
	"FileCode": 0xE943, "Code": 0xE943, "Keyboard": 0xE765, "Music": 0xE8D6, "Monitor": 0xE7F4,
	"TextCursorInput": 0xE8D2, "ClipboardCopy": 0xE8C8, "Clipboard": 0xE77F, "Timer": 0xE916,
	"Mic": 0xE720, "MicOff": 0xEC54, "Video": 0xE714, "Mail": 0xE715, "Calendar": 0xE787,
	"NotebookPen": 0xE70B, "MessageSquare": 0xE8BD, "Users": 0xE716, "HardDrive": 0xEDA2,
	"Calculator": 0xE8EF, "Bot": 0xE99A, "Sparkles": 0xE734, "Search": 0xE721, "BrainCircuit": 0xEA80,
	"Camera": 0xE722, "Scissors": 0xE8C6, "CircleDot": 0xE7C8, "LayoutGrid": 0xE7C4, "Minimize2": 0xE921,
	"Lock": 0xE72E, "Activity": 0xE9D9, "Settings": 0xE713, "ChevronRight": 0xE76C, "ChevronLeft": 0xE76B,
	"Plus": 0xE710, "Bell": 0xEA8F, "Play": 0xE768, "SkipForward": 0xE893, "SkipBack": 0xE892,
	"Volume2": 0xE767, "Volume1": 0xE993, "VolumeX": 0xE74F, "Headphones": 0xE7F6, "Tv": 0xE7F4,
	"Film": 0xE8B2, "ListMusic": 0xE90B, "Radio": 0xE7F5, "Container": 0xE7B8, "GitBranch": 0xE943,
	"Rocket": 0xE945, "Zap": 0xE945, "Star": 0xE734, "Heart": 0xEB51, "Coffee": 0xEC32,
	"Briefcase": 0xE821, "House": 0xE80F, "Link": 0xE71B, "Image": 0xEB9F, "Gamepad2": 0xE7FC,
	"Laptop": 0xE7F8, "Cloud": 0xE753, "Send": 0xE724, "Pencil": 0xE70F, "Smile": 0xE76E,
	"Download": 0xE896, "Upload": 0xE898, "RefreshCw": 0xE72C, "Power": 0xE7E8, "Moon": 0xE708,
	"Sun": 0xE706, "Wifi": 0xE701, "Bluetooth": 0xE702, "Printer": 0xE749, "Trash2": 0xE74D,
	"Save": 0xE74E, "Share2": 0xE72D, "Bookmark": 0xE8A4, "Workflow": 0xE8AB,
}

// Glyph returns the icon character for name, or 0.
func Glyph(name string) rune { return glyphs[name] }

// parseHex parses #rrggbb, falling back to a neutral violet.
func parseHex(s string) (r, g, b byte) {
	if len(s) == 7 && s[0] == '#' {
		var v [3]byte
		ok := true
		for i := 0; i < 3; i++ {
			hi, lo := hexVal(s[1+i*2]), hexVal(s[2+i*2])
			if hi < 0 || lo < 0 {
				ok = false
				break
			}
			v[i] = byte(hi<<4 | lo)
		}
		if ok {
			return v[0], v[1], v[2]
		}
	}
	return 0x8b, 0x5c, 0xf6
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

func mix(a, b byte, t float64) byte { return byte(float64(a)*(1-t) + float64(b)*t) }

// PlacementRect computes the overlay's top-left corner inside a work area.
func PlacementRect(position string, workL, workT, workR, workB, w, h, margin int32) (x, y int32) {
	switch position {
	case "top-left":
		return workL + margin, workT + margin
	case "top-center":
		return workL + (workR-workL-w)/2, workT + margin
	case "top-right":
		return workR - w - margin, workT + margin
	case "center":
		return workL + (workR-workL-w)/2, workT + (workB-workT-h)/2
	case "bottom-left":
		return workL + margin, workB - h - margin
	case "bottom-center":
		return workL + (workR-workL-w)/2, workB - h - margin
	default: // bottom-right
		return workR - w - margin, workB - h - margin
	}
}

// Handlers receive what the user does on the overlay itself. They are called
// on their own goroutine.
type Handlers struct {
	Run     func(key int)                                  // a key was clicked in the deck
	Moved   func(edge string, offset float64, monitor int) // the handle was dropped
	Resized func(scale float64)                            // the deck was resized
}

// Deck and handle sizes in points (DIPs on Windows) at scale 1.
const (
	BaseW, BaseH = 228, 212
	HandleLong   = 34 // along the edge (room for the icon and its glow)
	HandleShort  = 32 // away from the edge
	dockGap      = 6  // between handle and deck
	screenMargin = 8  // deck distance from the screen edge
)

// Deck layout at scale 1: a 3×3 grid of cells under a one-line header.
// native.m (macOS) draws with the same numbers.
const (
	DeckPad   = 10
	DeckTop   = 36 // header height plus DeckPad
	CellW     = 66
	CellH     = 52
	CellGap   = 5
	DeckRound = 14 // corner radius of the deck
)

// cellAt is the i-th cell of the grid in reading order (top-left first).
func cellAt(i int) Rect {
	l := DeckPad + float64(i%3)*(CellW+CellGap)
	t := DeckTop + float64(i/3)*(CellH+CellGap)
	return Rect{l, t, l + CellW, t + CellH}
}

// Rect is a rectangle in y-down desktop coordinates.
type Rect struct{ L, T, R, B float64 }

func (r Rect) W() float64 { return r.R - r.L }
func (r Rect) H() float64 { return r.B - r.T }

// Layout places the handle and the deck on one display.
type Layout struct {
	// Handle is the icon on the screen edge while the deck is closed.
	Handle Rect
	// Deck sits against the same edge, centred on the handle's position.
	Deck Rect
	// HeaderIcon is where the icon moves while the deck is open: the
	// left of the deck's header, where it works as a minimise button.
	HeaderIcon Rect
	// GripX/GripY is the deck corner with the resize grip: -1 = left/top,
	// 1 = right/bottom. It faces away from the docked edge, so the deck
	// grows away from it.
	GripX, GripY int
}

// Header icon, in deck points at scale 1: the icon's size, the (square)
// window around it with room for its glow, and its centre in the deck.
const (
	HeaderIconSize = 16
	HeaderIconBox  = 26
	headerIconX    = DeckPad + 9
	headerIconY    = DeckPad + 10
	// HeaderTitleX is where the profile name starts, right of the icon.
	HeaderTitleX = DeckPad + 24
)

func clamp(v, lo, hi float64) float64 {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// DockLayout computes the handle on edge of work (offset 0..1 along it),
// the deck against that edge centred on the handle, and the icon's place in
// the deck's header. ui is the display scale factor (1 on macOS, DPI/96 on
// Windows) applied to the fixed sizes.
func DockLayout(work Rect, edge string, offset, scale, ui float64) Layout {
	long, short, gap, margin := HandleLong*ui, HandleShort*ui, dockGap*ui, screenMargin*ui
	dw, dh := BaseW*scale*ui, BaseH*scale*ui
	offset = clamp(offset, 0, 1)
	var l Layout
	switch edge {
	case "left", "right":
		t := work.T + offset*(work.H()-long)
		cy := t + long/2
		y := clamp(cy-dh/2, work.T+margin, work.B-margin-dh)
		if edge == "left" {
			l.Handle = Rect{work.L, t, work.L + short, t + long}
			x := work.L + gap
			l.Deck = Rect{x, y, x + dw, y + dh}
			l.GripX, l.GripY = 1, 1
		} else {
			l.Handle = Rect{work.R - short, t, work.R, t + long}
			x := work.R - gap - dw
			l.Deck = Rect{x, y, x + dw, y + dh}
			l.GripX, l.GripY = -1, 1
		}
	default: // top, bottom
		x0 := work.L + offset*(work.W()-long)
		cx := x0 + long/2
		x := clamp(cx-dw/2, work.L+margin, work.R-margin-dw)
		if edge == "top" {
			l.Handle = Rect{x0, work.T, x0 + long, work.T + short}
			y := work.T + gap
			l.Deck = Rect{x, y, x + dw, y + dh}
			l.GripX, l.GripY = 1, 1
		} else {
			l.Handle = Rect{x0, work.B - short, x0 + long, work.B}
			y := work.B - gap - dh
			l.Deck = Rect{x, y, x + dw, y + dh}
			l.GripX, l.GripY = 1, -1
		}
	}
	k := scale * ui
	cx, cy, half := l.Deck.L+headerIconX*k, l.Deck.T+headerIconY*k, HeaderIconBox*k/2
	l.HeaderIcon = Rect{cx - half, cy - half, cx + half, cy + half}
	return l
}

// SnapToEdge finds the edge of work nearest to the point (x, y), where the
// user dropped the handle's centre, and the handle's offset along it. ui is
// the display scale factor, as for DockLayout.
func SnapToEdge(work Rect, x, y, ui float64) (edge string, offset float64) {
	long := HandleLong * ui
	x, y = clamp(x, work.L, work.R), clamp(y, work.T, work.B)
	d := map[string]float64{"left": x - work.L, "right": work.R - x, "top": y - work.T, "bottom": work.B - y}
	edge = "right"
	for _, e := range []string{"left", "right", "top", "bottom"} {
		if d[e] < d[edge] {
			edge = e
		}
	}
	if edge == "left" || edge == "right" {
		return edge, clamp((y-long/2-work.T)/(work.H()-long), 0, 1)
	}
	return edge, clamp((x-long/2-work.L)/(work.W()-long), 0, 1)
}

// ClampScale keeps a deck scale within the supported range.
func ClampScale(s float64) float64 {
	if s != s {
		return 1
	}
	return clamp(s, storage.MinOverlayScale, storage.MaxOverlayScale)
}
