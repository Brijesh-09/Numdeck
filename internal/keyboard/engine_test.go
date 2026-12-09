package keyboard

import (
	"testing"
	"time"

	"numdeck/internal/platform"
)

func numpad(key int, down bool) RawEvent {
	scan := map[int]uint32{7: 0x47, 8: 0x48, 9: 0x49, 4: 0x4B, 5: 0x4C, 6: 0x4D, 1: 0x4F, 2: 0x50, 3: 0x51}[key]
	return RawEvent{VK: uint32(platform.VKNumpad0 + key), Scan: scan, Down: down}
}

func newTestEngine(assigned ...int) (*Engine, *Signals) {
	sig := NewSignals(16)
	e := NewEngine(sig)
	s := State{Enabled: true, Mode: ModeNumLock, PreventRepeat: true}
	for _, k := range assigned {
		s.Assigned[k] = true
	}
	e.SetState(s)
	e.SetNumLock(true)
	<-sig.NumLock
	return e, sig
}

func fired(sig *Signals) []int {
	var out []int
	for {
		select {
		case k := <-sig.Fire:
			out = append(out, k)
		default:
			return out
		}
	}
}

func TestKeypadKeyIdentification(t *testing.T) {
	for k := 1; k <= 9; k++ {
		if got := KeypadKey(numpad(k, true)); got != k {
			t.Fatalf("numpad %d identified as %d", k, got)
		}
	}
	// Number row "1" (VK '1', scan 0x02) is not a keypad key.
	if KeypadKey(RawEvent{VK: '1', Scan: 0x02, Down: true}) != 0 {
		t.Fatal("number row treated as keypad")
	}
	// Dedicated End key: same scan as keypad 1 but extended.
	if KeypadKey(RawEvent{VK: platform.VKEnd, Scan: 0x4F, Flags: FlagExtended, Down: true}) != 0 {
		t.Fatal("extended End treated as keypad")
	}
	// Keypad 1 with Num Lock off produces VK_END without extended flag.
	if KeypadKey(RawEvent{VK: platform.VKEnd, Scan: 0x4F, Down: true}) != 1 {
		t.Fatal("keypad End (numlock off) not identified")
	}
	// Keypad 0 is not a NumDeck key.
	if KeypadKey(RawEvent{VK: platform.VKNumpad0, Scan: 0x52, Down: true}) != 0 {
		t.Fatal("keypad 0 identified")
	}
}

func TestAssignedKeySuppressedAndFiresOnce(t *testing.T) {
	e, sig := newTestEngine(5)
	if !e.Decide(numpad(5, true)) {
		t.Fatal("assigned key-down not suppressed")
	}
	// Auto-repeat while held.
	for i := 0; i < 5; i++ {
		if !e.Decide(numpad(5, true)) {
			t.Fatal("repeat not suppressed")
		}
	}
	if !e.Decide(numpad(5, false)) {
		t.Fatal("key-up not suppressed")
	}
	if got := fired(sig); len(got) != 1 || got[0] != 5 {
		t.Fatalf("fired %v, want [5]", got)
	}
}

func TestRepeatAllowedWhenConfigured(t *testing.T) {
	e, sig := newTestEngine(5)
	e.Update(func(s *State) { s.PreventRepeat = false })
	e.Decide(numpad(5, true))
	e.Decide(numpad(5, true))
	e.Decide(numpad(5, false))
	if got := fired(sig); len(got) != 2 {
		t.Fatalf("fired %v, want two", got)
	}
}

func TestUnassignedKeyPassesThrough(t *testing.T) {
	e, sig := newTestEngine(5)
	if e.Decide(numpad(3, true)) || e.Decide(numpad(3, false)) {
		t.Fatal("unassigned key suppressed")
	}
	if len(fired(sig)) != 0 {
		t.Fatal("unassigned key fired")
	}
}

func TestNumLockOffPassesThrough(t *testing.T) {
	e, sig := newTestEngine(1)
	e.SetNumLock(false)
	ev := RawEvent{VK: platform.VKEnd, Scan: 0x4F, Down: true}
	if e.Decide(ev) {
		t.Fatal("key suppressed with Num Lock off")
	}
	if len(fired(sig)) != 0 {
		t.Fatal("fired with Num Lock off")
	}
}

