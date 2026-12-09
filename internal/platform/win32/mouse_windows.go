//go:build windows

package win32

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Mouse capture, cursors and window styles used by the overlay's handle and
// deck.

var (
	pSetCapture        = user32.NewProc("SetCapture")
	pReleaseCapture    = user32.NewProc("ReleaseCapture")
	pSetCursor         = user32.NewProc("SetCursor")
	pTrackMouseEvent   = user32.NewProc("TrackMouseEvent")
	pGetWindowLongPtrW = user32.NewProc("GetWindowLongPtrW")
)

const (
	WM_SETCURSOR      = 0x0020
	WM_MOUSEMOVE      = 0x0200
	WM_LBUTTONDOWN    = 0x0201
	WM_CAPTURECHANGED = 0x0215
	WM_MOUSELEAVE     = 0x02A3
	SWP_NOSIZE        = 0x0001
	IDC_HAND          = 32649
	IDC_SIZEALL       = 32646
	IDC_SIZENWSE      = 32642
	IDC_SIZENESW      = 32643
	tmeLeave          = 0x2
)

// SetCapture sends all mouse input to hwnd until ReleaseCapture.
func SetCapture(hwnd uintptr) { pSetCapture.Call(hwnd) }

// ReleaseCapture ends SetCapture.
func ReleaseCapture() { pReleaseCapture.Call() }

// SetCursorShape shows one of the system cursors (IDC_*).
func SetCursorShape(id uintptr) {
	c, _, _ := pLoadCursorW.Call(0, id)
	pSetCursor.Call(c)
}

type trackMouseEvent struct {
	Size      uint32
	Flags     uint32
	Track     uintptr
	HoverTime uint32
}

// TrackMouseLeave asks for one WM_MOUSELEAVE when the cursor leaves hwnd.
func TrackMouseLeave(hwnd uintptr) {
	t := trackMouseEvent{Flags: tmeLeave, Track: hwnd}
	t.Size = uint32(unsafe.Sizeof(t))
	pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&t)))
}

// SetExStyleBit sets or clears bits of a window's extended style.
func SetExStyleBit(hwnd uintptr, bits uint32, on bool) {
	idx := int32(-20) // GWL_EXSTYLE
	cur, _, _ := pGetWindowLongPtrW.Call(hwnd, uintptr(idx))
	next := cur &^ uintptr(bits)
	if on {
		next |= uintptr(bits)
	}
	if next != cur {
		pSetWindowLongPtrW.Call(hwnd, uintptr(idx), next)
	}
}

// SetWindowRoundRegionRect clips the window to a rounded rectangle given in
// client coordinates, which may extend past the window (to square off the
// corners on one side).
func SetWindowRoundRegionRect(hwnd uintptr, l, t, r, b, radius int32) {
	rgn, _, _ := pCreateRoundRectRgn.Call(uintptr(l), uintptr(t), uintptr(r+1), uintptr(b+1), uintptr(radius), uintptr(radius))
	pSetWindowRgn.Call(hwnd, rgn, 1)
}

// MouseXY extracts client coordinates from a mouse message's lParam.
func MouseXY(lp uintptr) (x, y int32) {
	return int32(int16(lp & 0xffff)), int32(int16(lp >> 16 & 0xffff))
}

// Ellipse draws a filled circle-ish ellipse without a border.
func (c *Canvas) Ellipse(r RECT, fill uint32) {
	c.RoundRect(r, r.Right-r.Left, fill, -1, 0)
}

var (
	msimg32        = windows.NewLazySystemDLL("msimg32.dll")
	pGradientFill  = msimg32.NewProc("GradientFill")
	pSelectClipRgn = gdi32.NewProc("SelectClipRgn")
)

type triVertex struct {
	X, Y                    int32
	Red, Green, Blue, Alpha uint16
}

type gradientRect struct{ UpperLeft, LowerRight uint32 }

func vertex(x, y int32, c uint32) triVertex {
	return triVertex{X: x, Y: y, Red: uint16(c&0xff) << 8, Green: uint16(c>>8&0xff) << 8, Blue: uint16(c>>16&0xff) << 8}
}

// GradientRoundRect fills a rounded rectangle with a top-to-bottom gradient.
func (c *Canvas) GradientRoundRect(r RECT, radius int32, top, bottom uint32) {
	rgn, _, _ := pCreateRoundRectRgn.Call(uintptr(r.Left), uintptr(r.Top), uintptr(r.Right+1), uintptr(r.Bottom+1), uintptr(radius), uintptr(radius))
	pSelectClipRgn.Call(c.DC, rgn)
	v := [2]triVertex{vertex(r.Left, r.Top, top), vertex(r.Right, r.Bottom, bottom)}
	g := gradientRect{0, 1}
	const gradientFillRectV = 1
	pGradientFill.Call(c.DC, uintptr(unsafe.Pointer(&v[0])), 2, uintptr(unsafe.Pointer(&g)), 1, gradientFillRectV)
	pSelectClipRgn.Call(c.DC, 0)
	pDeleteObject.Call(rgn)
}

// SetLayeredColorKey makes pixels of colour key fully transparent and
// click-through, so only what is drawn in other colours shows, and draws the
// rest at the given alpha.
func SetLayeredColorKey(hwnd uintptr, key uint32, alpha byte) {
	const lwaColorKey = 0x1
	pSetLayeredWindowAttrs.Call(hwnd, uintptr(key), uintptr(alpha), lwaColorKey|LWA_ALPHA)
}

// ClearWindowRegion removes a window region set by SetWindowRgn.
func ClearWindowRegion(hwnd uintptr) { pSetWindowRgn.Call(hwnd, 0, 1) }
