package platform

import (
	"fmt"
	"strings"
)

// Windows virtual-key codes used across NumDeck. They are plain constants so
// the parsing and engine logic can be tested on any OS.
const (
	VKBack     = 0x08
	VKTab      = 0x09
	VKClear    = 0x0C
	VKReturn   = 0x0D
	VKShift    = 0x10
	VKControl  = 0x11
	VKMenu     = 0x12
	VKPause    = 0x13
	VKCapital  = 0x14
	VKEscape   = 0x1B
	VKSpace    = 0x20
	VKPrior    = 0x21
	VKNext     = 0x22
	VKEnd      = 0x23
	VKHome     = 0x24
	VKLeft     = 0x25
	VKUp       = 0x26
	VKRight    = 0x27
	VKDown     = 0x28
	VKSnapshot = 0x2C
	VKInsert   = 0x2D
	VKDelete   = 0x2E
	VKLWin     = 0x5B
	VKRWin     = 0x5C
	VKApps     = 0x5D
	VKNumpad0  = 0x60
	VKNumpad9  = 0x69
	VKF1       = 0x70
	VKNumLock  = 0x90
	VKScroll   = 0x91
	VKLShift   = 0xA0
	VKRShift   = 0xA1
	VKLControl = 0xA2
	VKRControl = 0xA3
	VKLMenu    = 0xA4
	VKRMenu    = 0xA5

	VKVolumeMute     = 0xAD
	VKVolumeDown     = 0xAE
	VKVolumeUp       = 0xAF
	VKMediaNext      = 0xB0
	VKMediaPrev      = 0xB1
	VKMediaStop      = 0xB2
	VKMediaPlayPause = 0xB3
)

// RegisterHotKey modifier flags.
const (
	ModAlt      = 0x0001
	ModControl  = 0x0002
	ModShift    = 0x0004
	ModWin      = 0x0008
	ModNoRepeat = 0x4000
)

var keyNames = map[string]uint16{
	"esc": VKEscape, "escape": VKEscape, "tab": VKTab, "space": VKSpace,
	"enter": VKReturn, "return": VKReturn, "backspace": VKBack, "delete": VKDelete,
	"del": VKDelete, "insert": VKInsert, "ins": VKInsert, "home": VKHome, "end": VKEnd,
	"pageup": VKPrior, "pgup": VKPrior, "pagedown": VKNext, "pgdn": VKNext,
	"left": VKLeft, "up": VKUp, "right": VKRight, "down": VKDown,
	"printscreen": VKSnapshot, "prtsc": VKSnapshot, "pause": VKPause,
	"capslock": VKCapital, "numlock": VKNumLock, "scrolllock": VKScroll,
	"apps": VKApps, "menu": VKApps,
	"num*": 0x6A, "num+": 0x6B, "num-": 0x6D, "num.": 0x6E, "num/": 0x6F,
	";": 0xBA, "=": 0xBB, ",": 0xBC, "-": 0xBD, ".": 0xBE, "/": 0xBF, "`": 0xC0,
	"[": 0xDB, "\\": 0xDC, "]": 0xDD, "'": 0xDE,
	"volumemute": VKVolumeMute, "volumedown": VKVolumeDown, "volumeup": VKVolumeUp,
	"medianext": VKMediaNext, "mediaprev": VKMediaPrev, "mediastop": VKMediaStop,
	"mediaplaypause": VKMediaPlayPause,
}

var displayNames = map[uint16]string{}

func init() {
	preferred := []string{"Esc", "Tab", "Space", "Enter", "Backspace", "Delete", "Insert", "Home", "End",
		"PageUp", "PageDown", "Left", "Up", "Right", "Down", "PrintScreen", "Pause", "CapsLock",
		"NumLock", "ScrollLock", "Apps", "Num*", "Num+", "Num-", "Num.", "Num/",
		";", "=", ",", "-", ".", "/", "`", "[", "\\", "]", "'",
		"VolumeMute", "VolumeDown", "VolumeUp", "MediaNext", "MediaPrev", "MediaStop", "MediaPlayPause"}
	for _, n := range preferred {
		displayNames[keyNames[strings.ToLower(n)]] = n
	}
	displayNames[VKLWin] = "Win"
	displayNames[VKControl] = "Ctrl"
	displayNames[VKMenu] = "Alt"
	displayNames[VKShift] = "Shift"
	for c := 'A'; c <= 'Z'; c++ {
		displayNames[uint16(c)] = string(c)
	}
	for c := '0'; c <= '9'; c++ {
		displayNames[uint16(c)] = string(c)
		displayNames[uint16(VKNumpad0+(c-'0'))] = "Num" + string(c)
	}
	for i := 1; i <= 24; i++ {
		displayNames[uint16(VKF1+i-1)] = fmt.Sprintf("F%d", i)
	}
}

