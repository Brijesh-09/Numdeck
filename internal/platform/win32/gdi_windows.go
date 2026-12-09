//go:build windows

package win32

import (
	"unsafe"
)

// RGB builds a COLORREF.
func RGB(r, g, b byte) uint32 { return uint32(r) | uint32(g)<<8 | uint32(b)<<16 }

// Canvas is a double-buffered GDI drawing surface for WM_PAINT.
type Canvas struct {
	hwnd    uintptr
	ps      PAINTSTRUCT
	wndDC   uintptr
	DC      uintptr
	bmp     uintptr
	oldBmp  uintptr
	W, H    int32
	objects []uintptr
}

// BeginCanvas starts painting hwnd into an off-screen bitmap.
func BeginCanvas(hwnd uintptr) *Canvas {
	c := &Canvas{hwnd: hwnd}
	c.wndDC, _, _ = pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&c.ps)))
	var rc RECT
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	c.W, c.H = rc.Right-rc.Left, rc.Bottom-rc.Top
	c.DC, _, _ = pCreateCompatibleDC.Call(c.wndDC)
	c.bmp, _, _ = pCreateCompatibleBitmap.Call(c.wndDC, uintptr(c.W), uintptr(c.H))
	c.oldBmp, _, _ = pSelectObject.Call(c.DC, c.bmp)
	pSetBkMode.Call(c.DC, TRANSPARENT)
	return c
}

// End blits the buffer to the window and frees GDI objects.
func (c *Canvas) End() {
	pBitBlt.Call(c.wndDC, 0, 0, uintptr(c.W), uintptr(c.H), c.DC, 0, 0, SRCCOPY)
	pSelectObject.Call(c.DC, c.oldBmp)
	pDeleteObject.Call(c.bmp)
	pDeleteDC.Call(c.DC)
	for _, o := range c.objects {
		pDeleteObject.Call(o)
	}
	pEndPaint.Call(c.hwnd, uintptr(unsafe.Pointer(&c.ps)))
}

// Fill paints a rectangle with a solid colour.
func (c *Canvas) Fill(r RECT, color uint32) {
	b, _, _ := pCreateSolidBrush.Call(uintptr(color))
	pFillRect.Call(c.DC, uintptr(unsafe.Pointer(&r)), b)
	pDeleteObject.Call(b)
}

// RoundRect draws a filled rounded rectangle with an optional border
// (border < 0 means none).
func (c *Canvas) RoundRect(r RECT, radius int32, fill uint32, border int64, borderWidth int32) {
	b, _, _ := pCreateSolidBrush.Call(uintptr(fill))
	var pen uintptr
	if border < 0 {
		pen, _, _ = pCreatePen.Call(PS_NULL, 0, 0)
	} else {
		pen, _, _ = pCreatePen.Call(PS_SOLID, uintptr(borderWidth), uintptr(border))
	}
	ob, _, _ := pSelectObject.Call(c.DC, b)
	op, _, _ := pSelectObject.Call(c.DC, pen)
	pRoundRect.Call(c.DC, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(radius), uintptr(radius))
	pSelectObject.Call(c.DC, ob)
	pSelectObject.Call(c.DC, op)
	pDeleteObject.Call(b)
	pDeleteObject.Call(pen)
}

// Font creates a font owned by the canvas (freed in End).
func (c *Canvas) Font(face string, height int32, weight int) uintptr {
	f, _, _ := pCreateFontW.Call(uintptr(-height), 0, 0, 0, uintptr(weight), 0, 0, 0, 1 /*DEFAULT_CHARSET*/, 0, 0,
		CLEARTYPE_QUALITY, 0, uintptr(unsafe.Pointer(UTF16(face))))
	c.objects = append(c.objects, f)
	return f
}

// Text draws text in r with the given font, colour and DT_* flags.
func (c *Canvas) Text(s string, r RECT, font uintptr, color uint32, flags uint32) {
	pSelectObject.Call(c.DC, font)
	pSetTextColor.Call(c.DC, uintptr(color))
	u := UTF16(s)
	pDrawTextW.Call(c.DC, uintptr(unsafe.Pointer(u)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), uintptr(flags|DT_NOPREFIX))
}

