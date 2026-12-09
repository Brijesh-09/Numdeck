// Package keyboard implements NumDeck's global numeric keypad interception.
//
// The Engine holds all decision logic and is OS-independent so it can be unit
// tested. hook_windows.go feeds it events from a WH_KEYBOARD_LL hook running on
// a dedicated OS thread.
package keyboard

import (
	"sync/atomic"
	"time"

	"numdeck/internal/platform"
)

// KBDLLHOOKSTRUCT flags.
const (
	FlagExtended = 0x01
	FlagInjected = 0x10
	FlagUp       = 0x80
)

// InjectedMarker is placed in dwExtraInfo of every input NumDeck synthesizes
// with SendInput, so the hook can recognise and ignore its own events.
const InjectedMarker uintptr = 0x4E554D44 // "NUMD"

// RawEvent is the subset of KBDLLHOOKSTRUCT the engine needs.
type RawEvent struct {
	VK    uint32
	Scan  uint32
	Flags uint32
	Down  bool
	Extra uintptr
}

// Activation modes.
const (
	ModeNumLock = "numlock"
	ModeHotkey  = "hotkey"
)

// State is the externally controlled part of the engine, swapped atomically
// so the hook callback never takes a lock.
type State struct {
	Enabled       bool
	Mode          string
	Assigned      [10]bool // index 1..9
	PreventRepeat bool
	BypassUntil   time.Time
}

// numpadScan maps the set-1 scan codes of keypad digits to key numbers. The
// keypad sends these scan codes without the extended flag; the dedicated
// navigation keys send the same codes *with* the extended flag, and the
// number row uses 0x02-0x0A, so this identifies the physical keypad
// independently of Num Lock and of the virtual-key translation.
var numpadScan = map[uint32]int{
	0x47: 7, 0x48: 8, 0x49: 9,
	0x4B: 4, 0x4C: 5, 0x4D: 6,
	0x4F: 1, 0x50: 2, 0x51: 3,
}

// numpadVK lists virtual keys the keypad can produce for digit keys 1-9 in
// either Num Lock state.
func numpadVK(vk uint32) bool {
	if vk >= platform.VKNumpad0+1 && vk <= platform.VKNumpad9 {
		return true
	}
	switch vk {
	case platform.VKEnd, platform.VKDown, platform.VKNext, platform.VKLeft, platform.VKClear,
		platform.VKRight, platform.VKHome, platform.VKUp, platform.VKPrior:
		return true
	}
	return false
}

// KeypadKey returns the keypad digit (1-9) for an event, or 0.
func KeypadKey(ev RawEvent) int {
	if ev.Flags&FlagExtended != 0 || !numpadVK(ev.VK) {
		return 0
	}
	return numpadScan[ev.Scan]
}

// Signals are produced by the engine for the rest of the app. Sends are
// non-blocking; consumers must keep up or events are dropped and counted.
type Signals struct {
	Fire    chan int  // keypad key that should run its action
	NumLock chan bool // new Num Lock state
	Dropped atomic.Uint64
}

// NewSignals creates bounded channels.
func NewSignals(queue int) *Signals {
	return &Signals{Fire: make(chan int, queue), NumLock: make(chan bool, 8)}
}

// Engine decides, per keyboard event, whether to suppress it and whether to
// fire an action. Decide must only be called from the hook thread; the
// fields below marked "hook thread" are not synchronised.
type Engine struct {
	state   atomic.Pointer[State]
	numLock atomic.Bool
	sig     *Signals
	now     func() time.Time

	// hook thread only
	suppressedDown [10]bool // key-down was swallowed; swallow the matching key-up too
	nativeDown     [10]bool
	numLockHeld    bool
	mods           struct{ shift, ctrl, alt, win bool }

	// keypadSetsNumLock: a keypad digit's virtual key reveals the real Num
	// Lock state (Windows). Off on macOS, where the keypad always sends
	// digits and NumDeck keeps its own Num Lock state toggled by Clear.
	keypadSetsNumLock bool
}

// NewEngine creates an engine in a disabled state.
func NewEngine(sig *Signals) *Engine {
	e := &Engine{sig: sig, now: time.Now, keypadSetsNumLock: true}
	e.state.Store(&State{Mode: ModeNumLock, PreventRepeat: true})
	return e
}

// UseSoftNumLock makes Num Lock purely NumDeck's own state, toggled by Num
// Lock (Clear) presses and never inferred from keypad keys. Call before the
// hook starts.
func (e *Engine) UseSoftNumLock() { e.keypadSetsNumLock = false }

