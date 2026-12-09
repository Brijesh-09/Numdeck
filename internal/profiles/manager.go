// Package profiles owns the in-memory configuration: profiles, key
// assignments and settings. Every change is applied to a copy, validated,
// saved atomically and only then made current, so a failed change never
// leaves the app in a half-updated state.
package profiles

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"numdeck/internal/actions"
	"numdeck/internal/platform"
	"numdeck/internal/storage"
)

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Manager is the source of truth for configuration.
type Manager struct {
	mu        sync.RWMutex
	cfg       *storage.Config
	repo      *storage.Repository
	reg       *actions.Registry
	log       *slog.Logger
	listeners []func(*storage.Config)
}

// New loads configuration. The returned warning is non-empty if the config
// file was invalid and a backup or defaults were restored.
func New(repo *storage.Repository, reg *actions.Registry, log *slog.Logger) (*Manager, string) {
	m := &Manager{repo: repo, reg: reg, log: log}
	res := repo.Load(DefaultConfig)
	cfg := res.Config
	warning := res.Warning
	if err := m.validateActions(cfg); err != nil {
		log.Warn("config has invalid actions", "err", err)
		warning = fmt.Sprintf("configuration had an invalid action (%v); restored defaults", err)
		cfg = DefaultConfig()
	}
	m.cfg = cfg
	if res.Source != "file" {
		if err := repo.Save(cfg); err != nil {
			log.Error("could not save config", "err", err)
		}
	}
	return m, warning
}

// OnChange registers a listener called (synchronously, without the lock)
// with a copy of the new config after every successful change.
func (m *Manager) OnChange(fn func(*storage.Config)) {
	m.mu.Lock()
	m.listeners = append(m.listeners, fn)
	m.mu.Unlock()
}

func clone(c *storage.Config) *storage.Config {
	b, err := json.Marshal(c)
	if err != nil {
		panic(err)
	}
	var out storage.Config
	if err := json.Unmarshal(b, &out); err != nil {
		panic(err)
	}
	return &out
}

// Snapshot returns a deep copy of the current configuration.
func (m *Manager) Snapshot() *storage.Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return clone(m.cfg)
}

// Registry returns the action registry.
func (m *Manager) Registry() *actions.Registry { return m.reg }

// validateActions checks every step against the action registry.
func (m *Manager) validateActions(c *storage.Config) error {
	for _, p := range c.Profiles {
		for k, a := range p.Keys {
			if err := m.ValidateAssignment(*a); err != nil {
				return fmt.Errorf("%s key %s: %w", p.Name, k, err)
			}
		}
		if p.Hotkey != "" {
			if _, err := platform.ParseChord(p.Hotkey); err != nil {
				return fmt.Errorf("%s hotkey: %w", p.Name, err)
			}
		}
	}
	return nil
}

// ValidateAssignment checks structure and every step's configuration.
func (m *Manager) ValidateAssignment(a storage.KeyAssignment) error {
	if err := a.Validate(); err != nil {
		return err
	}
	for i, s := range a.Steps {
		if err := m.reg.Validate(s.Type, actions.Cfg(s.Config)); err != nil {
			name := s.Name
			if name == "" {
				name = s.Type
			}
			return fmt.Errorf("step %d (%s): %w", i+1, name, err)
		}
	}
	return nil
}

func (m *Manager) mutate(fn func(c *storage.Config) error) error {
	m.mu.Lock()
	next := clone(m.cfg)
	if err := fn(next); err != nil {
		m.mu.Unlock()
		return err
	}
	next.Normalize()
	if err := next.Validate(); err != nil {
		m.mu.Unlock()
		return err
	}
	if err := m.validateActions(next); err != nil {
		m.mu.Unlock()
		return err
	}
	if err := m.repo.Save(next); err != nil {
		m.mu.Unlock()
		return fmt.Errorf("could not save settings: %w", err)
	}
	m.cfg = next
	listeners := append([]func(*storage.Config){}, m.listeners...)
	snap := clone(next)
	m.mu.Unlock()
	for _, l := range listeners {
		l(snap)
	}
	return nil
}

func profileOf(c *storage.Config, id string) (*storage.Profile, error) {
	if p := c.Profile(id); p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("profile not found")
}

