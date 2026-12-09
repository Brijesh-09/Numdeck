// Package storage defines NumDeck's persisted configuration model and the
// repository that loads, validates, migrates and atomically saves it.
package storage

import (
	"errors"
	"fmt"
	"strconv"

	"numdeck/internal/platform"
)

// SchemaVersion is the current on-disk configuration schema version.
const SchemaVersion = 4

// KeyNames are the nine keypad keys in physical layout order (top row first).
var KeyNames = []string{"7", "8", "9", "4", "5", "6", "1", "2", "3"}

// ActionInstance is one user-configured action: an action type plus its
// configuration. Action types are defined by the actions registry.
type ActionInstance struct {
	ID     string         `json:"id"`
	Type   string         `json:"type"`
	Name   string         `json:"name"`
	Config map[string]any `json:"config"`
	// NeedsReview is set on imported actions that execute commands or scripts.
	// Such actions refuse to run until the user approves them.
	NeedsReview bool `json:"needsReview,omitempty"`
}

// KeyAssignment is what one keypad key does. A single action is a workflow
// with one step.
type KeyAssignment struct {
	Name            string           `json:"name"`
	Icon            string           `json:"icon"`
	Color           string           `json:"color"`
	Steps           []ActionInstance `json:"steps"`
	ContinueOnError bool             `json:"continueOnError"`
	// TimeoutSec bounds the whole workflow. 0 means the default.
	TimeoutSec int `json:"timeoutSec"`
}

// Profile is a named set of up to nine key assignments.
type Profile struct {
	ID     string                    `json:"id"`
	Name   string                    `json:"name"`
	Hotkey string                    `json:"hotkey"`
	Keys   map[string]*KeyAssignment `json:"keys"`
}

// KeyboardSettings controls activation and global hotkeys.
type KeyboardSettings struct {
	// ActivationMode is "numlock" (shortcuts active while Num Lock is on) or
	// "hotkey" (shortcuts active while toggled on, independent of Num Lock).
	ActivationMode  string `json:"activationMode"`
	ToggleHotkey    string `json:"toggleHotkey"`
	BypassHotkey    string `json:"bypassHotkey"`
	BypassSeconds   int    `json:"bypassSeconds"`
	EmergencyHotkey string `json:"emergencyHotkey"`
	OverlayHotkey   string `json:"overlayHotkey"`
	PreventRepeat   bool   `json:"preventRepeat"`
	// AltTrigger, if set (e.g. "Ctrl+Alt"), also registers modifier + number
	// row 1-9 as global shortcuts for keys 1-9, for keyboards without a keypad.
	AltTrigger string `json:"altTrigger"`
}

// AltTriggers lists accepted AltTrigger modifier combinations.
var AltTriggers = []string{"", "Ctrl+Alt", "Ctrl+Shift", "Alt+Shift", "Ctrl+Alt+Shift"}

// OverlaySettings controls the floating shortcut overlay.
type OverlaySettings struct {
	Enabled        bool    `json:"enabled"`
	ShowOnActivate bool    `json:"showOnActivate"`
	DurationMs     int     `json:"durationMs"`
	Opacity        float64 `json:"opacity"`
	Position       string  `json:"position"`
	// Monitor: 0 = primary, -1 = monitor under the mouse cursor, n = nth monitor.
	Monitor    int  `json:"monitor"`
	Persistent bool `json:"persistent"`
	// Dock shows a small NumDeck handle on a screen edge; clicking it opens
	// the deck next to it. DockEdge is left, right, top or bottom;
	// DockOffset is the handle's position along that edge (0 = start,
	// 1 = end); DockMonitor works like Monitor but -1 means the primary.
	Dock        bool    `json:"dock"`
	DockEdge    string  `json:"dockEdge"`
	DockOffset  float64 `json:"dockOffset"`
	DockMonitor int     `json:"dockMonitor"`
	// Scale sizes the deck (1 = 228×212 points).
	Scale float64 `json:"scale"`
	// ClickThrough lets the mouse pass through the deck: it is a display
	// for the keypad. Off, its keys, close button and resize grip are
	// clickable (docked mode only).
	ClickThrough bool `json:"clickThrough"`
	// HideIconWithWindow shows the docked icon only while the NumDeck
	// window is closed or minimised.
	HideIconWithWindow bool `json:"hideIconWithWindow"`
}