func TestHotkeyModeIgnoresNumLock(t *testing.T) {
	e, sig := newTestEngine(1)
	e.Update(func(s *State) { s.Mode = ModeHotkey })
	e.SetNumLock(false)
	if !e.Decide(RawEvent{VK: platform.VKEnd, Scan: 0x4F, Down: true}) {
		t.Fatal("hotkey mode did not intercept")
	}
	if len(fired(sig)) != 1 {
		t.Fatal("hotkey mode did not fire")
	}
}

func TestNumLockToggleTracked(t *testing.T) {
	e, sig := newTestEngine(1)
	e.Decide(RawEvent{VK: platform.VKNumLock, Scan: 0x45, Down: true})
	e.Decide(RawEvent{VK: platform.VKNumLock, Scan: 0x45, Down: true}) // auto-repeat
	e.Decide(RawEvent{VK: platform.VKNumLock, Scan: 0x45, Down: false})
	if e.NumLock() {
		t.Fatal("numlock should be off after one press")
	}
	if on := <-sig.NumLock; on {
		t.Fatal("expected off signal")
	}
}

func TestNumLockCorrectedFromKeypadVK(t *testing.T) {
	e, _ := newTestEngine(1)
	e.SetNumLock(false) // stale cache
	if !e.Decide(numpad(1, true)) {
		t.Fatal("VK_NUMPAD1 proves Num Lock is on; key should be intercepted")
	}
	if !e.NumLock() {
		t.Fatal("cache not corrected")
	}
}

func TestDisabledAndEmergency(t *testing.T) {
	e, sig := newTestEngine(1)
	e.Update(func(s *State) { s.Enabled = false })
	if e.Decide(numpad(1, true)) {
		t.Fatal("disabled engine suppressed")
	}
	e.Decide(numpad(1, false))
	if len(fired(sig)) != 0 {
		t.Fatal("disabled engine fired")
	}
}

func TestBypass(t *testing.T) {
	e, _ := newTestEngine(1)
	now := time.Now()
	e.now = func() time.Time { return now }
	e.Update(func(s *State) { s.BypassUntil = now.Add(time.Second) })
	if e.Decide(numpad(1, true)) {
		t.Fatal("bypass ignored")
	}
	e.Decide(numpad(1, false))
	e.now = func() time.Time { return now.Add(2 * time.Second) }
	if !e.Decide(numpad(1, true)) {
		t.Fatal("bypass did not expire")
	}
}

func TestModifiersPassThrough(t *testing.T) {
	e, sig := newTestEngine(1)
	e.Decide(RawEvent{VK: platform.VKLControl, Scan: 0x1D, Down: true})
	if e.Decide(numpad(1, true)) {
		t.Fatal("Ctrl+keypad suppressed")
	}
	e.Decide(numpad(1, false))
	e.Decide(RawEvent{VK: platform.VKLControl, Scan: 0x1D, Down: false})
	if !e.Decide(numpad(1, true)) {
		t.Fatal("keypad not intercepted after Ctrl released")
	}
	e.Decide(numpad(1, false))
	if got := fired(sig); len(got) != 1 {
		t.Fatalf("fired %v", got)
	}
}

func TestShiftWithFakeShiftEvents(t *testing.T) {
	e, sig := newTestEngine(1)
	// Physical Shift down, then driver's fake Shift-up (extended) before the
	// keypad key, which arrives as VK_END.
	e.Decide(RawEvent{VK: platform.VKLShift, Scan: 0x2A, Down: true})
	e.Decide(RawEvent{VK: platform.VKLShift, Scan: 0x2A, Flags: FlagExtended, Down: false})
	if e.Decide(RawEvent{VK: platform.VKEnd, Scan: 0x4F, Down: true}) {
		t.Fatal("Shift+keypad should keep native behaviour")
	}
	if len(fired(sig)) != 0 {
		t.Fatal("Shift+keypad fired")
	}
}

func TestNoStuckKeysAcrossModeChange(t *testing.T) {
	e, _ := newTestEngine(4)
	// Down swallowed, then shortcuts disabled before key-up: the up must
	// still be swallowed so the app never sees an unmatched key-up.
	if !e.Decide(numpad(4, true)) {
		t.Fatal("down not suppressed")
	}
	e.Update(func(s *State) { s.Enabled = false })
	if !e.Decide(numpad(4, false)) {
		t.Fatal("orphan key-up leaked")
	}
	// Down passed natively, then shortcuts enabled: up must pass too.
	if e.Decide(numpad(4, true)) {
		t.Fatal("disabled down suppressed")
	}
	e.Update(func(s *State) { s.Enabled = true })
	if e.Decide(numpad(4, true)) { // repeat of a native key stays native
		t.Fatal("native repeat suppressed")
	}
	if e.Decide(numpad(4, false)) {
		t.Fatal("native up suppressed")
	}
}

