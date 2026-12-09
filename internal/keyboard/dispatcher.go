package keyboard

import (
	"context"
)

// Dispatcher moves engine signals off the hook thread into ordinary
// goroutines. Handlers may block; the hook never waits for them because the
// engine's channel sends are non-blocking and bounded.
type Dispatcher struct {
	sig       *Signals
	OnKey     func(key int)
	OnNumLock func(on bool)
}

// NewDispatcher binds handlers to engine signals.
func NewDispatcher(sig *Signals, onKey func(int), onNumLock func(bool)) *Dispatcher {
	return &Dispatcher{sig: sig, OnKey: onKey, OnNumLock: onNumLock}
}

// Run consumes signals until ctx is cancelled.
func (d *Dispatcher) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case k := <-d.sig.Fire:
			if d.OnKey != nil {
				d.OnKey(k)
			}
		case on := <-d.sig.NumLock:
			if d.OnNumLock != nil {
				d.OnNumLock(on)
			}
		}
	}
}
