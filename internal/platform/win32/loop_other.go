//go:build !windows && !darwin

package win32

import "errors"

// ErrStopped is returned on unsupported platforms.
var ErrStopped = errors.New("native loop is only available on Windows")

// Loop is a no-op stand-in so cross-platform packages compile (and their
// logic can be unit tested) on macOS and Linux.
type Loop struct{}

// NewLoop returns a stub loop.
func NewLoop() *Loop { return &Loop{} }

// Start always fails off Windows.
func (l *Loop) Start() error { return ErrStopped }

// Stop is a no-op.
func (l *Loop) Stop() {}

// Post fails off Windows.
func (l *Loop) Post(fn func()) error { return ErrStopped }

// Invoke fails off Windows.
func (l *Loop) Invoke(fn func()) error { return ErrStopped }

// HostWindow returns 0.
func (l *Loop) HostWindow() uintptr { return 0 }
