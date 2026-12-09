// Package tray implements the Windows notification-area icon and menu with
// Shell_NotifyIconW (Wails v2 has no tray API).
package tray

// ProfileItem is a profile shown in the tray menu.
type ProfileItem struct {
	ID   string
	Name string
}

// MenuState is read each time the menu opens.
type MenuState struct {
	Enabled  bool
	Active   bool
	Profiles []ProfileItem
	ActiveID string
}

// Callbacks are invoked on their own goroutine.
type Callbacks struct {
	State         func() MenuState
	Open          func()
	ToggleEnabled func()
	ShowOverlay   func()
	SwitchProfile func(id string)
	Settings      func()
	Quit          func()
}

// iconPixels draws the 3×3 keypad tray icon. Active uses the accent colour;
// inactive is grey with a hollow centre.
func iconPixels(size int, active bool) []uint32 {
	px := make([]uint32, size*size)
	var col uint32 = 0xFF8B5CF6
	if !active {
		col = 0xFF8A8A96
	}
	cell := float64(size) / 3
	pad := cell * 0.14
	r := cell * 0.22
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			cx, cy := int(float64(x)/cell), int(float64(y)/cell)
			lx := float64(x) + 0.5 - float64(cx)*cell
			ly := float64(y) + 0.5 - float64(cy)*cell
			if !inRounded(lx, ly, pad, cell-pad, r) {
				continue
			}
			if !active && cx == 1 && cy == 1 && inRounded(lx, ly, pad+cell*0.14, cell-pad-cell*0.14, r*0.5) {
				continue
			}
			px[y*size+x] = col
		}
	}
	return px
}

func inRounded(x, y, lo, hi, r float64) bool {
	if x < lo || y < lo || x > hi || y > hi {
		return false
	}
	cx := clamp(x, lo+r, hi-r)
	cy := clamp(y, lo+r, hi-r)
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}

func clamp(v, a, b float64) float64 {
	if v < a {
		return a
	}
	if v > b {
		return b
	}
	return v
}
