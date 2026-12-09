package profiles

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"numdeck/internal/actions"
	"numdeck/internal/platform"
	"numdeck/internal/storage"
)

func newManager(t *testing.T) (*Manager, string) {
	t.Helper()
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, err := storage.NewRepository(dir, log)
	if err != nil {
		t.Fatal(err)
	}
	m, warn := New(repo, actions.NewDefaultRegistry(), log)
	if warn != "" {
		t.Fatalf("unexpected warning: %s", warn)
	}
	return m, dir
}

func TestDefaultConfigValid(t *testing.T) {
	m, dir := newManager(t)
	c := m.Snapshot()
	if len(c.Profiles) != len(Templates()) {
		t.Fatalf("profiles=%d", len(c.Profiles))
	}
	for _, p := range c.Profiles {
		if len(p.Keys) != 9 {
			t.Fatalf("%s has %d keys", p.Name, len(p.Keys))
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatal("config not saved on first run")
	}
}

func TestPersistAcrossRestart(t *testing.T) {
	m, dir := newManager(t)
	id, err := m.Create("Mine", "")
	if err != nil {
		t.Fatal(err)
	}
	a := storage.KeyAssignment{Name: "Docs", Steps: []storage.ActionInstance{{Type: actions.TypeOpenURL, Config: map[string]any{"url": "https://go.dev"}}}}
	if err := m.AssignKey(id, "5", a); err != nil {
		t.Fatal(err)
	}
	if err := m.SetActive(id); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, _ := storage.NewRepository(dir, log)
	m2, _ := New(repo, actions.NewDefaultRegistry(), log)
	c := m2.Snapshot()
	if c.ActiveProfileID != id || c.Active().Keys["5"].Name != "Docs" {
		t.Fatalf("not persisted: active=%s", c.ActiveProfileID)
	}
}

func TestInvalidAssignmentRejectedAndStateUnchanged(t *testing.T) {
	m, _ := newManager(t)
	before := m.Snapshot()
	pid := before.Profiles[0].ID
	bad := storage.KeyAssignment{Name: "x", Steps: []storage.ActionInstance{{Type: actions.TypeOpenURL, Config: map[string]any{"url": "javascript:alert(1)"}}}}
	if err := m.AssignKey(pid, "1", bad); err == nil {
		t.Fatal("javascript: URL accepted")
	}
	if err := m.AssignKey(pid, "0", bad); err == nil {
		t.Fatal("key 0 accepted")
	}
	if err := m.AssignKey(pid, "1", storage.KeyAssignment{Steps: []storage.ActionInstance{{Type: "nope"}}}); err == nil {
		t.Fatal("unknown type accepted")
	}
	after := m.Snapshot()
	if after.Profiles[0].Keys["1"].Name != before.Profiles[0].Keys["1"].Name {
		t.Fatal("failed change modified state")
	}
}

func TestSwapCopyClear(t *testing.T) {
	m, _ := newManager(t)
	c := m.Snapshot()
	p := c.Profiles[0]
	n7, n8 := p.Keys["7"].Name, p.Keys["8"].Name
	if err := m.SwapKeys(p.ID, "7", "8"); err != nil {
		t.Fatal(err)
	}
	if err := m.ClearKey(p.ID, "9"); err != nil {
		t.Fatal(err)
	}
	if err := m.SwapKeys(p.ID, "9", "1"); err != nil { // swap with empty
		t.Fatal(err)
	}
	if err := m.CopyKey(p.ID, "7", "1"); err != nil {
		t.Fatal(err)
	}
	q := m.Snapshot().Profiles[0]
	if q.Keys["7"].Name != n8 || q.Keys["8"].Name != n7 || q.Keys["1"].Name != n8 || q.Keys["9"] == nil {
		t.Fatalf("unexpected keys: %+v", q.Keys)
	}
	if q.Keys["1"].Steps[0].ID == q.Keys["7"].Steps[0].ID {
		t.Fatal("copied step shares ID")
	}
}

func TestProfileLifecycle(t *testing.T) {
	m, _ := newManager(t)
	c := m.Snapshot()
	dup, err := m.Duplicate(c.Profiles[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Rename(dup, "Renamed"); err != nil {
		t.Fatal(err)
	}
	if err := m.SetProfileHotkey(dup, "ctrl+alt+1"); err != nil {
		t.Fatal(err)
	}
	if got := m.Snapshot().Profile(dup); got.Name != "Renamed" || got.Hotkey != "Ctrl+Alt+1" {
		t.Fatalf("got %+v", got)
	}
	if err := m.SetActive(dup); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(dup); err != nil {
		t.Fatal(err)
	}
	if m.Snapshot().ActiveProfileID == dup {
		t.Fatal("active profile not reset after delete")
	}
	for _, p := range m.Snapshot().Profiles[1:] {
		_ = m.Delete(p.ID)
	}
	if err := m.Delete(m.Snapshot().Profiles[0].ID); err == nil {
		t.Fatal("deleted the last profile")
	}
}

func TestExportImportMarksCommandsForReview(t *testing.T) {
	m, _ := newManager(t)
	pid, _ := m.Create("Scripts", "")
	cmd := storage.KeyAssignment{Name: "Build", Steps: []storage.ActionInstance{
		{Type: actions.TypeRunCommand, Config: map[string]any{"shell": "cmd", "command": "echo hi"}}}}
	if err := m.AssignKey(pid, "1", cmd); err != nil {
		t.Fatal(err)
	}
	data, err := m.Export([]string{pid})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := m.Import(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Imported) != 1 || rep.NeedsReview != 1 {
		t.Fatalf("report %+v", rep)
	}
	c := m.Snapshot()
	imp := c.Profiles[len(c.Profiles)-1]
	if imp.Name != "Scripts (2)" || imp.ID == pid || !imp.Keys["1"].Steps[0].NeedsReview {
		t.Fatalf("imported %+v", imp)
	}
	if err := m.ApproveKey(imp.ID, "1"); err != nil {
		t.Fatal(err)
	}
	if m.Snapshot().Profile(imp.ID).Keys["1"].Steps[0].NeedsReview {
		t.Fatal("approve did not clear flag")
	}
}

func TestImportRejectsGarbage(t *testing.T) {
	m, _ := newManager(t)
	for _, in := range []string{`{}`, `not json`, `{"format":"numdeck-profiles","schemaVersion":99,"profiles":[]}`,
		`{"format":"numdeck-profiles","schemaVersion":2,"profiles":[{"name":"x","keys":{"12":{"steps":[{"type":"wait","config":{"ms":1}}]}}}]}`} {
		if _, err := m.Import([]byte(in)); err == nil {
			t.Fatalf("accepted %s", in)
		}
	}
}

func TestImportV1Migrates(t *testing.T) {
	m, _ := newManager(t)
	v1 := map[string]any{"format": "numdeck-profiles", "schemaVersion": 1, "profiles": []any{
		map[string]any{"name": "Old", "keys": map[string]any{"5": map[string]any{"name": "Wait", "action": map[string]any{"type": "wait", "config": map[string]any{"ms": 10}}}}},
	}}
	data, _ := json.Marshal(v1)
	rep, err := m.Import(data)
	if err != nil || len(rep.Imported) != 1 {
		t.Fatalf("rep=%+v err=%v", rep, err)
	}
}

func TestConcurrentMutations(t *testing.T) {
	m, _ := newManager(t)
	pid := m.Snapshot().Profiles[0].ID
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := string(rune('1' + i%9))
			_ = m.AssignKey(pid, key, storage.KeyAssignment{Name: "w", Steps: []storage.ActionInstance{{Type: actions.TypeWait, Config: map[string]any{"ms": 1.0}}}})
			_ = m.Snapshot()
		}(i)
	}
	wg.Wait()
	if err := m.Snapshot().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestCorruptConfigRecovery(t *testing.T) {
	m, dir := newManager(t)
	pid, _ := m.Create("Keep me", "")
	_ = m.Rename(pid, "Keep me 2") // second save creates backup holding "Keep me"
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo, _ := storage.NewRepository(dir, log)
	m2, warn := New(repo, actions.NewDefaultRegistry(), log)
	if warn == "" || m2.Snapshot().Profile(pid) == nil {
		t.Fatalf("backup not restored, warn=%q", warn)
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "config.corrupt-*.json"))
	if len(matches) != 1 {
		t.Fatal("corrupt file not preserved")
	}
}

// Every template, on both systems, must use only presets that exist there and
// produce steps that validate and are available on that OS.
func TestTemplatesPerOS(t *testing.T) {
	prev := platform.Current
	defer func() { platform.Current = prev }()
	for _, osName := range []string{platform.Windows, platform.MacOS} {
		platform.Current = osName
		reg := actions.NewDefaultRegistry()
		avail := map[string]bool{}
		for _, p := range actions.PresetsFor(osName) {
			avail[p.ID] = true
		}
		for _, tpl := range TemplatesFor(osName) {
			for key, id := range tpl.Keys {
				if id != "@start-work" && !avail[id] {
					t.Errorf("%s/%s key %s uses %s, not available there", osName, tpl.ID, key, id)
				}
			}
			p, err := BuildProfile(tpl, "")
			if err != nil {
				t.Fatal(err)
			}
			for key, a := range p.Keys {
				for _, s := range a.Steps {
					if err := reg.Validate(s.Type, actions.Cfg(s.Config)); err != nil {
						t.Errorf("%s/%s key %s: %v", osName, tpl.ID, key, err)
					}
					if osName == platform.MacOS {
						if path, _ := s.Config["path"].(string); path == "wt.exe" || path == "code" {
							t.Errorf("mac template %s uses %s", tpl.ID, path)
						}
					}
				}
			}
		}
	}
}
