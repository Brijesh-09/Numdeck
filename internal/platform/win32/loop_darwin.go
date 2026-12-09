//go:build darwin

package win32

import "sync"

// ErrStopped is returned after Stop.
var ErrStopped = errLoop("native loop stopped")

type errLoop string

func (e errLoop) Error() string { return string(e) }

// Loop on macOS has no thread of its own: AppKit work is dispatched to the
// main queue by the macos package, and the event tap runs its own thread.
// It keeps the Windows API shape so services share their wiring in app.go.
type Loop struct {
	mu      sync.Mutex
	stopped bool
	onExit  []func()
}

// NewLoop returns a loop.
func NewLoop() *Loop { return &Loop{} }

// Start always succeeds.
func (l *Loop) Start() error { return nil }

// OnExit registers cleanup run by Stop.
func (l *Loop) OnExit(fn func()) {
	l.mu.Lock()
	l.onExit = append(l.onExit, fn)
	l.mu.Unlock()
}

// Stop runs exit handlers once.
func (l *Loop) Stop() {
	l.mu.Lock()
	if l.stopped {
		l.mu.Unlock()
		return
	}
	l.stopped = true
	fns := l.onExit
	l.mu.Unlock()
	for i := len(fns) - 1; i >= 0; i-- {
		fns[i]()
	}
}

// Post runs fn on a new goroutine.
func (l *Loop) Post(fn func()) error {
	go fn()
	return nil
}

// Invoke runs fn synchronously.
func (l *Loop) Invoke(fn func()) error {
	fn()
	return nil
}

// HostWindow returns 0 (no host window on macOS).
func (l *Loop) HostWindow() uintptr { return 0 }
