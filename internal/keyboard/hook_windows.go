//go:build windows

package keyboard

import (
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"numdeck/internal/platform"
	"numdeck/internal/platform/win32"
)

// Hook owns the WH_KEYBOARD_LL hook. It lives on the native loop thread:
// Windows calls a low-level hook on the thread that installed it, and only
// while that thread pumps messages.
type Hook struct {
	loop    *win32.Loop
	eng     *Engine
	log     *slog.Logger
	handle  uintptr // loop thread only
	once    sync.Once
	resumed func()
}

var current atomic.Pointer[Hook]

// The callback is allocated once for the process lifetime (NewCallback slots
// cannot be released). It must stay fast: Windows silently removes hooks that
// exceed LowLevelHooksTimeout. It only reads atomics, updates hook-thread-local
// state and does non-blocking channel sends.
var llProc = syscall.NewCallback(func(code, wp, lp uintptr) uintptr {
	if int32(code) == 0 {
		if h := current.Load(); h != nil {
			kb := (*win32.KBDLLHOOKSTRUCT)(unsafe.Pointer(lp))
			down := wp == win32.WM_KEYDOWN || wp == win32.WM_SYSKEYDOWN
			ev := RawEvent{VK: kb.VkCode, Scan: kb.ScanCode, Flags: kb.Flags, Down: down, Extra: kb.DwExtraInfo}
			if ev.VK == platform.VKNumLock && !down && ev.Extra != InjectedMarker {
				// Confirm the toggle with the OS once the key is released.
				_ = h.loop.Post(h.syncNumLock)
			}
			if h.eng.Decide(ev) {
				return 1
			}
		}
	}
	return win32.CallNextHookEx(code, wp, lp)
})

// NewHook prepares a hook bound to the native loop.
func NewHook(loop *win32.Loop, eng *Engine, log *slog.Logger) *Hook {
	return &Hook{loop: loop, eng: eng, log: log}
}

// OnResume registers a callback run after the hook is reinstalled following
// session unlock or system resume.
func (h *Hook) OnResume(fn func()) { h.resumed = fn }

// Install sets the hook (idempotent) and subscribes to session/power changes.
func (h *Hook) Install() error {
	var err error
	ierr := h.loop.Invoke(func() {
		h.once.Do(func() {
			h.loop.Handle(win32.WM_WTSSESSION_CHANGE, func(wp, lp uintptr) {
				switch wp {
				case win32.WTS_SESSION_UNLOCK, win32.WTS_SESSION_LOGON, win32.WTS_CONSOLE_CONNECT, win32.WTS_REMOTE_CONNECT:
					h.reinstall("session " + fmt.Sprint(wp))
				}
			})
			h.loop.Handle(win32.WM_POWERBROADCAST, func(wp, lp uintptr) {
				if wp == win32.PBT_APMRESUMEAUTOMATIC || wp == win32.PBT_APMRESUMESUSPEND {
					h.reinstall("resume")
				}
			})
			h.loop.OnExit(h.uninstallOnThread)
		})
		err = h.installOnThread()
	})
	if ierr != nil {
		return ierr
	}
	return err
}

func (h *Hook) installOnThread() error {
	if h.handle != 0 {
		return nil
	}
	current.Store(h)
	hh, err := win32.SetWindowsHookEx(win32.WH_KEYBOARD_LL, llProc)
	if err != nil {
		current.Store(nil)
		return fmt.Errorf("SetWindowsHookEx: %w", err)
	}
	h.handle = hh
	h.eng.ResetKeys()
	h.syncNumLock()
	h.log.Info("keyboard hook installed")
	return nil
}

func (h *Hook) uninstallOnThread() {
	if h.handle != 0 {
		win32.UnhookWindowsHookEx(h.handle)
		h.handle = 0
		h.log.Info("keyboard hook removed")
	}
	current.Store(nil)
	h.eng.ResetKeys()
}

// reinstall re-creates the hook. Windows may silently drop a low-level hook
// (timeouts, secure desktop transitions); doing this on unlock/resume keeps
// NumDeck working and clears any key state lost while the hook was away.
func (h *Hook) reinstall(reason string) {
	h.log.Info("reinstalling keyboard hook", "reason", reason)
	h.uninstallOnThread()
	if err := h.installOnThread(); err != nil {
		h.log.Error("hook reinstall failed", "err", err)
		return
	}
	if h.resumed != nil {
		go h.resumed()
	}
}

func (h *Hook) syncNumLock() {
	h.eng.SetNumLock(win32.GetKeyState(platform.VKNumLock)&1 != 0)
}

// Reinstall re-creates the hook on the loop thread. NumDeck calls it when
// shortcuts are switched on, as a user-reachable recovery if Windows dropped
// the hook silently.
func (h *Hook) Reinstall(reason string) {
	_ = h.loop.Post(func() { h.reinstall(reason) })
}

// Uninstall removes the hook, restoring native keyboard behaviour.
func (h *Hook) Uninstall() {
	_ = h.loop.Invoke(h.uninstallOnThread)
}

// Installed reports whether the hook is active.
func (h *Hook) Installed() bool { return current.Load() == h }