func TestOwnInjectedEventsIgnored(t *testing.T) {
	e, sig := newTestEngine(1)
	ev := numpad(1, true)
	ev.Extra = InjectedMarker
	ev.Flags = FlagInjected
	if e.Decide(ev) {
		t.Fatal("own injected event suppressed")
	}
	if len(fired(sig)) != 0 {
		t.Fatal("own injected event fired")
	}
}

func TestQueueSaturation(t *testing.T) {
	sig := NewSignals(1)
	e := NewEngine(sig)
	s := State{Enabled: true, Mode: ModeHotkey, PreventRepeat: true}
	s.Assigned[1], s.Assigned[2] = true, true
	e.SetState(s)
	e.Decide(numpad(1, true))
	e.Decide(numpad(1, false))
	if !e.Decide(numpad(2, true)) {
		t.Fatal("must still suppress when queue is full")
	}
	if sig.Dropped.Load() != 1 {
		t.Fatalf("dropped=%d", sig.Dropped.Load())
	}
}

func TestParseBindings(t *testing.T) {
	chords, errs := ParseBindings([]HotkeyBinding{
		{Name: "a", Chord: "Ctrl+Alt+F9"},
		{Name: "b", Chord: "ctrl+alt+f9"},
		{Name: "c", Chord: "Q"},
		{Name: "d", Chord: ""},
		{Name: "e", Chord: "Ctrl+Bogus"},
	})
	if _, ok := chords["a"]; !ok || errs["b"] == "" || errs["c"] == "" || errs["e"] == "" {
		t.Fatalf("chords=%v errs=%v", chords, errs)
	}
	if _, ok := errs["d"]; ok {
		t.Fatal("empty binding should be skipped")
	}
}

func TestDecideMac(t *testing.T) {
	sig := NewSignals(8)
	e := NewEngine(sig)
	e.UseSoftNumLock()
	e.SetNumLock(true)
	<-sig.NumLock
	e.SetState(State{Enabled: true, Mode: ModeNumLock, PreventRepeat: true, Assigned: [10]bool{7: true, 5: true}})
	const kp7, kp5, kp1, row7, clear = 0x59, 0x57, 0x53, 0x1A, 0x47

	// Assigned keypad key: swallowed with its key-up, action fires once.
	if !e.DecideMac(kp7, true, 0, false) || !e.DecideMac(kp7, true, 0, false) || !e.DecideMac(kp7, false, 0, false) {
		t.Fatal("keypad 7 should be swallowed (down, repeat, up)")
	}
	if got := <-sig.Fire; got != 7 || len(sig.Fire) != 0 {
		t.Fatalf("fired %d, %d queued", got, len(sig.Fire))
	}
	// Unassigned keypad key, number row and Cmd+keypad pass through.
	if e.DecideMac(kp1, true, 0, false) || e.DecideMac(kp1, false, 0, false) {
		t.Fatal("unassigned keypad 1 must pass")
	}
	if e.DecideMac(row7, true, 0, false) {
		t.Fatal("number row must pass")
	}
	if e.DecideMac(kp5, true, macFlagCommand, false) || e.DecideMac(kp5, false, macFlagCommand, false) {
		t.Fatal("Cmd+keypad must pass")
	}
	// Our own posted events are never intercepted.
	if e.DecideMac(kp5, true, 0, true) {
		t.Fatal("injected events must pass")
	}
	// Clear toggles the soft Num Lock; keypad presses do not reset it.
	if e.DecideMac(clear, true, 0, false) || e.DecideMac(clear, false, 0, false) {
		t.Fatal("Clear is passed through")
	}
	if e.NumLock() || <-sig.NumLock {
		t.Fatal("Clear should turn soft Num Lock off")
	}
	if e.DecideMac(kp5, true, 0, false) || e.DecideMac(kp5, false, 0, false) {
		t.Fatal("with Num Lock off the keypad types digits")
	}
	if e.NumLock() {
		t.Fatal("keypad digits must not turn soft Num Lock back on")
	}
}
