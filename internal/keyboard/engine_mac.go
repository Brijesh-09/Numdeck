package keyboard

import "numdeck/internal/platform"

// Quartz event flag masks (CGEventFlags).
const (
	macFlagShift   = 0x00020000
	macFlagControl = 0x00040000
	macFlagOption  = 0x00080000
	macFlagCommand = 0x00100000
)

// keypadScan is the inverse of numpadScan: the Windows scan code the engine
// expects for each keypad digit.
var keypadScan = [10]uint32{0, 0x4F, 0x50, 0x51, 0x4B, 0x4C, 0x4D, 0x47, 0x48, 0x49}

// SyncMacModifiers records the modifier state from a Quartz event's flags.
// Hook thread only.
func (e *Engine) SyncMacModifiers(flags uint64) {
	e.mods.shift = flags&macFlagShift != 0
	e.mods.ctrl = flags&macFlagControl != 0
	e.mods.alt = flags&macFlagOption != 0
	e.mods.win = flags&macFlagCommand != 0
}

// DecideMac is Decide for a macOS key event (key code from
// kCGKeyboardEventKeycode). The keypad's Clear key, which is where Num Lock
// sits and what a PC keyboard's Num Lock sends on a Mac, toggles NumDeck's
// soft Num Lock. Returns true to swallow the event. Hook thread only.
func (e *Engine) DecideMac(code uint16, down bool, flags uint64, injected bool) bool {
	if injected {
		return false
	}
	e.SyncMacModifiers(flags)
	if code == platform.MacKeypadClear {
		e.Decide(RawEvent{VK: platform.VKNumLock, Down: down})
		return false
	}
	d := platform.MacKeypadDigit(code)
	if d == 0 {
		return false
	}
	return e.Decide(RawEvent{VK: uint32(platform.VKNumpad0 + d), Scan: keypadScan[d], Down: down})
}