// Chord is a key combination such as Ctrl+Shift+Esc.
type Chord struct {
	Ctrl, Alt, Shift, Win bool
	Key                   uint16
}

// IsZero reports whether no key is set.
func (c Chord) IsZero() bool { return c.Key == 0 }

// Modifiers returns RegisterHotKey modifier flags.
func (c Chord) Modifiers() uint32 {
	var m uint32
	if c.Alt {
		m |= ModAlt
	}
	if c.Ctrl {
		m |= ModControl
	}
	if c.Shift {
		m |= ModShift
	}
	if c.Win {
		m |= ModWin
	}
	return m
}

// String renders the canonical form, e.g. "Ctrl+Alt+F9".
func (c Chord) String() string {
	if c.Key == 0 {
		return ""
	}
	var parts []string
	if c.Ctrl {
		parts = append(parts, "Ctrl")
	}
	if c.Alt {
		parts = append(parts, "Alt")
	}
	if c.Shift {
		parts = append(parts, "Shift")
	}
	if c.Win {
		parts = append(parts, "Win")
	}
	name := displayNames[c.Key]
	if name == "" {
		name = fmt.Sprintf("VK%02X", c.Key)
	}
	return strings.Join(append(parts, name), "+")
}

// ParseChord parses strings like "Ctrl+Alt+F9", "Win+Shift+S" or "MediaPlayPause".
// A chord made only of modifiers (e.g. "Win") is valid for sending: the last
// modifier becomes the key.
func ParseChord(s string) (Chord, error) {
	var c Chord
	s = strings.TrimSpace(s)
	if s == "" {
		return c, fmt.Errorf("empty shortcut")
	}
	// Allow "+" itself as a key: "Ctrl++".
	raw := strings.Split(s, "+")
	var parts []string
	for i := 0; i < len(raw); i++ {
		p := strings.TrimSpace(raw[i])
		if p == "" && i+1 < len(raw) && raw[i+1] == "" {
			parts = append(parts, "+")
			i++
			continue
		}
		if p == "" {
			return c, fmt.Errorf("invalid shortcut %q", s)
		}
		parts = append(parts, p)
	}
	for i, p := range parts {
		lp := strings.ToLower(p)
		last := i == len(parts)-1
		switch lp {
		case "ctrl", "control", "⌃":
			if last {
				c.Key = VKControl
			} else {
				c.Ctrl = true
			}
			continue
		case "alt", "option", "opt", "⌥":
			if last {
				c.Key = VKMenu
			} else {
				c.Alt = true
			}
			continue
		case "shift", "⇧":
			if last {
				c.Key = VKShift
			} else {
				c.Shift = true
			}
			continue
		// On macOS "Win" is the Command key; chords are stored the same way
		// on both systems so profiles can move between them.
		case "win", "windows", "meta", "super", "cmd", "command", "⌘":
			if last {
				c.Key = VKLWin
			} else {
				c.Win = true
			}
			continue
		}
		if !last {
			return c, fmt.Errorf("%q must be the last part of %q", p, s)
		}
		vk, err := parseKey(p)
		if err != nil {
			return c, err
		}
		c.Key = vk
	}
	if c.Key == 0 {
		return c, fmt.Errorf("shortcut %q has no key", s)
	}
	return c, nil
}

func parseKey(p string) (uint16, error) {
	lp := strings.ToLower(p)
	if vk, ok := keyNames[lp]; ok {
		return vk, nil
	}
	if p == "+" {
		return 0xBB, nil
	}
	if len(lp) == 1 {
		ch := lp[0]
		if ch >= 'a' && ch <= 'z' {
			return uint16(ch - 'a' + 'A'), nil
		}
		if ch >= '0' && ch <= '9' {
			return uint16(ch), nil
		}
	}
	if len(lp) >= 2 && lp[0] == 'f' {
		var n int
		if _, err := fmt.Sscanf(lp[1:], "%d", &n); err == nil && n >= 1 && n <= 24 && fmt.Sprint(n) == lp[1:] {
			return uint16(VKF1 + n - 1), nil
		}
	}
	if strings.HasPrefix(lp, "num") && len(lp) == 4 && lp[3] >= '0' && lp[3] <= '9' {
		return uint16(VKNumpad0 + int(lp[3]-'0')), nil
	}
	return 0, fmt.Errorf("unknown key %q", p)
}
