//go:build windows

package win32

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// WndProc handles messages for one window. Return handled=false to fall back
// to DefWindowProc.
type WndProc func(hwnd uintptr, msg uint32, wp, lp uintptr) (result uintptr, handled bool)

var (
	procsMu sync.RWMutex
	procs   = map[uintptr]WndProc{}
	pending WndProc // proc for the window currently being created (loop thread only)

	// One callback for every NumDeck window. syscall.NewCallback slots are
	// never freed, so it is created exactly once.
	globalWndProc = syscall.NewCallback(func(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
		procsMu.RLock()
		p := procs[hwnd]
		procsMu.RUnlock()
		if p == nil && pending != nil {
			p = pending
		}
		if p != nil {
			if r, ok := p(hwnd, msg, wp, lp); ok {
				return r
			}
		}
		return DefWindowProc(hwnd, msg, wp, lp)
	})

	classesMu sync.Mutex
	classes   = map[string]bool{}
)

func registerClass(name string) error {
	classesMu.Lock()
	defer classesMu.Unlock()
	if classes[name] {
		return nil
	}
	cursor, _, _ := pLoadCursorW.Call(0, IDC_ARROW)
	wc := wndClassExW{
		Size:      uint32(unsafe.Sizeof(wndClassExW{})),
		WndProc:   globalWndProc,
		Instance:  ModuleHandle(),
		Cursor:    cursor,
		ClassName: UTF16(name),
	}
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx %s: %w", name, err)
	}
	classes[name] = true
	return nil
}

// CreateWindow creates a window whose messages go to proc. Must be called on
// the loop thread.
func CreateWindow(class, title string, exStyle, style uint32, x, y, w, h int32, proc WndProc) (uintptr, error) {
	if err := registerClass(class); err != nil {
		return 0, err
	}
	pending = proc
	hwnd, _, err := pCreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(UTF16(class))),
		uintptr(unsafe.Pointer(UTF16(title))), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		0, 0, ModuleHandle(), 0)
	pending = nil
	if hwnd == 0 {
		return 0, fmt.Errorf("CreateWindowEx %s: %w", class, err)
	}
	procsMu.Lock()
	procs[hwnd] = proc
	procsMu.Unlock()
	return hwnd, nil
}

// DestroyWindow destroys a window created with CreateWindow.
func DestroyWindow(hwnd uintptr) {
	pDestroyWindow.Call(hwnd)
	procsMu.Lock()
	delete(procs, hwnd)
	procsMu.Unlock()
}

const wmInvoke = WM_APP + 1

// Loop is a dedicated, OS-locked thread running a Win32 message loop with a
// hidden host window. Hooks, hotkeys, the tray icon and the overlay all live
// on it, because Windows delivers their messages to the creating thread.
type Loop struct {
	tid  uint32
	hwnd uintptr

	mu       sync.Mutex
	queue    []func()
	handlers map[uint32][]func(wp, lp uintptr)
	onExit   []func()
	done     chan struct{}
	started  bool
	stopped  bool
}

// NewLoop creates an unstarted loop.
func NewLoop() *Loop {
	return &Loop{handlers: map[uint32][]func(wp, lp uintptr){}, done: make(chan struct{})}
}

// HostWindow is the hidden window that receives hotkeys, tray callbacks,
// session and power notifications.
func (l *Loop) HostWindow() uintptr { return l.hwnd }

// Start launches the thread and waits for the host window.
func (l *Loop) Start() error {
	ready := make(chan error, 1)
	go l.run(ready)
	return <-ready
}

func (l *Loop) run(ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(l.done)

	l.tid = windows.GetCurrentThreadId()
	hwnd, err := CreateWindow("NumDeckHost", "NumDeck Host", 0, WS_OVERLAPPED, 0, 0, 0, 0, l.hostProc)
	if err != nil {
		ready <- err
		return
	}
	l.hwnd = hwnd
	l.mu.Lock()
	l.started = true
	l.mu.Unlock()
	RegisterSessionNotification(hwnd)
	ready <- nil

	var msg MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	l.mu.Lock()
	exit := l.onExit
	l.mu.Unlock()
	for i := len(exit) - 1; i >= 0; i-- {
		exit[i]()
	}
	UnregisterSessionNotification(hwnd)
	DestroyWindow(hwnd)
}

func (l *Loop) hostProc(hwnd uintptr, msg uint32, wp, lp uintptr) (uintptr, bool) {
	if msg == wmInvoke {
		l.drain()
		return 0, true
	}
	l.mu.Lock()
	hs := l.handlers[msg]
	l.mu.Unlock()
	if len(hs) == 0 {
		return 0, false
	}
	for _, h := range hs {
		h(wp, lp)
	}
	if msg == WM_POWERBROADCAST {
		return 1, true
	}
	return 0, true
}

func (l *Loop) drain() {
	l.mu.Lock()
	q := l.queue
	l.queue = nil
	l.mu.Unlock()
	for _, fn := range q {
		fn()
	}
}

// Handle registers fn for a host-window message. fn runs on the loop thread.
func (l *Loop) Handle(msg uint32, fn func(wp, lp uintptr)) {
	l.mu.Lock()
	l.handlers[msg] = append(l.handlers[msg], fn)
	l.mu.Unlock()
}

// OnExit registers cleanup that runs on the loop thread when it stops.
func (l *Loop) OnExit(fn func()) {
	l.mu.Lock()
	l.onExit = append(l.onExit, fn)
	l.mu.Unlock()
}

// ErrStopped is returned when the loop is not running.
var ErrStopped = errors.New("native loop is not running")

// Post runs fn on the loop thread without waiting.
func (l *Loop) Post(fn func()) error {
	l.mu.Lock()
	if !l.started || l.stopped {
		l.mu.Unlock()
		return ErrStopped
	}
	l.queue = append(l.queue, fn)
	l.mu.Unlock()
	if !PostMessage(l.hwnd, wmInvoke, 0, 0) {
		return errors.New("PostMessage failed")
	}
	return nil
}

// Invoke runs fn on the loop thread and waits for it. Safe to call from the
// loop thread itself.
func (l *Loop) Invoke(fn func()) error {
	if windows.GetCurrentThreadId() == l.tid {
		fn()
		return nil
	}
	done := make(chan struct{})
	if err := l.Post(func() { defer close(done); fn() }); err != nil {
		return err
	}
	select {
	case <-done:
		return nil
	case <-l.done:
		return ErrStopped
	}
}

// OnLoopThread reports whether the caller is on the loop thread.
func (l *Loop) OnLoopThread() bool { return windows.GetCurrentThreadId() == l.tid }

// Stop ends the message loop, runs OnExit cleanups and waits.
func (l *Loop) Stop() {
	l.mu.Lock()
	if !l.started || l.stopped {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()
	_ = l.Post(func() {
		l.mu.Lock()
		l.stopped = true
		l.mu.Unlock()
		pPostQuitMessage.Call(0)
	})
	<-l.done
}
