//go:build windows

package win32

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	wtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")
	shcore   = windows.NewLazySystemDLL("shcore.dll")

	pSetWindowsHookExW      = user32.NewProc("SetWindowsHookExW")
	pCallNextHookEx         = user32.NewProc("CallNextHookEx")
	pUnhookWindowsHookEx    = user32.NewProc("UnhookWindowsHookEx")
	pGetMessageW            = user32.NewProc("GetMessageW")
	pTranslateMessage       = user32.NewProc("TranslateMessage")
	pDispatchMessageW       = user32.NewProc("DispatchMessageW")
	pPostMessageW           = user32.NewProc("PostMessageW")
	pPostQuitMessage        = user32.NewProc("PostQuitMessage")
	pRegisterClassExW       = user32.NewProc("RegisterClassExW")
	pCreateWindowExW        = user32.NewProc("CreateWindowExW")
	pDestroyWindow          = user32.NewProc("DestroyWindow")
	pDefWindowProcW         = user32.NewProc("DefWindowProcW")
	pRegisterHotKey         = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey       = user32.NewProc("UnregisterHotKey")
	pGetKeyState            = user32.NewProc("GetKeyState")
	pSendInput              = user32.NewProc("SendInput")
	pShowWindow             = user32.NewProc("ShowWindow")
	pSetWindowPos           = user32.NewProc("SetWindowPos")
	pInvalidateRect         = user32.NewProc("InvalidateRect")
	pBeginPaint             = user32.NewProc("BeginPaint")
	pEndPaint               = user32.NewProc("EndPaint")
	pGetClientRect          = user32.NewProc("GetClientRect")
	pSetLayeredWindowAttrs  = user32.NewProc("SetLayeredWindowAttributes")
	pSetTimer               = user32.NewProc("SetTimer")
	pKillTimer              = user32.NewProc("KillTimer")
	pLoadCursorW            = user32.NewProc("LoadCursorW")
	pCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	pAppendMenuW            = user32.NewProc("AppendMenuW")
	pTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	pDestroyMenu            = user32.NewProc("DestroyMenu")
	pSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	pGetCursorPos           = user32.NewProc("GetCursorPos")
	pMonitorFromPoint       = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW        = user32.NewProc("GetMonitorInfoW")
	pEnumDisplayMonitors    = user32.NewProc("EnumDisplayMonitors")
	pGetDpiForWindow        = user32.NewProc("GetDpiForWindow")
	pRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	pOpenClipboard          = user32.NewProc("OpenClipboard")
	pCloseClipboard         = user32.NewProc("CloseClipboard")
	pEmptyClipboard         = user32.NewProc("EmptyClipboard")
	pSetClipboardData       = user32.NewProc("SetClipboardData")
	pLockWorkStation        = user32.NewProc("LockWorkStation")
	pCreateIconIndirect     = user32.NewProc("CreateIconIndirect")
	pDestroyIcon            = user32.NewProc("DestroyIcon")
	pGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	pSetWindowRgn           = user32.NewProc("SetWindowRgn")
	pFillRect               = user32.NewProc("FillRect")
	pDrawTextW              = user32.NewProc("DrawTextW")
	pSetWindowLongPtrW      = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProcW        = user32.NewProc("CallWindowProcW")
	pEnumWindows            = user32.NewProc("EnumWindows")
	pGetWindowThreadPID     = user32.NewProc("GetWindowThreadProcessId")
	pGetClassNameW          = user32.NewProc("GetClassNameW")
	pMapVirtualKeyW         = user32.NewProc("MapVirtualKeyW")
	pIsWindowVisible        = user32.NewProc("IsWindowVisible")

	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pCreateRoundRectRgn     = gdi32.NewProc("CreateRoundRectRgn")
	pCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap           = gdi32.NewProc("CreateBitmap")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pGlobalFree       = kernel32.NewProc("GlobalFree")

	pShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")

	pWTSRegisterSessionNotification   = wtsapi32.NewProc("WTSRegisterSessionNotification")
	pWTSUnRegisterSessionNotification = wtsapi32.NewProc("WTSUnRegisterSessionNotification")

	pGetDpiForMonitor = shcore.NewProc("GetDpiForMonitor")
)