func cleanName(n string) (string, error) {
	n = strings.TrimSpace(n)
	if n == "" {
		return "", errors.New("name cannot be empty")
	}
	if len(n) > 64 {
		return "", errors.New("name is too long")
	}
	return n, nil
}

// SetActive switches the active profile.
func (m *Manager) SetActive(id string) error {
	return m.mutate(func(c *storage.Config) error {
		if _, err := profileOf(c, id); err != nil {
			return err
		}
		c.ActiveProfileID = id
		return nil
	})
}

// CycleProfile activates the next profile (dir=+1) or previous (dir=-1).
func (m *Manager) CycleProfile(dir int) error {
	return m.mutate(func(c *storage.Config) error {
		n := len(c.Profiles)
		for i, p := range c.Profiles {
			if p.ID == c.ActiveProfileID {
				c.ActiveProfileID = c.Profiles[((i+dir)%n+n)%n].ID
				return nil
			}
		}
		return nil
	})
}

// Create adds a profile, empty or from a template, and returns its ID.
func (m *Manager) Create(name, templateID string) (string, error) {
	var id string
	err := m.mutate(func(c *storage.Config) error {
		if len(c.Profiles) >= 50 {
			return errors.New("too many profiles")
		}
		var p *storage.Profile
		if templateID != "" {
			t, ok := TemplateByID(templateID)
			if !ok {
				return fmt.Errorf("unknown template %q", templateID)
			}
			var err error
			if p, err = BuildProfile(t, strings.TrimSpace(name)); err != nil {
				return err
			}
		} else {
			n, err := cleanName(name)
			if err != nil {
				return err
			}
			p = &storage.Profile{ID: newID(), Name: n, Keys: map[string]*storage.KeyAssignment{}}
		}
		c.Profiles = append(c.Profiles, p)
		id = p.ID
		return nil
	})
	return id, err
}

// Rename renames a profile.
func (m *Manager) Rename(id, name string) error {
	n, err := cleanName(name)
	if err != nil {
		return err
	}
	return m.mutate(func(c *storage.Config) error {
		p, err := profileOf(c, id)
		if err != nil {
			return err
		}
		p.Name = n
		return nil
	})
}

// SetProfileHotkey sets the shortcut that activates a profile ("" clears).
func (m *Manager) SetProfileHotkey(id, hotkey string) error {
	return m.mutate(func(c *storage.Config) error {
		p, err := profileOf(c, id)
		if err != nil {
			return err
		}
		if hotkey != "" {
			ch, err := platform.ParseChord(hotkey)
			if err != nil {
				return err
			}
			hotkey = ch.String()
		}
		p.Hotkey = hotkey
		return nil
	})
}

// Duplicate copies a profile and returns the new ID.
func (m *Manager) Duplicate(id string) (string, error) {
	var nid string
	err := m.mutate(func(c *storage.Config) error {
		p, err := profileOf(c, id)
		if err != nil {
			return err
		}
		cp := clone(&storage.Config{Profiles: []*storage.Profile{p}}).Profiles[0]
		cp.ID = newID()
		cp.Hotkey = ""
		name := p.Name + " copy"
		if len(name) > 64 {
			name = name[:64]
		}
		cp.Name = name
		c.Profiles = append(c.Profiles, cp)
		nid = cp.ID
		return nil
	})
	return nid, err
}

// Delete removes a profile (never the last one).
func (m *Manager) Delete(id string) error {
	return m.mutate(func(c *storage.Config) error {
		if len(c.Profiles) <= 1 {
			return errors.New("you need at least one profile")
		}
		for i, p := range c.Profiles {
			if p.ID == id {
				c.Profiles = append(c.Profiles[:i], c.Profiles[i+1:]...)
				if c.ActiveProfileID == id {
					c.ActiveProfileID = c.Profiles[0].ID
				}
				return nil
			}
		}
		return errors.New("profile not found")
	})
}

