package overlay

import (
	"math"
	"testing"
)

// Every icon the overlay can draw on Windows also has a macOS symbol.
func TestSymbolsCoverGlyphs(t *testing.T) {
	for name := range glyphs {
		if Symbol(name) == "" {
			t.Errorf("no SF Symbol for %s", name)
		}
	}
}

func TestPlacement(t *testing.T) {
	x, y := PlacementRect("bottom-right", 0, 0, 1000, 800, 300, 300, 24)
	if x != 676 || y != 476 {
		t.Fatalf("%d,%d", x, y)
	}
}

func inside(in, out Rect) bool {
	return in.L >= out.L && in.T >= out.T && in.R <= out.R && in.B <= out.B
}

func TestDockLayout(t *testing.T) {
	work := Rect{0, 25, 1440, 900}
	for _, edge := range []string{"left", "right", "top", "bottom"} {
		for _, off := range []float64{0, 0.5, 1} {
			for _, sc := range []float64{0.7, 1, 1.6} {
				l := DockLayout(work, edge, off, sc, 1)
				if !inside(l.Handle, work) || !inside(l.Deck, work) {
					t.Fatalf("%s %.1f %.1f: outside work area: %+v", edge, off, sc, l)
				}
				if math.Abs(l.Deck.W()-BaseW*sc) > 1e-9 || l.Handle.W()*l.Handle.H() != HandleLong*HandleShort {
					t.Fatalf("%s: wrong size %+v", edge, l)
				}
				// The open deck holds the icon in its header, clear of the keys.
				if !inside(l.HeaderIcon, l.Deck) || l.HeaderIcon.B > l.Deck.T+DeckTop*sc {
					t.Fatalf("%s %.1f %.1f: header icon outside the header: %+v", edge, off, sc, l)
				}
			}
		}
	}
	l := DockLayout(work, "right", 0.5, 1, 1)
	if l.Handle.R != work.R || l.Deck.R != work.R-dockGap || l.GripX != -1 {
		t.Fatalf("right edge: %+v", l)
	}
	l = DockLayout(work, "bottom", 0, 1, 2)
	if l.Handle.B != work.B || l.Handle.L != work.L || l.Handle.W() != HandleLong*2 || l.GripY != -1 {
		t.Fatalf("bottom edge, 200%%: %+v", l)
	}
}

func TestSnapToEdge(t *testing.T) {
	work := Rect{0, 0, 1000, 800}
	cases := []struct {
		x, y float64
		edge string
		off  float64
	}{
		{5, 400, "left", 0.5},
		{990, HandleLong / 2, "right", 0},
		{500, 3, "top", 0.5},
		{1000 - HandleLong/2, 790, "bottom", 1},
		{-50, 400, "left", 0.5}, // dropped off-screen
	}
	for _, c := range cases {
		e, o := SnapToEdge(work, c.x, c.y, 1)
		if e != c.edge || o < c.off-0.01 || o > c.off+0.01 {
			t.Fatalf("(%v,%v) → %s %.3f, want %s %.3f", c.x, c.y, e, o, c.edge, c.off)
		}
	}
	// Snapping and laying out round-trips the handle's position.
	e, o := SnapToEdge(work, 1000, 300, 1)
	l := DockLayout(work, e, o, 1, 1)
	if cy := (l.Handle.T + l.Handle.B) / 2; cy < 299 || cy > 301 {
		t.Fatalf("handle centre %v, want 300", cy)
	}
	// The same at 150% (Windows pixels).
	e, o = SnapToEdge(work, 1000, 300, 1.5)
	l = DockLayout(work, e, o, 1, 1.5)
	if cy := (l.Handle.T + l.Handle.B) / 2; cy < 299 || cy > 301 {
		t.Fatalf("150%%: handle centre %v, want 300", cy)
	}
}

func TestClampScale(t *testing.T) {
	if ClampScale(5) != 1.6 || ClampScale(0.1) != 0.7 || ClampScale(1.2) != 1.2 {
		t.Fatal("clamp")
	}
}