// Window messages and constants.
const (
	WM_CREATE              = 0x0001
	WM_DESTROY             = 0x0002
	WM_PAINT               = 0x000F
	WM_CLOSE               = 0x0010
	WM_ERASEBKGND          = 0x0014
	WM_NULL                = 0x0000
	WM_KEYDOWN             = 0x0100
	WM_KEYUP               = 0x0101
	WM_SYSKEYDOWN          = 0x0104
	WM_SYSKEYUP            = 0x0105
	WM_COMMAND             = 0x0111
	WM_SYSCOMMAND          = 0x0112
	WM_TIMER               = 0x0113
	WM_MOUSEACTIVATE       = 0x0021
	WM_LBUTTONUP           = 0x0202
	WM_LBUTTONDBLCLK       = 0x0203
	WM_RBUTTONUP           = 0x0205
	WM_CONTEXTMENU         = 0x007B
	WM_HOTKEY              = 0x0312
	WM_POWERBROADCAST      = 0x0218
	WM_WTSSESSION_CHANGE   = 0x02B1
	WM_DISPLAYCHANGE       = 0x007E
	WM_DPICHANGED          = 0x02E0
	WM_APP                 = 0x8000
	MA_NOACTIVATE          = 3
	SC_MINIMIZE            = 0xF020
	PBT_APMRESUMEAUTOMATIC = 0x0012
	PBT_APMRESUMESUSPEND   = 0x0007
	WTS_SESSION_UNLOCK     = 0x8
	WTS_SESSION_LOGON      = 0x5
	WTS_CONSOLE_CONNECT    = 0x1
	WTS_REMOTE_CONNECT     = 0x3

	WH_KEYBOARD_LL = 13

	WS_OVERLAPPED            = 0x00000000
	WS_POPUP                 = 0x80000000
	WS_EX_TOPMOST            = 0x00000008
	WS_EX_TRANSPARENT        = 0x00000020
	WS_EX_TOOLWINDOW         = 0x00000080
	WS_EX_LAYERED            = 0x00080000
	WS_EX_NOACTIVATE         = 0x08000000
	SW_HIDE                  = 0
	SW_SHOWNOACTIVATE        = 4
	SW_SHOWNA                = 8
	SWP_NOACTIVATE           = 0x0010
	SWP_SHOWWINDOW           = 0x0040
	HWND_TOPMOST             = ^uintptr(0) // (HWND)-1
	LWA_ALPHA                = 0x2
	GWLP_WNDPROC             = -4
	IDC_ARROW                = 32512
	MONITOR_DEFAULTTONEAREST = 2
	MONITOR_DEFAULTTOPRIMARY = 1
	MONITORINFOF_PRIMARY     = 1

	MF_STRING       = 0x0000
	MF_GRAYED       = 0x0001
	MF_CHECKED      = 0x0008
	MF_POPUP        = 0x0010
	MF_SEPARATOR    = 0x0800
	TPM_RIGHTBUTTON = 0x0002
	TPM_RETURNCMD   = 0x0100
	TPM_BOTTOMALIGN = 0x0020

	NIM_ADD     = 0
	NIM_MODIFY  = 1
	NIM_DELETE  = 2
	NIF_MESSAGE = 0x1
	NIF_ICON    = 0x2
	NIF_TIP     = 0x4
	NIF_INFO    = 0x10
	NIIF_INFO   = 0x1

	INPUT_KEYBOARD        = 1
	KEYEVENTF_EXTENDEDKEY = 0x1
	KEYEVENTF_KEYUP       = 0x2
	KEYEVENTF_UNICODE     = 0x4

	CF_UNICODETEXT = 13
	GMEM_MOVEABLE  = 0x2

	SM_CXSMICON = 49
	SM_CYSMICON = 50

	DT_CENTER         = 0x1
	DT_VCENTER        = 0x4
	DT_SINGLELINE     = 0x20
	DT_END_ELLIPSIS   = 0x8000
	DT_NOPREFIX       = 0x800
	DT_LEFT           = 0x0
	TRANSPARENT       = 1
	SRCCOPY           = 0x00CC0020
	PS_SOLID          = 0
	PS_NULL           = 5
	FW_NORMAL         = 400
	FW_SEMIBOLD       = 600
	CLEARTYPE_QUALITY = 5
	MDT_EFFECTIVE_DPI = 0
)

// POINT is a Win32 POINT.
type POINT struct{ X, Y int32 }

// RECT is a Win32 RECT.
type RECT struct{ Left, Top, Right, Bottom int32 }

// MSG is a Win32 MSG.
type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
	Private uint32
}

// KBDLLHOOKSTRUCT is passed to low-level keyboard hooks.
type KBDLLHOOKSTRUCT struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

// PAINTSTRUCT is a Win32 PAINTSTRUCT.
type PAINTSTRUCT struct {
	Hdc         uintptr
	Erase       int32
	RcPaint     RECT
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}

// MONITORINFO is a Win32 MONITORINFO.
type MONITORINFO struct {
	Size    uint32
	Monitor RECT
	Work    RECT
	Flags   uint32
}

