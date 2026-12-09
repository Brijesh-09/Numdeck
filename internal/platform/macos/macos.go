//go:build darwin

// Package macos wraps NumDeck's native macOS services (native.m): Quartz
// event posting and the keyboard event tap, Carbon global hotkeys, the menu
// bar status item, the overlay panel and notifications.
//
// The event tap and posted events need the Accessibility permission (System
// Settings → Privacy & Security → Accessibility). Carbon hotkeys, the status
// item and the overlay work without it.
package macos

/*
#cgo CFLAGS: -mmacosx-version-min=11.0 -Wno-deprecated-declarations
#cgo LDFLAGS: -framework Cocoa -framework Carbon -framework ApplicationServices -framework UserNotifications
#include <stdlib.h>
#include "native.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unicode/utf16"
	"unsafe"
)

// Marker is stored in kCGEventSourceUserData of every event NumDeck posts.
const Marker = int64(C.ND_MARKER)

// Quartz event flag masks.
const (
	FlagShift   = 0x00020000
	FlagControl = 0x00040000
	FlagOption  = 0x00080000
	FlagCommand = 0x00100000
)

// ErrNoAccessibility means macOS has not granted the Accessibility permission.
var ErrNoAccessibility = errors.New("NumDeck needs the Accessibility permission: System Settings → Privacy & Security → Accessibility")

// AccessibilityTrusted reports whether NumDeck may observe and post keyboard
// events. With prompt, macOS shows its permission dialog (once per launch).
func AccessibilityTrusted(prompt bool) bool {
	p := C.int(0)
	if prompt {
		p = 1
	}
	return C.nd_ax_trusted(p) != 0
}

// Activate unhides NumDeck and brings it to the front.
func Activate() { C.nd_app_activate() }

// MajorVersion returns the macOS major version (14 = Sonoma, 15 = Sequoia...).
func MajorVersion() int { return int(C.nd_macos_major()) }

// PostKey posts one key event with the given flags.
func PostKey(code uint16, down bool, flags uint64) error {
	d := C.int(0)
	if down {
		d = 1
	}
	if C.nd_post_key(C.uint16_t(code), d, C.uint64_t(flags)) != 0 {
		return errors.New("could not create keyboard event")
	}
	return nil
}

// PostText types text as Unicode keyboard events.
func PostText(s string) error {
	u := utf16.Encode([]rune(s))
	if len(u) == 0 {
		return nil
	}
	if C.nd_post_text((*C.uint16_t)(unsafe.Pointer(&u[0])), C.int(len(u))) != 0 {
		return errors.New("could not create keyboard event")
	}
	return nil
}

// PostMedia presses a media key (NX_KEYTYPE_*).
func PostMedia(nx int) error {
	if C.nd_post_media(C.int(nx)) != 0 {
		return errors.New("could not create media key event")
	}
	return nil
}

// SetClipboard replaces the general pasteboard's text.
func SetClipboard(text string) error {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	if C.nd_set_clipboard(cs) != 0 {
		return errors.New("could not write to the clipboard")
	}
	return nil
}

// LockScreen locks the session; false if the system call is unavailable.
func LockScreen() bool { return C.nd_lock_screen() == 0 }

// ---------------------------------------------------------------------------
// Event tap

// KeyHandler receives key events on the tap thread and returns true to
// swallow the event. It must not block.
type KeyHandler func(code uint16, down, autorepeat bool, flags uint64, userData int64) bool

var (
	tapMu       sync.Mutex
	keyHandler  KeyHandler
	flagHandler func(flags uint64, userData int64)
	onDisabled  func()
	tapRunning  bool
)

// RunTap creates the keyboard event tap on a dedicated OS thread and returns
// once it is installed (or failed). The tap runs until StopTap.
func RunTap(keys KeyHandler, flags func(uint64, int64), disabled func()) error {
	tapMu.Lock()
	if tapRunning {
		tapMu.Unlock()
		return nil
	}
	keyHandler, flagHandler, onDisabled = keys, flags, disabled
	tapMu.Unlock()
	if !AccessibilityTrusted(false) {
		return ErrNoAccessibility
	}
	started := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		tapMu.Lock()
		tapRunning = true
		tapMu.Unlock()
		// nd_tap_run blocks while the tap is active. A tap that cannot be
		// created returns -1 at once; a running one never returns before
		// StopTap, so report success after a short grace period.
		res := make(chan int, 1)
		go func() {
			select {
			case r := <-res:
				if r != 0 {
					started <- ErrNoAccessibility
				} else {
					started <- nil
				}
			case <-afterMs(150):
				started <- nil
			}
		}()
		r := int(C.nd_tap_run())
		tapMu.Lock()
		tapRunning = false
		tapMu.Unlock()
		res <- r
	}()
	return <-started
}

// StopTap removes the event tap.
func StopTap() { C.nd_tap_stop() }

// TapRunning reports whether the tap is installed.
func TapRunning() bool {
	tapMu.Lock()
	defer tapMu.Unlock()
	return tapRunning
}

//export ndGoKey
func ndGoKey(code, down, autorepeat C.int, flags C.uint64_t, userData C.int64_t) C.int {
	h := keyHandler
	if h != nil && h(uint16(code), down != 0, autorepeat != 0, uint64(flags), int64(userData)) {
		return 1
	}
	return 0
}

//export ndGoFlags
func ndGoFlags(flags C.uint64_t, userData C.int64_t) {
	if h := flagHandler; h != nil {
		h(uint64(flags), int64(userData))
	}
}

//export ndGoTapDisabled
func ndGoTapDisabled() {
	if h := onDisabled; h != nil {
		go h()
	}
}

// ---------------------------------------------------------------------------
// Hotkeys

var (
	hkMu  sync.Mutex
	hkFns = map[int]func(){}
)

// RegisterHotkey registers a global shortcut with id (1-255).
func RegisterHotkey(id int, code uint16, carbonMods uint32, fn func()) error {
	hkMu.Lock()
	hkFns[id] = fn
	hkMu.Unlock()
	st := int(C.nd_hotkey_register(C.int(id), C.uint32_t(code), C.uint32_t(carbonMods)))
	switch st {
	case 0:
		return nil
	case -9878: // eventHotKeyExistsErr
		return errors.New("already in use by another application")
	case -1:
		return errors.New("the main thread did not respond")
	default:
		return fmt.Errorf("macOS refused the shortcut (error %d)", st)
	}
}

// UnregisterHotkey removes a shortcut.
func UnregisterHotkey(id int) {
	C.nd_hotkey_unregister(C.int(id))
	hkMu.Lock()
	delete(hkFns, id)
	hkMu.Unlock()
}

//export ndGoHotkey
func ndGoHotkey(id C.int) {
	hkMu.Lock()
	fn := hkFns[int(id)]
	hkMu.Unlock()
	if fn != nil {
		go fn() // never block the main thread
	}
}

// ---------------------------------------------------------------------------
// Status item

// MenuItem is one line of the status item menu. Tag < 0 is a separator.
type MenuItem struct {
	Tag     int
	Title   string
	Checked bool
	Enabled bool
	Indent  int
}

var menuHandler func(tag int)

// SetStatus creates or updates the menu bar item.
func SetStatus(active bool, tooltip string, items []MenuItem, onPick func(tag int)) {
	menuHandler = onPick
	var spec []byte
	b := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	for _, it := range items {
		title := it.Title
		for _, bad := range []string{"\t", "\n"} {
			title = replaceAll(title, bad, " ")
		}
		spec = append(spec, fmt.Sprintf("%d\t%d\t%d\t%d\t%s\n", it.Tag, b(it.Checked), b(it.Enabled), it.Indent, title)...)
	}
	ct, cm := C.CString(tooltip), C.CString(string(spec))
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cm))
	a := C.int(0)
	if active {
		a = 1
	}
	C.nd_status_set(a, ct, cm)
}

// RemoveStatus removes the menu bar item.
func RemoveStatus() { C.nd_status_remove() }

//export ndGoMenu
func ndGoMenu(tag C.int) {
	if h := menuHandler; h != nil {
		go h(int(tag))
	}
}

// ---------------------------------------------------------------------------
// Overlay, screens, notifications

// RenderOverlay draws the handle and the deck from model (JSON-encodable,
// see overlay_darwin.go). Rectangles are in y-down desktop points.
func RenderOverlay(model any) error {
	data, err := json.Marshal(model)
	if err != nil {
		return err
	}
	cs := C.CString(string(data))
	defer C.free(unsafe.Pointer(cs))
	C.nd_overlay_render(cs)
	return nil
}

// HideOverlay hides the handle and the deck.
func HideOverlay() { C.nd_overlay_hide() }

// Overlay event kinds reported by the panels.
const (
	OverlayHandleClick = 1 // the handle was clicked
	OverlayDrop        = 2 // the handle was dropped; X, Y = its centre
	OverlayRun         = 3 // a deck key was clicked; Key
	OverlayResize      = 4 // the deck was resized; X = new scale
	OverlayClose       = 5 // the deck's close button was clicked
)

// OverlayEvent is something the user did on the overlay.
type OverlayEvent struct {
	Kind int
	X, Y float64 // y-down desktop points, or the scale for OverlayResize
	Key  int
}

var windowHandler func(visible bool)

// WatchWindows reports, on its own goroutine, whenever the app's main
// window becomes visible or hidden (closed, minimised or app hidden).
func WatchWindows(fn func(visible bool)) {
	windowHandler = fn
	C.nd_watch_windows()
}

//export ndGoWindowVisible
func ndGoWindowVisible(v C.int) {
	if h := windowHandler; h != nil {
		go h(v != 0)
	}
}

var overlayHandler func(OverlayEvent)

// SetOverlayHandler sets the receiver of overlay events. It runs on its own
// goroutine, never on the main thread.
func SetOverlayHandler(fn func(OverlayEvent)) { overlayHandler = fn }

//export ndGoOverlay
func ndGoOverlay(kind C.int, a, b C.double) {
	h := overlayHandler
	if h == nil {
		return
	}
	ev := OverlayEvent{Kind: int(kind), X: float64(a), Y: float64(b)}
	if ev.Kind == OverlayRun {
		ev.Key = int(a)
	}
	go h(ev)
}

// Screen describes a display. Work is its visible area (without the menu
// bar and Dock) as left, top, right, bottom in y-down desktop points.
type Screen struct {
	Index    int        `json:"index"`
	Label    string     `json:"label"`
	Primary  bool       `json:"primary"`
	Work     [4]float64 `json:"work"`
	HasMouse bool       `json:"hasMouse"`
}

// Screens lists displays; index 1 is the main display.
func Screens() []Screen {
	cs := C.nd_screens_json()
	if cs == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(cs))
	var out []Screen
	_ = json.Unmarshal([]byte(C.GoString(cs)), &out)
	return out
}

// Notify shows a user notification (only inside an app bundle; macOS asks
// the user for permission the first time).
func Notify(title, body string) {
	ct, cb := C.CString(title), C.CString(body)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cb))
	C.nd_notify(ct, cb)
}
