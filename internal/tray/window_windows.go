//go:build windows

package tray

import (
	"sync"
	"syscall"

	"golang.org/x/sys/windows"

	"numdeck/internal/platform/win32"
)

var (
	findWindowW = windows.NewLazySystemDLL("user32.dll").NewProc("FindWindowW")

	minMu     sync.Mutex
	minPrev   = map[uintptr]uintptr{}
	minHide   func() bool
	minAction func()
	minState  func(visible bool)

	minProc = syscall.NewCallback(func(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
		minMu.Lock()
		prev := minPrev[hwnd]
		hide, act, st := minHide, minAction, minState
		minMu.Unlock()
		if msg == wmSize && st != nil {
			switch wp {
			case sizeMinimized:
				go st(false)
			case sizeRestored, sizeMaximized:
				go st(true)
			}
		}
		if msg == win32.WM_SYSCOMMAND && wp&0xFFF0 == win32.SC_MINIMIZE && hide != nil && hide() {
			if act != nil {
				go act()
			}
			return 0
		}
		return win32.CallWindowProc(prev, hwnd, msg, wp, lp)
	})
)

const (
	wmSize        = 0x0005
	sizeRestored  = 0
	sizeMinimized = 1
	sizeMaximized = 2
)

// HookMinimizeToTray subclasses the main window (found by its Wails
// WindowClassName) so that minimizing calls onMinimize (which hides the
// window) whenever enabled() is true, and onState reports the window being
// minimised (false) or restored (true) on the taskbar. It returns false if
// the window is not found yet.
func HookMinimizeToTray(className string, enabled func() bool, onMinimize func(), onState func(visible bool)) bool {
	h, _, _ := findWindowW.Call(uintptr(unsafePtr(win32.UTF16(className))), 0)
	if h == 0 {
		return false
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(h), &pid); err != nil || pid != windows.GetCurrentProcessId() {
		return false
	}
	minMu.Lock()
	defer minMu.Unlock()
	minHide, minAction, minState = enabled, onMinimize, onState
	if _, done := minPrev[h]; done {
		return true
	}
	minPrev[h] = win32.SubclassWindow(h, minProc)
	return true
}