// NOTIFYICONDATAW is the Shell_NotifyIcon structure (Vista+ layout).
type NOTIFYICONDATAW struct {
	Size            uint32
	Wnd             uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GUIDItem        windows.GUID
	BalloonIcon     uintptr
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

// keyboardInput is INPUT with the KEYBDINPUT union member, 64-bit layout.
type keyboardInput struct {
	Type      uint32
	_         uint32
	Vk        uint16
	Scan      uint16
	Flags     uint32
	Time      uint32
	_         uint32
	ExtraInfo uintptr
	_         [8]byte
}

// Compile-time check: sizeof(INPUT) is 40 on 64-bit Windows.
var _ = [1]struct{}{}[unsafe.Sizeof(keyboardInput{})-40]

// UTF16 converts a Go string to a NUL-terminated UTF-16 pointer.
func UTF16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// UTF16Into copies s into a fixed-size buffer, truncating and NUL-terminating.
func UTF16Into(dst []uint16, s string) {
	u := syscall.StringToUTF16(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

// ModuleHandle returns the current module handle.
func ModuleHandle() uintptr {
	h, _, _ := pGetModuleHandleW.Call(0)
	return h
}

// GetKeyState wraps user32!GetKeyState.
func GetKeyState(vk int) int16 {
	r, _, _ := pGetKeyState.Call(uintptr(vk))
	return int16(r)
}

// SetWindowsHookEx installs a hook.
func SetWindowsHookEx(id int, proc uintptr) (uintptr, error) {
	h, _, err := pSetWindowsHookExW.Call(uintptr(id), proc, ModuleHandle(), 0)
	if h == 0 {
		return 0, err
	}
	return h, nil
}

// CallNextHookEx forwards a hook event.
func CallNextHookEx(code, wp, lp uintptr) uintptr {
	r, _, _ := pCallNextHookEx.Call(0, code, wp, lp)
	return r
}

// UnhookWindowsHookEx removes a hook.
func UnhookWindowsHookEx(h uintptr) {
	if h != 0 {
		pUnhookWindowsHookEx.Call(h)
	}
}

// RegisterHotKey registers a global hotkey delivered to hwnd.
func RegisterHotKey(hwnd uintptr, id int, mods uint32, vk uint16) error {
	r, _, err := pRegisterHotKey.Call(hwnd, uintptr(id), uintptr(mods), uintptr(vk))
	if r == 0 {
		return err
	}
	return nil
}

// UnregisterHotKey releases a hotkey.
func UnregisterHotKey(hwnd uintptr, id int) {
	pUnregisterHotKey.Call(hwnd, uintptr(id))
}

// PostMessage posts a message to a window.
func PostMessage(hwnd uintptr, msg uint32, wp, lp uintptr) bool {
	r, _, _ := pPostMessageW.Call(hwnd, uintptr(msg), wp, lp)
	return r != 0
}

// DefWindowProc wraps DefWindowProcW.
func DefWindowProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
	return r
}

// RegisterWindowMessage wraps RegisterWindowMessageW.
func RegisterWindowMessage(name string) uint32 {
	r, _, _ := pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(UTF16(name))))
	return uint32(r)
}

// ShowWindow wraps ShowWindow.
func ShowWindow(hwnd uintptr, cmd int) { pShowWindow.Call(hwnd, uintptr(cmd)) }

// IsWindowVisible wraps IsWindowVisible.
func IsWindowVisible(hwnd uintptr) bool {
	r, _, _ := pIsWindowVisible.Call(hwnd)
	return r != 0
}

// SetWindowPos wraps SetWindowPos.
func SetWindowPos(hwnd, after uintptr, x, y, w, h int32, flags uint32) {
	pSetWindowPos.Call(hwnd, after, uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(flags))
}

// InvalidateRect requests a repaint of the whole window.
func InvalidateRect(hwnd uintptr) { pInvalidateRect.Call(hwnd, 0, 0) }

// SetTimer / KillTimer.
func SetTimer(hwnd uintptr, id uintptr, ms uint32) { pSetTimer.Call(hwnd, id, uintptr(ms), 0) }
func KillTimer(hwnd uintptr, id uintptr)           { pKillTimer.Call(hwnd, id) }

// SetLayeredAlpha sets a layered window's constant alpha.
func SetLayeredAlpha(hwnd uintptr, alpha byte) {
	pSetLayeredWindowAttrs.Call(hwnd, 0, uintptr(alpha), LWA_ALPHA)
}

// SetWindowRoundRegion clips the window to a rounded rectangle.
func SetWindowRoundRegion(hwnd uintptr, w, h, radius int32) {
	rgn, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(radius), uintptr(radius))
	pSetWindowRgn.Call(hwnd, rgn, 1) // the system owns rgn afterwards
}