// WindowDPI returns the window's DPI, or 96 on systems without
// GetDpiForWindow (Windows 10 before 1607).
func WindowDPI(hwnd uintptr) uint32 {
	if pGetDpiForWindow.Find() != nil {
		return 96
	}
	r, _, _ := pGetDpiForWindow.Call(hwnd)
	if r == 0 {
		return 96
	}
	return uint32(r)
}

// IconFromPixels creates an HICON from straight-alpha ARGB pixels
// (row-major, top-down, 0xAARRGGBB).
func IconFromPixels(w, h int, argb []uint32) uintptr {
	bi := struct {
		Header bitmapInfoHeader
		Colors [1]uint32
	}{Header: bitmapInfoHeader{
		Size: uint32(unsafe.Sizeof(bitmapInfoHeader{})), Width: int32(w), Height: -int32(h),
		Planes: 1, BitCount: 32,
	}}
	var bits uintptr
	color, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if color == 0 || bits == 0 {
		return 0
	}
	copy(unsafe.Slice((*uint32)(unsafe.Pointer(bits)), w*h), argb)
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	ii := iconInfo{FIcon: 1, HbmMask: mask, HbmColor: color}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(color)
	pDeleteObject.Call(mask)
	return icon
}

// DestroyIcon frees an icon.
func DestroyIcon(h uintptr) {
	if h != 0 {
		pDestroyIcon.Call(h)
	}
}

// Menu is a popup menu builder.
type Menu struct{ H uintptr }

// NewPopupMenu creates an empty popup menu.
func NewPopupMenu() *Menu {
	h, _, _ := pCreatePopupMenu.Call()
	return &Menu{H: h}
}

// Item appends a command item.
func (m *Menu) Item(id int, text string, checked, disabled bool) {
	flags := uint32(MF_STRING)
	if checked {
		flags |= MF_CHECKED
	}
	if disabled {
		flags |= MF_GRAYED
	}
	pAppendMenuW.Call(m.H, uintptr(flags), uintptr(id), uintptr(unsafe.Pointer(UTF16(text))))
}

// Separator appends a separator.
func (m *Menu) Separator() { pAppendMenuW.Call(m.H, MF_SEPARATOR, 0, 0) }

// Sub appends a submenu (ownership passes to m).
func (m *Menu) Sub(text string, sub *Menu) {
	pAppendMenuW.Call(m.H, MF_POPUP, sub.H, uintptr(unsafe.Pointer(UTF16(text))))
}

// Track shows the menu at the cursor and returns the chosen command (0 if none).
func (m *Menu) Track(owner uintptr) int {
	pt := CursorPos()
	SetForegroundWindow(owner) // required so the menu closes when focus leaves
	r, _, _ := pTrackPopupMenu.Call(m.H, TPM_RETURNCMD|TPM_RIGHTBUTTON|TPM_BOTTOMALIGN,
		uintptr(pt.X), uintptr(pt.Y), 0, owner, 0)
	PostMessage(owner, WM_NULL, 0, 0)
	return int(r)
}

// Destroy frees the menu and its submenus.
func (m *Menu) Destroy() { pDestroyMenu.Call(m.H) }

// ShellNotifyIcon wraps Shell_NotifyIconW.
func ShellNotifyIcon(msg uint32, data *NOTIFYICONDATAW) bool {
	data.Size = uint32(unsafe.Sizeof(*data))
	r, _, _ := pShellNotifyIconW.Call(uintptr(msg), uintptr(unsafe.Pointer(data)))
	return r != 0
}

// SubclassWindow replaces a window's WndProc and returns the previous one.
func SubclassWindow(hwnd uintptr, proc uintptr) uintptr {
	gwl := GWLP_WNDPROC
	old, _, _ := pSetWindowLongPtrW.Call(hwnd, uintptr(gwl), proc)
	return old
}

// CallWindowProc forwards to a previous WndProc.
func CallWindowProc(prev, hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	r, _, _ := pCallWindowProcW.Call(prev, hwnd, uintptr(msg), wp, lp)
	return r
}
