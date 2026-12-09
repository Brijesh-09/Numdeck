package platform

import "strings"

// macOS virtual key codes (HIToolbox kVK_*). Chords are stored with Windows
// virtual-key codes on every OS; these tables translate them for Quartz
// events and Carbon hotkeys. Plain Go so the mapping is testable anywhere.

// Mac key codes NumDeck refers to directly.
const (
	MacKeypadClear = 0x47 // Clear on Apple keypads; Num Lock on PC keyboards
	MacCommand     = 0x37
	MacRCommand    = 0x36
	MacShift       = 0x38
	MacRShift      = 0x3C
	MacOption      = 0x3A
	MacROption     = 0x3D
	MacControl     = 0x3B
	MacRControl    = 0x3E
)

var vkToMac = map[uint16]uint16{
	'A': 0x00, 'S': 0x01, 'D': 0x02, 'F': 0x03, 'H': 0x04, 'G': 0x05, 'Z': 0x06, 'X': 0x07,
	'C': 0x08, 'V': 0x09, 'B': 0x0B, 'Q': 0x0C, 'W': 0x0D, 'E': 0x0E, 'R': 0x0F, 'Y': 0x10,
	'T': 0x11, 'O': 0x1F, 'U': 0x20, 'I': 0x22, 'P': 0x23, 'L': 0x25, 'J': 0x26, 'K': 0x28,
	'N': 0x2D, 'M': 0x2E,
	'1': 0x12, '2': 0x13, '3': 0x14, '4': 0x15, '5': 0x17, '6': 0x16, '7': 0x1A, '8': 0x1C,
	'9': 0x19, '0': 0x1D,
	0xBB: 0x18, 0xBD: 0x1B, 0xDD: 0x1E, 0xDB: 0x21, 0xDE: 0x27, 0xBA: 0x29, 0xDC: 0x2A,
	0xBC: 0x2B, 0xBF: 0x2C, 0xBE: 0x2F, 0xC0: 0x32,
	VKReturn: 0x24, VKTab: 0x30, VKSpace: 0x31, VKBack: 0x33, VKEscape: 0x35,
	VKDelete: 0x75, VKHome: 0x73, VKEnd: 0x77, VKPrior: 0x74, VKNext: 0x79,
	VKLeft: 0x7B, VKRight: 0x7C, VKDown: 0x7D, VKUp: 0x7E, VKInsert: 0x72, // Help sits where Insert is
	VKCapital: 0x39, VKClear: MacKeypadClear, VKNumLock: MacKeypadClear,
	VKNumpad0: 0x52, VKNumpad0 + 1: 0x53, VKNumpad0 + 2: 0x54, VKNumpad0 + 3: 0x55, VKNumpad0 + 4: 0x56,
	VKNumpad0 + 5: 0x57, VKNumpad0 + 6: 0x58, VKNumpad0 + 7: 0x59, VKNumpad0 + 8: 0x5B, VKNumpad0 + 9: 0x5C,
	0x6A: 0x43, 0x6B: 0x45, 0x6D: 0x4E, 0x6E: 0x41, 0x6F: 0x4B,
	VKF1: 0x7A, VKF1 + 1: 0x78, VKF1 + 2: 0x63, VKF1 + 3: 0x76, VKF1 + 4: 0x60, VKF1 + 5: 0x61,
	VKF1 + 6: 0x62, VKF1 + 7: 0x64, VKF1 + 8: 0x65, VKF1 + 9: 0x6D, VKF1 + 10: 0x67, VKF1 + 11: 0x6F,
	VKF1 + 12: 0x69, VKF1 + 13: 0x6B, VKF1 + 14: 0x71, VKF1 + 15: 0x6A, VKF1 + 16: 0x40, VKF1 + 17: 0x4F,
	VKF1 + 18: 0x50, VKF1 + 19: 0x5A,
	VKLWin: MacCommand, VKRWin: MacRCommand, VKControl: MacControl, VKLControl: MacControl,
	VKRControl: MacRControl, VKMenu: MacOption, VKLMenu: MacOption, VKRMenu: MacROption,
	VKShift: MacShift, VKLShift: MacShift, VKRShift: MacRShift,
}

// MacKeyCode returns the macOS key code for a Windows virtual key.
func MacKeyCode(vk uint16) (uint16, bool) {
	k, ok := vkToMac[vk]
	return k, ok
}

// macKeypad maps the Mac keypad's digit key codes to 1-9. The number row has
// different codes, so this identifies the physical keypad.
var macKeypad = map[uint16]int{0x53: 1, 0x54: 2, 0x55: 3, 0x56: 4, 0x57: 5, 0x58: 6, 0x59: 7, 0x5B: 8, 0x5C: 9}

// MacKeypadDigit returns 1-9 for a keypad digit key code, or 0.
func MacKeypadDigit(code uint16) int { return macKeypad[code] }

// Mac media keys (NX_KEYTYPE_*), sent as NSSystemDefined events.
const (
	NXSoundUp   = 0
	NXSoundDown = 1
	NXMute      = 7
	NXPlay      = 16
	NXNext      = 17
	NXPrevious  = 18
)

// MacMediaKey maps a Windows media virtual key to an NX key type.
func MacMediaKey(vk uint16) (int, bool) {
	switch vk {
	case VKMediaPlayPause:
		return NXPlay, true
	case VKMediaNext:
		return NXNext, true
	case VKMediaPrev:
		return NXPrevious, true
	case VKVolumeUp:
		return NXSoundUp, true
	case VKVolumeDown:
		return NXSoundDown, true
	case VKVolumeMute:
		return NXMute, true
	}
	return 0, false
}

// Carbon modifier masks used by RegisterEventHotKey.
const (
	CarbonCmd     = 1 << 8
	CarbonShift   = 1 << 9
	CarbonOption  = 1 << 11
	CarbonControl = 1 << 12
)

// CarbonModifiers converts a chord's modifiers to Carbon flags.
func (c Chord) CarbonModifiers() uint32 {
	var m uint32
	if c.Win {
		m |= CarbonCmd
	}
	if c.Shift {
		m |= CarbonShift
	}
	if c.Alt {
		m |= CarbonOption
	}
	if c.Ctrl {
		m |= CarbonControl
	}
	return m
}

var macKeySymbols = map[string]string{
	"Left": "←", "Right": "→", "Up": "↑", "Down": "↓", "Enter": "↩", "Esc": "⎋",
	"Tab": "⇥", "Backspace": "⌫", "Delete": "⌦", "Space": "Space",
}

// DisplayChord renders a stored chord for people on os: unchanged on
// Windows; on macOS with ⌃⌥⇧⌘ symbols ("Ctrl+Shift+Win+3" → "⌃⇧⌘3").
func DisplayChord(chord, os string) string {
	if os != MacOS || chord == "" {
		return chord
	}
	c, err := ParseChord(chord)
	if err != nil {
		return chord
	}
	out := ""
	if c.Ctrl {
		out += "⌃"
	}
	if c.Alt {
		out += "⌥"
	}
	if c.Shift {
		out += "⇧"
	}
	if c.Win {
		out += "⌘"
	}
	parts := strings.Split(c.String(), "+")
	key := parts[len(parts)-1]
	if c.Key == 0xBB && strings.HasSuffix(c.String(), "+=") {
		key = "="
	}
	if s, ok := macKeySymbols[key]; ok {
		key = s
	}
	switch key {
	case "Win":
		key = "⌘"
	case "Alt":
		key = "⌥"
	case "Ctrl":
		key = "⌃"
	case "Shift":
		key = "⇧"
	}
	return out + key
}