// SetState atomically replaces the controllable state.
func (e *Engine) SetState(s State) { e.state.Store(&s) }

// State returns a copy of the current state.
func (e *Engine) State() State { return *e.state.Load() }

// Update applies fn to a copy of the state and stores it. Callers from
// multiple goroutines must serialise Update themselves.
func (e *Engine) Update(fn func(*State)) {
	s := *e.state.Load()
	fn(&s)
	e.state.Store(&s)
}

// NumLock reports the cached Num Lock state.
func (e *Engine) NumLock() bool { return e.numLock.Load() }

// SetNumLock records the Num Lock state (from GetKeyState) and signals changes.
func (e *Engine) SetNumLock(on bool) {
	if e.numLock.Swap(on) != on {
		select {
		case e.sig.NumLock <- on:
		default:
		}
	}
}

// Active reports whether shortcut mode is currently in effect.
func (e *Engine) Active() bool {
	s := e.state.Load()
	return e.activeFor(s)
}

func (e *Engine) activeFor(s *State) bool {
	if !s.Enabled {
		return false
	}
	if !s.BypassUntil.IsZero() && e.now().Before(s.BypassUntil) {
		return false
	}
	if s.Mode == ModeHotkey {
		return true
	}
	return e.numLock.Load()
}

// ResetKeys forgets held-key and modifier tracking. Call it when the hook is
// reinstalled, the session is unlocked or the system resumes, so a key-up
// lost while the hook was away cannot leave a key "stuck".
func (e *Engine) ResetKeys() {
	e.suppressedDown = [10]bool{}
	e.nativeDown = [10]bool{}
	e.numLockHeld = false
	e.mods = struct{ shift, ctrl, alt, win bool }{}
}

func (e *Engine) trackModifier(ev RawEvent) {
	switch ev.VK {
	case platform.VKShift, platform.VKLShift, platform.VKRShift:
		// The keyboard driver wraps Shift+keypad in "fake" Shift up/down
		// events with the extended flag (E0 2A / E0 AA). Ignore those so
		// the physical Shift state stays correct.
		if ev.Flags&FlagExtended == 0 {
			e.mods.shift = ev.Down
		}
	case platform.VKControl, platform.VKLControl, platform.VKRControl:
		e.mods.ctrl = ev.Down
	case platform.VKMenu, platform.VKLMenu, platform.VKRMenu:
		e.mods.alt = ev.Down
	case platform.VKLWin, platform.VKRWin:
		e.mods.win = ev.Down
	}
}

// Decide returns true if the event must be swallowed. It never blocks.
func (e *Engine) Decide(ev RawEvent) (suppress bool) {
	// Our own synthesized input: never intercept, never track.
	if ev.Extra == InjectedMarker {
		return false
	}
	if ev.VK == platform.VKNumLock {
		if ev.Down {
			// Toggle on the down edge of a press, not on auto-repeat.
			if !e.numLockHeld {
				e.numLockHeld = true
				e.SetNumLock(!e.numLock.Load())
			}
		} else {
			e.numLockHeld = false
		}
		return false
	}
	e.trackModifier(ev)

	key := KeypadKey(ev)
	if key == 0 {
		return false
	}
	// Without Shift, the keypad's virtual key tells us the real Num Lock
	// state (VK_NUMPADn when on, navigation keys when off). This corrects the
	// cache if a toggle happened while the hook could not see it, e.g. while
	// an elevated window had focus.
	if ev.Down && !e.mods.shift && e.keypadSetsNumLock {
		e.SetNumLock(ev.VK >= platform.VKNumpad0 && ev.VK <= platform.VKNumpad9)
	}

	if !ev.Down {
		if e.suppressedDown[key] {
			e.suppressedDown[key] = false
			return true
		}
		e.nativeDown[key] = false
		return false
	}

	s := e.state.Load()
	// Auto-repeat of a key we already swallowed.
	if e.suppressedDown[key] {
		if !s.PreventRepeat && e.activeFor(s) {
			e.fire(key)
		}
		return true
	}
	// Auto-repeat of a key that went to the application: keep it native so
	// down/up pairs stay matched even if shortcut mode switched on meanwhile.
	if e.nativeDown[key] {
		return false
	}
	if !e.activeFor(s) || !s.Assigned[key] || e.mods.ctrl || e.mods.alt || e.mods.win || e.mods.shift {
		e.nativeDown[key] = true
		return false
	}
	e.suppressedDown[key] = true
	e.fire(key)
	return true
}

func (e *Engine) fire(key int) {
	select {
	case e.sig.Fire <- key:
	default:
		e.sig.Dropped.Add(1)
	}
}