// AssignKey sets a key's assignment.
func (m *Manager) AssignKey(profileID, key string, a storage.KeyAssignment) error {
	if !storage.ValidKey(key) {
		return fmt.Errorf("invalid key %q", key)
	}
	a.Name = strings.TrimSpace(a.Name)
	for i := range a.Steps {
		if a.Steps[i].ID == "" {
			a.Steps[i].ID = newID()
		}
		if a.Steps[i].Config == nil {
			a.Steps[i].Config = map[string]any{}
		}
	}
	if a.Name == "" && len(a.Steps) > 0 {
		a.Name = a.Steps[0].Name
	}
	if err := m.ValidateAssignment(a); err != nil {
		return err
	}
	return m.mutate(func(c *storage.Config) error {
		p, err := profileOf(c, profileID)
		if err != nil {
			return err
		}
		p.Keys[key] = &a
		return nil
	})
}

// ClearKey removes a key's assignment.
func (m *Manager) ClearKey(profileID, key string) error {
	return m.mutate(func(c *storage.Config) error {
		p, err := profileOf(c, profileID)
		if err != nil {
			return err
		}
		delete(p.Keys, key)
		return nil
	})
}

// SwapKeys exchanges two keys' assignments (either may be empty).
func (m *Manager) SwapKeys(profileID, a, b string) error {
	if !storage.ValidKey(a) || !storage.ValidKey(b) {
		return errors.New("invalid key")
	}
	return m.mutate(func(c *storage.Config) error {
		p, err := profileOf(c, profileID)
		if err != nil {
			return err
		}
		ka, kb := p.Keys[a], p.Keys[b]
		delete(p.Keys, a)
		delete(p.Keys, b)
		if ka != nil {
			p.Keys[b] = ka
		}
		if kb != nil {
			p.Keys[a] = kb
		}
		return nil
	})
}

// CopyKey duplicates one key's assignment onto another key.
func (m *Manager) CopyKey(profileID, from, to string) error {
	if !storage.ValidKey(from) || !storage.ValidKey(to) {
		return errors.New("invalid key")
	}
	return m.mutate(func(c *storage.Config) error {
		p, err := profileOf(c, profileID)
		if err != nil {
			return err
		}
		src := p.Keys[from]
		if src == nil {
			return errors.New("nothing to duplicate")
		}
		cp := clone(&storage.Config{Profiles: []*storage.Profile{{Keys: map[string]*storage.KeyAssignment{"1": src}}}}).Profiles[0].Keys["1"]
		for i := range cp.Steps {
			cp.Steps[i].ID = newID()
		}
		p.Keys[to] = cp
		return nil
	})
}

// ApproveKey clears the review flag on all steps of a key.
func (m *Manager) ApproveKey(profileID, key string) error {
	return m.mutate(func(c *storage.Config) error {
		p, err := profileOf(c, profileID)
		if err != nil {
			return err
		}
		a := p.Keys[key]
		if a == nil {
			return errors.New("key is not assigned")
		}
		for i := range a.Steps {
			a.Steps[i].NeedsReview = false
		}
		return nil
	})
}

// UpdateSettings replaces application settings after validating hotkeys.
func (m *Manager) UpdateSettings(s storage.Settings) error {
	k := s.Keyboard
	for _, h := range []string{k.ToggleHotkey, k.BypassHotkey, k.EmergencyHotkey, k.OverlayHotkey} {
		if h == "" {
			continue
		}
		if _, err := platform.ParseChord(h); err != nil {
			return err
		}
	}
	return m.mutate(func(c *storage.Config) error {
		c.Settings = s
		return nil
	})
}

// ResetSettings restores default preferences, keeping profiles.
func (m *Manager) ResetSettings() error {
	return m.mutate(func(c *storage.Config) error {
		c.Settings = storage.DefaultSettings()
		return nil
	})
}

// SetShortcutsEnabled toggles shortcut mode (persisted).
func (m *Manager) SetShortcutsEnabled(on bool) error {
	return m.mutate(func(c *storage.Config) error {
		c.ShortcutsEnabled = on
		return nil
	})
}

// CompleteOnboarding records onboarding and the chosen profile.
func (m *Manager) CompleteOnboarding(profileID string) error {
	return m.mutate(func(c *storage.Config) error {
		if profileID != "" {
			if _, err := profileOf(c, profileID); err != nil {
				return err
			}
			c.ActiveProfileID = profileID
		}
		c.Onboarded = true
		return nil
	})
}

// exportDoc is the profile exchange format.
type exportDoc struct {
	Format        string             `json:"format"`
	SchemaVersion int                `json:"schemaVersion"`
	Profiles      []*storage.Profile `json:"profiles"`
}

