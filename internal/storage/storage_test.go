package storage

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func cfg() *Config {
	c := &Config{SchemaVersion: SchemaVersion, Settings: DefaultSettings(),
		Profiles: []*Profile{{ID: "a", Name: "A", Keys: map[string]*KeyAssignment{
			"5": {Name: "w", Steps: []ActionInstance{{Type: "wait", Config: map[string]any{"ms": 1.0}}}}}}}}
	c.Normalize()
	return c
}

func TestMigrateV1(t *testing.T) {
	v1 := `{"profiles":[{"id":"a","name":"A","keys":{"5":{"name":"w","action":{"type":"wait","config":{"ms":1}}}}}]}`
	out, changed, err := Migrate([]byte(v1))
	if err != nil || !changed {
		t.Fatal(err)
	}
	var c Config
	if err := json.Unmarshal(out, &c); err != nil {
		t.Fatal(err)
	}
	if c.SchemaVersion != SchemaVersion || len(c.Profiles[0].Keys["5"].Steps) != 1 {
		t.Fatalf("%s", out)
	}
	if _, _, err := Migrate([]byte(`{"schemaVersion":99}`)); err == nil {
		t.Fatal("future schema accepted")
	}
}

func TestMigrateV2toV3(t *testing.T) {
	v2 := `{"schemaVersion":2,"profiles":[],"settings":{"overlay":{"enabled":true,"showOnActivate":true,"opacity":0.8}}}`
	out, changed, err := Migrate([]byte(v2))
	if err != nil || !changed {
		t.Fatal(err)
	}
	var c Config
	if err := json.Unmarshal(out, &c); err != nil {
		t.Fatal(err)
	}
	o := c.Settings.Overlay
	if c.SchemaVersion != SchemaVersion || o.ShowOnActivate || !o.Dock || o.DockEdge != "right" || o.DockOffset != 0.5 || o.Scale != 1 || o.Opacity != 0.8 {
		t.Fatalf("%+v", o)
	}
}

func TestMigrateV3toV4(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
	}{{`0.94`, 0.5}, {`0.7`, 0.7}} {
		v3 := `{"schemaVersion":3,"profiles":[],"settings":{"overlay":{"enabled":true,"opacity":` + tc.in + `}}}`
		out, changed, err := Migrate([]byte(v3))
		if err != nil || !changed {
			t.Fatal(err)
		}
		var c Config
		if err := json.Unmarshal(out, &c); err != nil {
			t.Fatal(err)
		}
		o := c.Settings.Overlay
		if c.SchemaVersion != 4 || !o.ClickThrough || !o.HideIconWithWindow || o.Opacity != tc.want {
			t.Fatalf("opacity %s: %+v", tc.in, o)
		}
	}
	d := DefaultSettings().Overlay
	if d.Opacity != 0.5 || !d.ClickThrough || !d.HideIconWithWindow {
		t.Fatalf("defaults: %+v", d)
	}
}

func TestNormalizeDock(t *testing.T) {
	c := cfg()
	o := &c.Settings.Overlay
	o.DockEdge, o.DockOffset, o.Scale, o.DockMonitor = "middle", 3, 9, -4
	c.Normalize()
	if o.DockEdge != "right" || o.DockOffset != 0.5 || o.Scale != 1 || o.DockMonitor != 0 {
		t.Fatalf("%+v", *o)
	}
	o.DockEdge, o.DockOffset, o.Scale = "top", 0.2, 1.4
	c.Normalize()
	if o.DockEdge != "top" || o.DockOffset != 0.2 || o.Scale != 1.4 {
		t.Fatalf("%+v", *o)
	}
}

func TestNormalizeClamps(t *testing.T) {
	c := cfg()
	c.Settings.Overlay.Opacity = 5
	c.Settings.Overlay.Position = "moon"
	c.Settings.Keyboard.ActivationMode = "?"
	c.Settings.Theme = "neon"
	c.ActiveProfileID = "missing"
	c.Normalize()
	if c.Settings.Overlay.Opacity != DefaultSettings().Overlay.Opacity || c.Settings.Overlay.Position != "bottom-right" ||
		c.Settings.Keyboard.ActivationMode != "numlock" || c.Settings.Theme != "dark" || c.ActiveProfileID != "a" {
		t.Fatalf("%+v", c.Settings)
	}
}

func TestValidate(t *testing.T) {
	c := cfg()
	c.Profiles[0].Keys["10"] = c.Profiles[0].Keys["5"]
	if c.Validate() == nil {
		t.Fatal("key 10 accepted")
	}
	c = cfg()
	c.Profiles = append(c.Profiles, &Profile{ID: "a", Name: "dup"})
	if c.Validate() == nil {
		t.Fatal("duplicate id accepted")
	}
	c = cfg()
	c.Profiles[0].Keys["5"].Steps = nil
	if c.Validate() == nil {
		t.Fatal("empty steps accepted")
	}
}

func TestSaveLoadBackupAtomic(t *testing.T) {
	dir := t.TempDir()
	r, _ := NewRepository(dir, slog.New(slog.NewTextHandler(io.Discard, nil)))
	c := cfg()
	if err := r.Save(c); err != nil {
		t.Fatal(err)
	}
	c.Profiles[0].Name = "B"
	if err := r.Save(c); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.backup.json")); err != nil {
		t.Fatal("no backup")
	}
	res := r.Load(func() *Config { t.Fatal("defaults used"); return nil })
	if res.Source != "file" || res.Config.Profiles[0].Name != "B" {
		t.Fatalf("%+v", res)
	}
	left, _ := filepath.Glob(filepath.Join(dir, ".tmp-*"))
	if len(left) != 0 {
		t.Fatal("temp files left behind")
	}
	bad := cfg()
	bad.Profiles = nil
	if r.Save(bad) == nil {
		t.Fatal("invalid config saved")
	}
}

func TestLoadDefaultsWhenBothBroken(t *testing.T) {
	dir := t.TempDir()
	r, _ := NewRepository(dir, slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"schemaVersion":2,"profiles":[]}`), 0o600)
	os.WriteFile(filepath.Join(dir, "config.backup.json"), []byte(`garbage`), 0o600)
	res := r.Load(cfg)
	if res.Source != "defaults" || res.Warning == "" {
		t.Fatalf("%+v", res)
	}
}