// DockEdges lists accepted handle edges.
var DockEdges = []string{"left", "right", "top", "bottom"}

// Deck size limits.
const (
	MinOverlayScale = 0.7
	MaxOverlayScale = 1.6
)

// Settings are application preferences.
type Settings struct {
	Theme           string           `json:"theme"`
	LaunchOnStartup bool             `json:"launchOnStartup"`
	StartMinimized  bool             `json:"startMinimized"`
	MinimizeToTray  bool             `json:"minimizeToTray"`
	Keyboard        KeyboardSettings `json:"keyboard"`
	Overlay         OverlaySettings  `json:"overlay"`
}

// Config is the whole persisted state.
type Config struct {
	SchemaVersion    int        `json:"schemaVersion"`
	Profiles         []*Profile `json:"profiles"`
	ActiveProfileID  string     `json:"activeProfileId"`
	ShortcutsEnabled bool       `json:"shortcutsEnabled"`
	Onboarded        bool       `json:"onboarded"`
	Settings         Settings   `json:"settings"`
}

// OverlayPositions lists accepted overlay positions.
var OverlayPositions = []string{"top-left", "top-center", "top-right", "center", "bottom-left", "bottom-center", "bottom-right"}

// DefaultSettings returns the factory preferences for the current OS.
func DefaultSettings() Settings {
	s := defaultSettings()
	if platform.Current == platform.MacOS {
		// F-keys on Mac keyboards need fn by default, and Ctrl+Alt is rare
		// there, so macOS uses ⌃⌥⌘ + letter.
		s.Keyboard.ToggleHotkey = "Ctrl+Alt+Win+K"
		s.Keyboard.BypassHotkey = "Ctrl+Alt+Win+B"
		s.Keyboard.EmergencyHotkey = "Ctrl+Alt+Shift+Win+K"
		s.Keyboard.OverlayHotkey = "Ctrl+Alt+Win+O"
	}
	return s
}

func defaultSettings() Settings {
	return Settings{
		Theme:          "dark",
		MinimizeToTray: true,
		Keyboard: KeyboardSettings{
			ActivationMode:  "numlock",
			ToggleHotkey:    "Ctrl+Alt+F9",
			BypassHotkey:    "Ctrl+Alt+F11",
			BypassSeconds:   30,
			EmergencyHotkey: "Ctrl+Alt+Shift+F12",
			OverlayHotkey:   "Ctrl+Alt+F10",
			PreventRepeat:   true,
		},
		Overlay: OverlaySettings{
			Enabled:     true,
			DurationMs:  2500,
			Opacity:     0.5,
			Position:    "bottom-right",
			Monitor:     -1,
			Dock:        true,
			DockEdge:    "right",
			DockOffset:  0.5,
			DockMonitor: 0,
			Scale:       1,

			ClickThrough:       true,
			HideIconWithWindow: true,
		},
	}
}

// ValidKey reports whether k is one of "1".."9".
func ValidKey(k string) bool {
	n, err := strconv.Atoi(k)
	return err == nil && n >= 1 && n <= 9 && strconv.Itoa(n) == k
}

