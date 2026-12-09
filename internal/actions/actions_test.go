package actions

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"numdeck/internal/platform"
	"numdeck/internal/storage"
)

// recPlatform records calls instead of touching the OS.
type recPlatform struct {
	mu     sync.Mutex
	opened []string
	chords []string
	typed  []string
	clip   string
	locked bool
	build  uint32
	os     string // "" = Windows
}

func (p *recPlatform) OS() string {
	if p.os == "" {
		return platform.Windows
	}
	return p.os
}

// The existing tests describe Windows behaviour; macOS tests switch
// platform.Current themselves.
func TestMain(m *testing.M) {
	platform.Current = platform.Windows
	os.Exit(m.Run())
}

func (p *recPlatform) ShellOpen(t, a, d string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.opened = append(p.opened, t+"|"+a)
	return nil
}
func (p *recPlatform) SendChord(c platform.Chord) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.chords = append(p.chords, c.String())
	return nil
}
func (p *recPlatform) TypeText(s string) error            { p.typed = append(p.typed, s); return nil }
func (p *recPlatform) SetClipboardText(s string) error    { p.clip = s; return nil }
func (p *recPlatform) LockWorkstation() error             { p.locked = true; return nil }
func (p *recPlatform) PrepareCmd(*exec.Cmd, bool, string) {}
func (p *recPlatform) OSBuild() uint32                    { return p.build }
func (p *recPlatform) ListApps() ([]platform.App, error)  { return nil, nil }
func (p *recPlatform) ExpandEnv(s string) string          { return s }