const exportFormat = "numdeck-profiles"

// Export serialises the given profiles (all if ids is empty).
func (m *Manager) Export(ids []string) ([]byte, error) {
	c := m.Snapshot()
	doc := exportDoc{Format: exportFormat, SchemaVersion: storage.SchemaVersion}
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	for _, p := range c.Profiles {
		if len(want) == 0 || want[p.ID] {
			doc.Profiles = append(doc.Profiles, p)
		}
	}
	if len(doc.Profiles) == 0 {
		return nil, errors.New("no profiles selected")
	}
	return json.MarshalIndent(doc, "", "  ")
}

// ImportReport summarises an import.
type ImportReport struct {
	Imported    []string `json:"imported"`
	NeedsReview int      `json:"needsReview"`
	Errors      []string `json:"errors"`
}

// MaxImportBytes bounds import file size.
const MaxImportBytes = 2 << 20

// Import adds profiles from an export file. Profiles get new IDs. Every step
// that runs commands or scripts is marked NeedsReview and will not execute
// until the user approves it.
func (m *Manager) Import(data []byte) (ImportReport, error) {
	var rep ImportReport
	if len(data) > MaxImportBytes {
		return rep, errors.New("file is too large to be a NumDeck profile export")
	}
	var doc exportDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return rep, fmt.Errorf("not a valid profile file: %w", err)
	}
	if doc.Format != exportFormat {
		return rep, errors.New("not a NumDeck profile export")
	}
	if doc.SchemaVersion > storage.SchemaVersion {
		return rep, errors.New("this file was made by a newer NumDeck")
	}
	if doc.SchemaVersion < storage.SchemaVersion {
		// Reuse config migrations by wrapping the profiles in a config doc.
		wrapped, _ := json.Marshal(map[string]any{"schemaVersion": doc.SchemaVersion, "profiles": json.RawMessage(mustRaw(data))})
		up, _, err := storage.Migrate(wrapped)
		if err != nil {
			return rep, err
		}
		var c storage.Config
		if err := json.Unmarshal(up, &c); err != nil {
			return rep, err
		}
		doc.Profiles = c.Profiles
	}
	var ok []*storage.Profile
	for _, p := range doc.Profiles {
		if p == nil {
			continue
		}
		name := p.Name
		p.ID = newID()
		if p.Keys == nil {
			p.Keys = map[string]*storage.KeyAssignment{}
		}
		if err := p.Validate(); err != nil {
			rep.Errors = append(rep.Errors, err.Error())
			continue
		}
		bad := false
		for k, a := range p.Keys {
			for i := range a.Steps {
				a.Steps[i].ID = newID()
				if a.Steps[i].Config == nil {
					a.Steps[i].Config = map[string]any{}
				}
				if m.reg.Dangerous(a.Steps[i].Type) {
					a.Steps[i].NeedsReview = true
					rep.NeedsReview++
				}
			}
			if err := m.ValidateAssignment(*a); err != nil {
				rep.Errors = append(rep.Errors, fmt.Sprintf("%s key %s: %v", name, k, err))
				bad = true
			}
		}
		if p.Hotkey != "" {
			if _, err := platform.ParseChord(p.Hotkey); err != nil {
				p.Hotkey = ""
			}
		}
		if bad {
			continue
		}
		ok = append(ok, p)
		rep.Imported = append(rep.Imported, name)
	}
	if len(ok) == 0 {
		if len(rep.Errors) == 0 {
			rep.Errors = append(rep.Errors, "the file contains no profiles")
		}
		return rep, errors.New("nothing was imported")
	}
	err := m.mutate(func(c *storage.Config) error {
		existing := map[string]bool{}
		for _, p := range c.Profiles {
			existing[p.Name] = true
		}
		for _, p := range ok {
			base := p.Name
			for i := 2; existing[p.Name]; i++ {
				p.Name = fmt.Sprintf("%s (%d)", base, i)
			}
			existing[p.Name] = true
			c.Profiles = append(c.Profiles, p)
		}
		return nil
	})
	return rep, err
}

func mustRaw(data []byte) []byte {
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(data, &raw)
	if p, ok := raw["profiles"]; ok {
		return p
	}
	return []byte("[]")
}