// Profile returns the profile with id, or nil.
func (c *Config) Profile(id string) *Profile {
	for _, p := range c.Profiles {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// Active returns the active profile, falling back to the first one.
func (c *Config) Active() *Profile {
	if p := c.Profile(c.ActiveProfileID); p != nil {
		return p
	}
	if len(c.Profiles) > 0 {
		return c.Profiles[0]
	}
	return nil
}

// Normalize fills missing values and clamps out-of-range ones so a config that
// is structurally valid is always safe to use.
func (c *Config) Normalize() {
	d := DefaultSettings()
	s := &c.Settings
	switch s.Theme {
	case "dark", "light", "system":
	default:
		s.Theme = d.Theme
	}
	k := &s.Keyboard
	if k.ActivationMode != "numlock" && k.ActivationMode != "hotkey" {
		k.ActivationMode = d.Keyboard.ActivationMode
	}
	okAlt := false
	for _, t := range AltTriggers {
		if t == k.AltTrigger {
			okAlt = true
		}
	}
	if !okAlt {
		k.AltTrigger = ""
	}
	if k.BypassSeconds <= 0 || k.BypassSeconds > 3600 {
		k.BypassSeconds = d.Keyboard.BypassSeconds
	}
	o := &s.Overlay
	if o.DurationMs < 500 || o.DurationMs > 60000 {
		o.DurationMs = d.Overlay.DurationMs
	}
	if o.Opacity < 0.3 || o.Opacity > 1 {
		o.Opacity = d.Overlay.Opacity
	}
	okPos := false
	for _, p := range OverlayPositions {
		if p == o.Position {
			okPos = true
		}
	}
	if !okPos {
		o.Position = d.Overlay.Position
	}
	if o.Monitor < -1 || o.Monitor > 16 {
		o.Monitor = -1
	}
	okEdge := false
	for _, e := range DockEdges {
		if e == o.DockEdge {
			okEdge = true
		}
	}
	if !okEdge {
		o.DockEdge = d.Overlay.DockEdge
	}
	if o.DockOffset < 0 || o.DockOffset > 1 || o.DockOffset != o.DockOffset {
		o.DockOffset = d.Overlay.DockOffset
	}
	if o.DockMonitor < 0 || o.DockMonitor > 16 {
		o.DockMonitor = 0
	}
	if o.Scale < MinOverlayScale || o.Scale > MaxOverlayScale || o.Scale != o.Scale {
		o.Scale = d.Overlay.Scale
	}
	for _, p := range c.Profiles {
		if p.Keys == nil {
			p.Keys = map[string]*KeyAssignment{}
		}
		for k, a := range p.Keys {
			if a == nil {
				delete(p.Keys, k)
				continue
			}
			for i := range a.Steps {
				if a.Steps[i].Config == nil {
					a.Steps[i].Config = map[string]any{}
				}
			}
		}
	}
	if c.Profile(c.ActiveProfileID) == nil && len(c.Profiles) > 0 {
		c.ActiveProfileID = c.Profiles[0].ID
	}
	c.SchemaVersion = SchemaVersion
}

// Validate checks structural invariants. Action types are validated by the
// profiles layer, which knows the action registry.
func (c *Config) Validate() error {
	if c.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schema version %d", c.SchemaVersion)
	}
	if len(c.Profiles) == 0 {
		return errors.New("config has no profiles")
	}
	seen := map[string]bool{}
	for _, p := range c.Profiles {
		if p == nil {
			return errors.New("null profile")
		}
		if err := p.Validate(); err != nil {
			return err
		}
		if seen[p.ID] {
			return fmt.Errorf("duplicate profile id %q", p.ID)
		}
		seen[p.ID] = true
	}
	return nil
}

// Validate checks one profile's structure.
func (p *Profile) Validate() error {
	if p.ID == "" {
		return errors.New("profile has an empty id")
	}
	if p.Name == "" || len(p.Name) > 64 {
		return fmt.Errorf("profile %q: name must be 1-64 characters", p.ID)
	}
	for k, a := range p.Keys {
		if !ValidKey(k) {
			return fmt.Errorf("profile %q: invalid key %q", p.Name, k)
		}
		if err := a.Validate(); err != nil {
			return fmt.Errorf("profile %q key %s: %w", p.Name, k, err)
		}
	}
	return nil
}

// MaxSteps bounds workflow length.
const MaxSteps = 50

// Validate checks one key assignment's structure.
func (a *KeyAssignment) Validate() error {
	if a == nil {
		return errors.New("empty assignment")
	}
	if len(a.Name) > 64 {
		return errors.New("name is longer than 64 characters")
	}
	if len(a.Steps) == 0 {
		return errors.New("assignment has no actions")
	}
	if len(a.Steps) > MaxSteps {
		return fmt.Errorf("workflow has more than %d steps", MaxSteps)
	}
	if a.TimeoutSec < 0 || a.TimeoutSec > 24*3600 {
		return errors.New("timeout out of range")
	}
	for i, s := range a.Steps {
		if s.Type == "" {
			return fmt.Errorf("step %d has no action type", i+1)
		}
	}
	return nil
}
