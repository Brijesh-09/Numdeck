package keyboard

import (
	"fmt"
	"strings"

	"numdeck/internal/platform"
)

// HotkeyBinding binds a chord string to a callback.
type HotkeyBinding struct {
	Name  string
	Chord string
	Fn    func()
}

// ParseBindings parses chords, skipping empty ones, and reports parse errors
// and duplicate chords by binding name.
func ParseBindings(list []HotkeyBinding) (map[string]platform.Chord, map[string]string) {
	chords := map[string]platform.Chord{}
	errs := map[string]string{}
	seen := map[string]string{}
	for _, b := range list {
		if strings.TrimSpace(b.Chord) == "" {
			continue
		}
		c, err := platform.ParseChord(b.Chord)
		if err != nil {
			errs[b.Name] = err.Error()
			continue
		}
		if c.Modifiers() == 0 && !(c.Key >= platform.VKF1 && c.Key <= platform.VKF1+23) {
			if platform.Current == platform.MacOS {
				errs[b.Name] = "global shortcuts need ⌃, ⌥, ⇧ or ⌘ (or an F-key)"
			} else {
				errs[b.Name] = "global shortcuts need Ctrl, Alt, Shift or Win (or an F-key)"
			}
			continue
		}
		canon := c.String()
		if other, dup := seen[canon]; dup {
			errs[b.Name] = fmt.Sprintf("%s is already used by %s", platform.DisplayChord(canon, platform.Current), other)
			continue
		}
		seen[canon] = b.Name
		chords[b.Name] = c
	}
	return chords, errs
}
