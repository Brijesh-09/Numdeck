package platform

import "testing"

func TestParseChord(t *testing.T) {
	cases := map[string]string{
		"Ctrl+Alt+F9":        "Ctrl+Alt+F9",
		"ctrl+shift+esc":     "Ctrl+Shift+Esc",
		"Win+Shift+S":        "Shift+Win+S",
		"Win":                "Win",
		"MediaPlayPause":     "MediaPlayPause",
		"Ctrl+Alt+Shift+F12": "Ctrl+Alt+Shift+F12",
		"Alt+Space":          "Alt+Space",
		"Win+Ctrl+Right":     "Ctrl+Win+Right",
		"Ctrl+Num5":          "Ctrl+Num5",
	}
	for in, want := range cases {
		c, err := ParseChord(in)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if c.String() != want {
			t.Fatalf("%s: got %s want %s", in, c.String(), want)
		}
	}
	for _, bad := range []string{"", "Ctrl+", "F25", "Ctrl+Foo", "A+Ctrl"} {
		if _, err := ParseChord(bad); err == nil {
			t.Fatalf("%q should fail", bad)
		}
	}
}

func TestMacMapping(t *testing.T) {
	for in, want := range map[string]uint16{"Win+Shift+3": 0x14, "Ctrl+Right": 0x7C, "Win+Space": 0x31, "Ctrl+Alt+F9": 0x65, "Win+V": 0x09} {
		c, err := ParseChord(in)
		if err != nil {
			t.Fatal(err)
		}
		if k, ok := MacKeyCode(c.Key); !ok || k != want {
			t.Fatalf("%s: got %#x want %#x", in, k, want)
		}
	}
	c, _ := ParseChord("Cmd+Option+Shift+Ctrl+K")
	if c.String() != "Ctrl+Alt+Shift+Win+K" || c.CarbonModifiers() != CarbonCmd|CarbonShift|CarbonOption|CarbonControl {
		t.Fatalf("aliases: %s %#x", c, c.CarbonModifiers())
	}
	// Every key the chord parser accepts (except Windows-only ones) has a Mac code.
	for name, vk := range keyNames {
		if _, media := MacMediaKey(vk); media {
			continue
		}
		switch name {
		case "printscreen", "prtsc", "pause", "scrolllock", "apps", "menu", "mediastop":
			continue
		}
		if _, ok := MacKeyCode(vk); !ok {
			t.Errorf("no Mac key code for %s", name)
		}
	}
	for d := 1; d <= 9; d++ {
		code, _ := MacKeyCode(uint16(VKNumpad0 + d))
		if MacKeypadDigit(code) != d {
			t.Fatalf("keypad %d", d)
		}
	}
	if MacKeypadDigit(0x12) != 0 { // number-row 1
		t.Fatal("number row must not count as keypad")
	}
}

func TestDisplayChord(t *testing.T) {
	for in, want := range map[string]string{"Ctrl+Shift+Win+3": "⌃⇧⌘3", "Ctrl+Alt+F9": "⌃⌥F9", "Ctrl+Right": "⌃→", "Win+Space": "⌘Space", "Win": "⌘"} {
		if got := DisplayChord(in, MacOS); got != want {
			t.Errorf("%s: got %s want %s", in, got, want)
		}
	}
	if DisplayChord("Ctrl+Alt+F9", Windows) != "Ctrl+Alt+F9" {
		t.Fatal("Windows display must be unchanged")
	}
}