// CursorPos returns the cursor position in screen coordinates.
func CursorPos() POINT {
	var p POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

// MonitorFromPoint returns the monitor containing pt.
func MonitorFromPoint(pt POINT, flags uint32) uintptr {
	packed := uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32
	r, _, _ := pMonitorFromPoint.Call(uintptr(packed), uintptr(flags))
	return r
}

// MonitorInfo returns monitor bounds.
func MonitorInfo(hmon uintptr) (MONITORINFO, bool) {
	mi := MONITORINFO{Size: uint32(unsafe.Sizeof(MONITORINFO{}))}
	r, _, _ := pGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi)))
	return mi, r != 0
}

// Monitor describes one display.
type Monitor struct {
	Handle  uintptr
	Bounds  RECT
	Work    RECT
	Primary bool
	DPI     uint32
}

var enumMonitorsCB = syscall.NewCallback(func(hmon, hdc, rect, data uintptr) uintptr {
	list := (*[]Monitor)(unsafe.Pointer(data))
	if mi, ok := MonitorInfo(hmon); ok {
		*list = append(*list, Monitor{Handle: hmon, Bounds: mi.Monitor, Work: mi.Work,
			Primary: mi.Flags&MONITORINFOF_PRIMARY != 0, DPI: MonitorDPI(hmon)})
	}
	return 1
})

// Monitors enumerates displays in system order.
func Monitors() []Monitor {
	var list []Monitor
	pEnumDisplayMonitors.Call(0, 0, enumMonitorsCB, uintptr(unsafe.Pointer(&list)))
	return list
}

// MonitorDPI returns the effective DPI of a monitor (96 if unknown).
func MonitorDPI(hmon uintptr) uint32 {
	if pGetDpiForMonitor.Find() != nil {
		return 96
	}
	var x, y uint32
	r, _, _ := pGetDpiForMonitor.Call(hmon, MDT_EFFECTIVE_DPI, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)))
	if r != 0 || x == 0 {
		return 96
	}
	return x
}

// SendKeyboardInputs sends key events atomically, tagged with marker in
// dwExtraInfo so NumDeck's own hook ignores them.
func SendKeyboardInputs(events []KeyEvent, marker uintptr) error {
	if len(events) == 0 {
		return nil
	}
	in := make([]keyboardInput, len(events))
	for i, e := range events {
		in[i] = keyboardInput{Type: INPUT_KEYBOARD, Vk: e.VK, Scan: e.Scan, Flags: e.Flags, ExtraInfo: marker}
	}
	n, _, err := pSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
	if int(n) != len(in) {
		return err
	}
	return nil
}

// KeyEvent is one synthesized key transition.
type KeyEvent struct {
	VK    uint16
	Scan  uint16
	Flags uint32
}

// MapVirtualKey maps a VK to a scan code (MAPVK_VK_TO_VSC).
func MapVirtualKey(vk uint16) uint16 {
	r, _, _ := pMapVirtualKeyW.Call(uintptr(vk), 0)
	return uint16(r)
}

// SetClipboardText places Unicode text on the clipboard.
func SetClipboardText(owner uintptr, text string) error {
	u := syscall.StringToUTF16(text)
	var err error
	for i := 0; i < 10; i++ { // another app may hold the clipboard briefly
		r, _, e := pOpenClipboard.Call(owner)
		if r != 0 {
			err = nil
			break
		}
		err = e
		windows.SleepEx(20, false)
	}
	if err != nil {
		return err
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	size := uintptr(len(u) * 2)
	h, _, e := pGlobalAlloc.Call(GMEM_MOVEABLE, size)
	if h == 0 {
		return e
	}
	p, _, e := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return e
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	pGlobalUnlock.Call(h)
	if r, _, e := pSetClipboardData.Call(CF_UNICODETEXT, h); r == 0 {
		pGlobalFree.Call(h)
		return e
	}
	return nil
}

// LockWorkStation locks the session.
func LockWorkStation() error {
	r, _, err := pLockWorkStation.Call()
	if r == 0 {
		return err
	}
	return nil
}

// SetForegroundWindow wraps SetForegroundWindow.
func SetForegroundWindow(hwnd uintptr) { pSetForegroundWindow.Call(hwnd) }

// RegisterSessionNotification subscribes hwnd to WM_WTSSESSION_CHANGE.
func RegisterSessionNotification(hwnd uintptr) {
	if pWTSRegisterSessionNotification.Find() == nil {
		pWTSRegisterSessionNotification.Call(hwnd, 0)
	}
}

// UnregisterSessionNotification undoes RegisterSessionNotification.
func UnregisterSessionNotification(hwnd uintptr) {
	if pWTSUnRegisterSessionNotification.Find() == nil {
		pWTSUnRegisterSessionNotification.Call(hwnd)
	}
}

// GetSystemMetrics wraps GetSystemMetrics.
func GetSystemMetrics(i int) int32 {
	r, _, _ := pGetSystemMetrics.Call(uintptr(i))
	return int32(r)
}