func newExec(p platform.Platform) *Executor {
	return NewExecutor(NewDefaultRegistry(), &Env{Platform: p, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

func run(x *Executor, t string, cfg map[string]any) Result {
	return x.Run(context.Background(), storage.ActionInstance{Type: t, Config: cfg})
}

func TestAllMetaComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, m := range NewDefaultRegistry().List() {
		if m.Type == "" || m.Name == "" || m.Description == "" || m.Category == "" || m.Icon == "" {
			t.Fatalf("incomplete meta %+v", m)
		}
		if seen[m.Type] {
			t.Fatalf("duplicate %s", m.Type)
		}
		seen[m.Type] = true
	}
}

func TestPresetsValidate(t *testing.T) {
	reg := NewDefaultRegistry()
	ids := map[string]bool{}
	for _, p := range Presets() {
		if ids[p.ID] {
			t.Fatalf("duplicate preset id %s", p.ID)
		}
		ids[p.ID] = true
		var firstErr error
		for _, s := range p.Steps {
			if err := reg.Validate(s.Type, Cfg(s.Config)); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		if !p.NeedsSetup && firstErr != nil {
			t.Fatalf("preset %s invalid: %v", p.ID, firstErr)
		}
	}
}

func TestValidation(t *testing.T) {
	reg := NewDefaultRegistry()
	bad := []struct {
		t   string
		cfg Cfg
	}{
		{TypeOpenURL, Cfg{"url": "javascript:alert(1)"}},
		{TypeOpenURL, Cfg{"url": "file:///C:/x"}},
		{TypeOpenURL, Cfg{"url": "notaurl"}},
		{TypeOpenURL, Cfg{"url": "https://x", "extra": 1}},
		{TypeHotkey, Cfg{"keys": "Ctrl+Nope"}},
		{TypeWait, Cfg{"ms": -1.0}},
		{TypeWait, Cfg{"ms": "abc"}},
		{TypeMedia, Cfg{"key": "explode"}},
		{TypeRunCommand, Cfg{"shell": "fish", "command": "ls"}},
		{TypeLaunchApp, Cfg{"path": "x", "args": `"unclosed`}},
		{TypeAIVoice, Cfg{}},
		{"nope", Cfg{}},
	}
	for _, b := range bad {
		if err := reg.Validate(b.t, b.cfg); err == nil {
			t.Fatalf("%s %v accepted", b.t, b.cfg)
		}
	}
	if err := reg.Validate(TypeOpenURL, Cfg{"url": "ms-settings:display"}); err != nil {
		t.Fatal(err)
	}
}

func TestExecutionThroughPlatform(t *testing.T) {
	p := &recPlatform{build: 22631}
	x := newExec(p)
	if r := run(x, TypeOpenURL, map[string]any{"url": "https://meet.google.com/new"}); r.Status != StatusLaunched {
		t.Fatalf("%+v", r)
	}
	if r := run(x, TypeHotkey, map[string]any{"keys": "ctrl+shift+esc"}); r.Status != StatusCompleted {
		t.Fatalf("%+v", r)
	}
	run(x, TypeSystem, map[string]any{"op": "task_view"})
	run(x, TypeSystem, map[string]any{"op": "lock"})
	run(x, TypeMedia, map[string]any{"key": "volume_up", "repeat": 3.0})
	run(x, TypeTypeText, map[string]any{"text": "hello", "method": "paste"})
	if len(p.opened) != 1 || p.chords[0] != "Ctrl+Shift+Esc" || p.chords[1] != "Win+Tab" || !p.locked {
		t.Fatalf("opened=%v chords=%v locked=%v", p.opened, p.chords, p.locked)
	}
	if p.clip != "hello" || p.chords[len(p.chords)-1] != "Ctrl+V" {
		t.Fatalf("paste failed: clip=%q chords=%v", p.clip, p.chords)
	}
	vol := 0
	for _, c := range p.chords {
		if c == "VolumeUp" {
			vol++
		}
	}
	if vol != 3 {
		t.Fatalf("volume presses=%d", vol)
	}
}

func TestWindows11OnlyActionUnavailableOnWin10(t *testing.T) {
	x := newExec(&recPlatform{build: 19045})
	if r := run(x, TypeSystem, map[string]any{"op": "mic_toggle"}); r.Status != StatusFailed {
		t.Fatalf("%+v", r)
	}
	p := &recPlatform{build: 19045}
	x = newExec(p)
	run(x, TypeSystem, map[string]any{"op": "notifications"})
	if p.chords[0] != "Win+A" {
		t.Fatalf("Windows 10 notifications sent %v", p.chords)
	}
}

func TestNeedsReviewBlocksExecution(t *testing.T) {
	p := &recPlatform{}
	x := newExec(p)
	r := x.Run(context.Background(), storage.ActionInstance{Type: TypeOpenURL, NeedsReview: true, Config: map[string]any{"url": "https://x.y"}})
	if r.Status != StatusFailed || len(p.opened) != 0 {
		t.Fatal("reviewed action executed")
	}
}

func TestMissingProgram(t *testing.T) {
	x := newExec(&recPlatform{})
	r := run(x, TypeLaunchApp, map[string]any{"path": "/definitely/missing/app.exe"})
	if r.Status != StatusFailed || r.Message == "" {
		t.Fatalf("%+v", r)
	}
}

func TestCancelledWait(t *testing.T) {
	x := newExec(&recPlatform{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := x.Run(ctx, storage.ActionInstance{Type: TypeWait, Config: map[string]any{"ms": 1000.0}})
	if r.Status != StatusCancelled {
		t.Fatalf("%+v", r)
	}
}

func TestSplitAndQuoteArgs(t *testing.T) {
	got, err := SplitArgs(`"C:\My Project" --port 3000 "a \"q\""`)
	if err != nil || len(got) != 4 || got[0] != `C:\My Project` || got[3] != `a "q"` {
		t.Fatalf("%q %v", got, err)
	}
	if q := QuoteArg(`C:\My Dir\`); q != `"C:\My Dir\\"` {
		t.Fatalf("quote %s", q)
	}
	if q := QuoteArg(`plain`); q != `plain` {
		t.Fatal(q)
	}
}

func withOS(t *testing.T, os string) {
	prev := platform.Current
	platform.Current = os
	t.Cleanup(func() { platform.Current = prev })
}

func TestMacMetadata(t *testing.T) {
	withOS(t, platform.MacOS)
	reg := NewDefaultRegistry()
	var shell Field
	for _, m := range reg.List() {
		if m.Type == TypeRunCommand {
			shell = m.Fields[0]
		}
		if strings.Contains(m.Description, "Windows") && m.Type != TypeAIVoice {
			t.Errorf("%s description mentions Windows on macOS: %s", m.Type, m.Description)
		}
	}
	if shell.Default != "zsh" {
		t.Fatalf("default shell on macOS = %v", shell.Default)
	}
	// Windows-only choices stay valid so profiles from Windows still load.
	if err := reg.Validate(TypeRunCommand, Cfg{"shell": "cmd", "command": "dir"}); err != nil {
		t.Fatal(err)
	}
	labels := map[string]string{}
	for _, o := range systemOptions() {
		if o.OS != platform.Windows {
			labels[o.Value] = o.Label
		}
	}
	if labels["task_view"] != "Mission Control" || labels["search"] != "Spotlight" || labels["file_explorer"] != "Finder" {
		t.Fatalf("mac labels %v", labels)
	}
	if _, ok := labels["clipboard_history"]; ok {
		t.Fatal("clipboard history has no macOS equivalent")
	}
}

func TestMacExecution(t *testing.T) {
	withOS(t, platform.MacOS)
	p := &recPlatform{os: platform.MacOS, build: 15}
	x := newExec(p)
	for _, op := range []string{"search", "screenshot", "desktop_next", "lock", "file_explorer", "settings"} {
		if r := run(x, TypeSystem, map[string]any{"op": op}); r.Status == StatusFailed {
			t.Fatalf("%s: %+v", op, r)
		}
	}
	run(x, TypeTypeText, map[string]any{"text": "hi", "method": "paste"})
	want := []string{"Win+Space", "Shift+Win+3", "Ctrl+Right", "Win+V"}
	if strings.Join(p.chords, ",") != strings.Join(want, ",") || !p.locked {
		t.Fatalf("chords %v locked %v", p.chords, p.locked)
	}
	if len(p.opened) != 2 || p.opened[0] != "Finder|" || p.opened[1] != "x-apple.systempreferences:|" {
		t.Fatalf("opened %v", p.opened)
	}
	// Windows-only settings fail with a clear message instead of doing nothing.
	for _, c := range []struct {
		t   string
		cfg map[string]any
	}{
		{TypeSystem, map[string]any{"op": "clipboard_history"}},
		{TypeRunCommand, map[string]any{"shell": "cmd", "command": "dir"}},
		{TypeMedia, map[string]any{"key": "stop"}},
		{TypeAIVoice, map[string]any{"voiceTyping": true}},
	} {
		r := run(x, c.t, c.cfg)
		if r.Status != StatusFailed || !strings.Contains(r.Message, "macOS") && !strings.Contains(r.Message, "Windows") {
			t.Fatalf("%s %v: %+v", c.t, c.cfg, r)
		}
	}
}

func TestMacCommandRuns(t *testing.T) {
	withOS(t, platform.MacOS)
	if platform.Current != platform.MacOS || os.Getenv("PATH") == "" {
		t.Skip()
	}
	if _, err := os.Stat("/bin/zsh"); err != nil {
		t.Skip("not a Mac")
	}
	x := newExec(&recPlatform{os: platform.MacOS})
	r := run(x, TypeRunCommand, map[string]any{"shell": "zsh", "command": "echo numdeck-$((6*7))", "wait": true, "timeoutSec": 10.0})
	if r.Status != StatusCompleted || r.Output != "numdeck-42" {
		t.Fatalf("%+v", r)
	}
}

func TestMacPresets(t *testing.T) {
	withOS(t, platform.MacOS)
	reg := NewDefaultRegistry()
	env := &Env{Platform: &recPlatform{os: platform.MacOS, build: 15}}
	ids := map[string]bool{}
	for _, p := range PresetsFor(platform.MacOS) {
		ids[p.ID] = true
		if p.OS == platform.Windows {
			t.Fatalf("%s is Windows-only", p.ID)
		}
		for _, s := range p.Steps {
			if strings.Contains(p.Description, "Windows") || strings.Contains(p.Description, "Win+") {
				t.Errorf("%s description is Windows-specific: %s", p.ID, p.Description)
			}
			if p.NeedsSetup {
				continue
			}
			if err := reg.Validate(s.Type, Cfg(s.Config)); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
			if s.Type == TypeSystem || s.Type == TypeRunCommand || s.Type == TypeMedia || s.Type == TypeAIVoice {
				h, _ := reg.Get(s.Type)
				if err := h.Available(env, Cfg(s.Config)); err != nil {
					t.Errorf("%s not available on macOS: %v", p.ID, err)
				}
			}
		}
	}
	for _, want := range []string{"meet", "chatgpt", "finder", "mission-control", "spotlight", "vscode-mac", "play-pause"} {
		if !ids[want] {
			t.Errorf("missing %s on macOS", want)
		}
	}
	for _, p := range PresetsFor(platform.Windows) {
		if p.OS == platform.MacOS {
			t.Fatalf("%s leaked into Windows", p.ID)
		}
	}
}
