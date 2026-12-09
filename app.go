package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"numdeck/internal/actions"
	"numdeck/internal/appinfo"
	"numdeck/internal/keyboard"
	"numdeck/internal/overlay"
	"numdeck/internal/platform"
	"numdeck/internal/platform/win32"
	"numdeck/internal/profiles"
	"numdeck/internal/startup"
	"numdeck/internal/storage"
	"numdeck/internal/tray"
	"numdeck/internal/workflows"
)

// Event names emitted to the frontend.
const (
	evState   = "state"   // full AppState after any change
	evNumLock = "numlock" // bool
	evMode    = "mode"    // bool: shortcut mode active
	evKey     = "key"     // KeyEvent
	evRun     = "run"     // workflows.Event (started/step/finished/rejected)
	evProfile = "profile" // active profile ID
	evNav     = "navigate"
)

// App is bound to the frontend. Exported methods become typed JS functions.
type App struct {
	ctx     context.Context
	log     *slog.Logger
	logFile string
	dataDir string

	reg  *actions.Registry
	exec *actions.Executor
	mgr  *profiles.Manager
	wf   *workflows.Engine
	plat platform.Platform

	loop    *win32.Loop
	sig     *keyboard.Signals
	eng     *keyboard.Engine
	hook    *keyboard.Hook
	hotkeys *keyboard.Hotkeys
	ov      *overlay.Overlay
	tray    *tray.Tray

	cur atomic.Pointer[storage.Config]

	mu           sync.Mutex
	hotkeyErrors map[string]string
	hotkeySig    string
	nativeError  string
	loadWarning  string
	// needsPermission: macOS has not granted Accessibility, so the keypad
	// cannot be intercepted yet (hotkeys, menu bar and overlay still work).
	needsPermission atomic.Bool
	windowVisible   bool
	quitting        atomic.Bool
	dispatchStop    context.CancelFunc
	wasActive       bool
}

// KeyEvent is emitted when a NumDeck key is pressed.
type KeyEvent struct {
	Key       string `json:"key"`
	ProfileID string `json:"profileId"`
	Name      string `json:"name"`
}

// AppState is everything the UI needs to render.
type AppState struct {
	Config          *storage.Config   `json:"config"`
	NumLock         bool              `json:"numLock"`
	ShortcutActive  bool              `json:"shortcutActive"`
	BypassUntil     int64             `json:"bypassUntil"`
	HookInstalled   bool              `json:"hookInstalled"`
	NativeError     string            `json:"nativeError"`
	HotkeyErrors    map[string]string `json:"hotkeyErrors"`
	LoadWarning     string            `json:"loadWarning"`
	StartupEnabled  bool              `json:"startupEnabled"`
	NeedsPermission bool              `json:"needsPermission"`
	Platform        string            `json:"platform"`
	Version         string            `json:"version"`
	Running         map[string]string `json:"running"`
	DataDir         string            `json:"dataDir"`
}

// NewApp wires services. Native integration starts in startNative.
func NewApp(dataDir string, log *slog.Logger, logFile string) (*App, error) {
	a := &App{log: log, logFile: logFile, dataDir: dataDir, hotkeyErrors: map[string]string{}}
	repo, err := storage.NewRepository(dataDir, log)
	if err != nil {
		return nil, err
	}
	a.loop = win32.NewLoop()
	a.plat = platform.New(a.loop.HostWindow)
	a.reg = actions.NewDefaultRegistry()
	a.exec = actions.NewExecutor(a.reg, &actions.Env{Platform: a.plat, Log: log})
	a.mgr, a.loadWarning = profiles.New(repo, a.reg, log)
	a.cur.Store(a.mgr.Snapshot())
	a.wf = workflows.New(a.exec, a.onRunEvent)

	a.sig = keyboard.NewSignals(64)
	a.eng = keyboard.NewEngine(a.sig)
	a.hook = keyboard.NewHook(a.loop, a.eng, log)
	a.hotkeys = keyboard.NewHotkeys(a.loop)
	a.ov = overlay.New(a.loop, log)
	a.ov.SetWindowVisible(a.windowVisible)
	a.ov.SetHandlers(overlay.Handlers{
		Run: a.runFromOverlay,
		Moved: func(edge string, off float64, mon int) {
			a.saveOverlay(func(o *storage.OverlaySettings) { o.DockEdge, o.DockOffset, o.DockMonitor = edge, off, mon })
		},
		Resized: func(scale float64) { a.saveOverlay(func(o *storage.OverlaySettings) { o.Scale = scale }) },
	})
	a.tray = tray.New(a.loop, tray.Callbacks{
		State:         a.trayState,
		Open:          a.showWindow,
		ToggleEnabled: func() { _ = a.SetShortcutsEnabled(!a.cur.Load().ShortcutsEnabled) },
		ShowOverlay:   a.ToggleOverlay,
		SwitchProfile: func(id string) { _ = a.SetActiveProfile(id) },
		Settings:      func() { a.showWindow(); a.emit(evNav, "settings") },
		Quit:          a.Quit,
	}, log)
	a.mgr.OnChange(func(c *storage.Config) {
		prev := a.cur.Swap(c)
		a.applyConfig(c)
		if prev != nil && prev.ActiveProfileID != c.ActiveProfileID {
			a.emit(evProfile, c.ActiveProfileID)
			if c.Settings.Overlay.ShowOnActivate {
				a.ov.Show(a.overlayState(c))
			}
		}
	})
	return a, nil
}

// startNative brings up the native thread, hook, hotkeys and tray. Failures
// are recorded and shown in the UI rather than aborting the app.
func (a *App) startNative() {
	var errs []string
	if err := a.loop.Start(); err != nil {
		errs = append(errs, "native integration unavailable: "+err.Error())
	} else {
		needs, err := a.installHook()
		if err != nil {
			errs = append(errs, "keyboard hook: "+err.Error())
		}
		a.needsPermission.Store(needs)
		a.hook.OnResume(func() { a.applyConfig(a.cur.Load()) })
		if err := a.tray.Start(); err != nil {
			errs = append(errs, "tray: "+err.Error())
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.dispatchStop = cancel
	go keyboard.NewDispatcher(a.sig, a.onKey, a.onNumLock).Run(ctx)
	a.mu.Lock()
	a.nativeError = strings.Join(errs, "; ")
	a.mu.Unlock()
	if len(errs) > 0 {
		a.log.Error("native startup", "errors", errs)
	}
	a.applyConfig(a.cur.Load())
	a.wasActive = a.eng.Active()
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Started here, after Wails' single-instance check, so a second
	// instance never installs a hook or tray icon.
	a.startNative()
	a.applyTheme(a.cur.Load().Settings.Theme)
}

func (a *App) domReady(ctx context.Context) {
	// Wails creates the window before DOM ready; subclass it for minimize-to-tray.
	go func() {
		for i := 0; i < 20; i++ {
			if tray.HookMinimizeToTray(appinfo.MainWindowClass,
				func() bool { return a.cur.Load().Settings.MinimizeToTray },
				a.hideWindow, a.setWindowVisible) {
				return
			}
			time.Sleep(250 * time.Millisecond)
		}
	}()
	a.watchWindow()
	a.emitState()
}

// beforeClose keeps NumDeck running in the tray when the window is closed.
func (a *App) beforeClose(ctx context.Context) bool {
	if a.quitting.Load() {
		return false
	}
	if goruntime.GOOS != "windows" || a.nativeError != "" && strings.Contains(a.nativeError, "tray") {
		return false // no tray to return to
	}
	a.hideWindow()
	return true
}

func (a *App) shutdown(ctx context.Context) {
	a.log.Info("shutting down")
	a.wf.Shutdown(2 * time.Second)
	if a.dispatchStop != nil {
		a.dispatchStop()
	}
	a.hook.Uninstall()
	a.loop.Stop() // removes tray icon, hotkeys and overlay on the native thread
}

func (a *App) emit(name string, data any) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, name, data)
	}
}

func (a *App) emitState() { a.emit(evState, a.GetState()) }

func (a *App) showWindow() {
	if a.ctx == nil {
		return
	}
	a.setWindowVisible(true)
	activateApp()
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
}

func (a *App) hideWindow() {
	if a.ctx == nil {
		return
	}
	a.setWindowVisible(false)
	runtime.WindowHide(a.ctx)
}

// setWindowVisible records whether the NumDeck window is open; the docked
// icon can hide while it is.
func (a *App) setWindowVisible(v bool) {
	a.mu.Lock()
	a.windowVisible = v
	a.mu.Unlock()
	a.ov.SetWindowVisible(v)
}

func (a *App) applyTheme(theme string) {
	if a.ctx == nil {
		return
	}
	switch theme {
	case "light":
		runtime.WindowSetLightTheme(a.ctx)
	case "system":
		runtime.WindowSetSystemDefaultTheme(a.ctx)
	default:
		runtime.WindowSetDarkTheme(a.ctx)
	}
}

// applyConfig pushes configuration into the engine, overlay, hotkeys and tray.
func (a *App) applyConfig(c *storage.Config) {
	s := c.Settings
	p := c.Active()
	a.eng.Update(func(st *keyboard.State) {
		st.Enabled = c.ShortcutsEnabled
		st.Mode = s.Keyboard.ActivationMode
		st.PreventRepeat = s.Keyboard.PreventRepeat
		st.Assigned = [10]bool{}
		if p != nil {
			for k := range p.Keys {
				if n := int(k[0] - '0'); len(k) == 1 && n >= 1 && n <= 9 {
					st.Assigned[n] = true
				}
			}
		}
	})
	a.ov.Configure(s.Overlay)
	a.ov.Update(a.overlayState(c))
	a.registerHotkeys(c)
	a.syncStartup(s.LaunchOnStartup)
	a.updateTray()
	a.applyTheme(s.Theme)
	a.emitState()
}

func (a *App) registerHotkeys(c *storage.Config) {
	k := c.Settings.Keyboard
	bindings := []keyboard.HotkeyBinding{
		{Name: "toggle", Chord: k.ToggleHotkey, Fn: func() { _ = a.SetShortcutsEnabled(!a.cur.Load().ShortcutsEnabled) }},
		{Name: "bypass", Chord: k.BypassHotkey, Fn: a.ToggleBypass},
		{Name: "emergency", Chord: k.EmergencyHotkey, Fn: a.emergencyDisable},
		{Name: "overlay", Chord: k.OverlayHotkey, Fn: a.ToggleOverlay},
	}
	if k.AltTrigger != "" {
		for n := 1; n <= 9; n++ {
			key := n
			bindings = append(bindings, keyboard.HotkeyBinding{Name: fmt.Sprintf("alt:%d", n),
				Chord: fmt.Sprintf("%s+%d", k.AltTrigger, n), Fn: func() {
					if a.cur.Load().ShortcutsEnabled {
						a.onKey(key)
					}
				}})
		}
	}
	for _, p := range c.Profiles {
		id := p.ID
		bindings = append(bindings, keyboard.HotkeyBinding{Name: "profile:" + id, Chord: p.Hotkey, Fn: func() { _ = a.SetActiveProfile(id) }})
	}
	var sig []string
	for _, b := range bindings {
		sig = append(sig, b.Name+"="+b.Chord)
	}
	sort.Strings(sig)
	joined := strings.Join(sig, ";")
	a.mu.Lock()
	same := joined == a.hotkeySig
	a.hotkeySig = joined
	a.mu.Unlock()
	if same {
		return
	}
	errs := a.hotkeys.Set(bindings)
	a.mu.Lock()
	a.hotkeyErrors = errs
	a.mu.Unlock()
	if len(errs) > 0 {
		a.log.Warn("hotkey registration", "errors", errs)
	}
}

func (a *App) syncStartup(want bool) {
	if goruntime.GOOS != "windows" && goruntime.GOOS != "darwin" {
		return
	}
	if startup.Enabled() == want {
		return
	}
	if err := startup.Set(want); err != nil {
		a.log.Error("startup setting", "err", err)
	}
}

func (a *App) statusText() string {
	st := a.eng.State()
	switch {
	case a.needsPermission.Load():
		return "Needs permission"
	case !st.Enabled:
		return "Shortcuts off"
	case !st.BypassUntil.IsZero() && time.Now().Before(st.BypassUntil):
		return "Bypass"
	case st.Mode == keyboard.ModeNumLock && !a.eng.NumLock():
		if goruntime.GOOS == "darwin" {
			return "Keypad paused"
		}
		return "Num Lock off"
	}
	return "Shortcuts on"
}

func (a *App) overlayState(c *storage.Config) overlay.State {
	st := overlay.State{Active: a.eng.Active() && !a.needsPermission.Load(), Status: a.statusText()}
	p := c.Active()
	if p == nil {
		return st
	}
	st.Profile = p.Name
	for k := 1; k <= 9; k++ {
		cell := overlay.Cell{Key: k}
		if ka := p.Keys[fmt.Sprint(k)]; ka != nil {
			cell.Assigned, cell.Name, cell.Icon, cell.Color = true, ka.Name, ka.Icon, ka.Color
		}
		st.Cells[k-1] = cell
	}
	return st
}

func (a *App) updateTray() {
	c := a.cur.Load()
	name := ""
	if p := c.Active(); p != nil {
		name = p.Name
	}
	a.tray.SetState(a.eng.Active() && !a.needsPermission.Load(), fmt.Sprintf("NumDeck — %s (%s)", name, a.statusText()))
}

func (a *App) trayState() tray.MenuState {
	c := a.cur.Load()
	ms := tray.MenuState{Enabled: c.ShortcutsEnabled, Active: a.eng.Active(), ActiveID: c.ActiveProfileID}
	for _, p := range c.Profiles {
		ms.Profiles = append(ms.Profiles, tray.ProfileItem{ID: p.ID, Name: p.Name})
	}
	return ms
}

// modeChanged emits and shows the overlay when shortcut mode turns on.
func (a *App) modeChanged() {
	active := a.eng.Active()
	a.mu.Lock()
	was := a.wasActive
	a.wasActive = active
	a.mu.Unlock()
	c := a.cur.Load()
	a.updateTray()
	a.ov.Update(a.overlayState(c))
	if active != was {
		a.emit(evMode, active)
		if active && c.Settings.Overlay.ShowOnActivate {
			a.ov.Show(a.overlayState(c))
		} else if !active {
			a.ov.Hide()
		}
	}
	a.emitState()
}

func (a *App) onNumLock(on bool) {
	a.emit(evNumLock, on)
	a.modeChanged()
}

func (a *App) onKey(key int) {
	c := a.cur.Load()
	p := c.Active()
	if p == nil {
		return
	}
	k := fmt.Sprint(key)
	as := p.Keys[k]
	if as == nil {
		return
	}
	a.emit(evKey, KeyEvent{Key: k, ProfileID: p.ID, Name: as.Name})
	a.ov.Highlight(key, true)
	a.wf.Start("key:"+p.ID+":"+k, k, *as)
}

func (a *App) onRunEvent(ev workflows.Event) {
	a.emit(evRun, ev)
	if ev.Kind == workflows.EventStarted {
		a.emitState() // refreshes the running list
	}
	if ev.Kind != workflows.EventFinished {
		return
	}
	a.emitState()
	if ev.Status == "failed" || ev.Status == "partial" {
		if n := len(ev.Key); n == 1 {
			a.ov.Highlight(int(ev.Key[0]-'0'), false)
		}
		a.mu.Lock()
		visible := a.windowVisible
		a.mu.Unlock()
		if !visible && strings.HasPrefix(ev.Source, "key:") {
			a.tray.Notify(ev.Name+" failed", ev.Message)
		}
	}
}

func (a *App) emergencyDisable() {
	a.eng.Update(func(s *keyboard.State) { s.Enabled = false; s.BypassUntil = time.Time{} })
	if err := a.mgr.SetShortcutsEnabled(false); err != nil {
		a.log.Error("emergency disable save", "err", err)
	}
	a.log.Info("emergency disable")
	a.ov.Hide()
	k := a.cur.Load().Settings.Keyboard
	a.tray.Notify("NumDeck shortcuts disabled", "Your keypad works normally. Re-enable from the tray menu or "+k.ToggleHotkey+".")
	a.modeChanged()
}

// ---------------------------------------------------------------------------
// Frontend bindings

// GetState returns the full application state.
func (a *App) GetState() AppState {
	a.mu.Lock()
	he := map[string]string{}
	for k, v := range a.hotkeyErrors {
		he[k] = v
	}
	nerr, warn, needs := a.nativeError, a.loadWarning, a.needsPermission.Load()
	a.mu.Unlock()
	st := a.eng.State()
	var bypass int64
	if !st.BypassUntil.IsZero() && time.Now().Before(st.BypassUntil) {
		bypass = st.BypassUntil.UnixMilli()
	}
	return AppState{
		Config: a.cur.Load(), NumLock: a.eng.NumLock(), ShortcutActive: a.eng.Active() && !needs, BypassUntil: bypass,
		HookInstalled: a.hook.Installed(), NativeError: nerr, HotkeyErrors: he, LoadWarning: warn,
		StartupEnabled: startup.Enabled(), NeedsPermission: needs, Platform: goruntime.GOOS, Version: appinfo.Version,
		Running: a.wf.Running(), DataDir: a.dataDir,
	}
}

// DismissWarning clears the configuration-recovery warning.
func (a *App) DismissWarning() {
	a.mu.Lock()
	a.loadWarning = ""
	a.mu.Unlock()
	a.emitState()
}

// GetActionTypes lists registered action types with their config schemas.
func (a *App) GetActionTypes() []actions.Meta { return a.reg.List() }

// GetPresets lists the action library.
func (a *App) GetPresets() []actions.Preset { return actions.PresetsFor(goruntime.GOOS) }

// GetTemplates lists default profile templates.
func (a *App) GetTemplates() []profiles.Template { return profiles.Templates() }

// ValidateAssignment returns "" if valid, else a user-facing message.
func (a *App) ValidateAssignment(as storage.KeyAssignment) string {
	if err := a.mgr.ValidateAssignment(as); err != nil {
		return err.Error()
	}
	return ""
}

// ValidateStep validates one action's configuration.
func (a *App) ValidateStep(inst storage.ActionInstance) string {
	if err := a.reg.Validate(inst.Type, actions.Cfg(inst.Config)); err != nil {
		return err.Error()
	}
	return ""
}

// SetShortcutsEnabled turns shortcut mode on or off.
func (a *App) SetShortcutsEnabled(on bool) error {
	if err := a.mgr.SetShortcutsEnabled(on); err != nil {
		return err
	}
	if on {
		// Also recovers a hook Windows removed silently (LowLevelHooksTimeout).
		a.hook.Reinstall("shortcuts enabled")
	}
	a.modeChanged()
	return nil
}

// ToggleBypass starts (or ends) a temporary bypass so the keypad types numbers.
func (a *App) ToggleBypass() {
	secs := a.cur.Load().Settings.Keyboard.BypassSeconds
	var until time.Time
	st := a.eng.State()
	if st.BypassUntil.IsZero() || time.Now().After(st.BypassUntil) {
		until = time.Now().Add(time.Duration(secs) * time.Second)
		time.AfterFunc(time.Duration(secs)*time.Second+50*time.Millisecond, a.modeChanged)
	}
	a.eng.Update(func(s *keyboard.State) { s.BypassUntil = until })
	a.modeChanged()
}

// SetBypass starts (seconds > 0) or ends (0) a bypass. Onboarding uses it so
// keypad presses reach the window for detection without running actions.
func (a *App) SetBypass(seconds int) {
	var until time.Time
	if seconds > 0 {
		if seconds > 600 {
			seconds = 600
		}
		until = time.Now().Add(time.Duration(seconds) * time.Second)
		time.AfterFunc(time.Duration(seconds)*time.Second+50*time.Millisecond, a.modeChanged)
	}
	a.eng.Update(func(s *keyboard.State) { s.BypassUntil = until })
	a.modeChanged()
}

// AssignKey saves a key assignment.
func (a *App) AssignKey(profileID, key string, as storage.KeyAssignment) error {
	return a.mgr.AssignKey(profileID, key, as)
}

// ClearKey removes a key assignment.
func (a *App) ClearKey(profileID, key string) error { return a.mgr.ClearKey(profileID, key) }

// SwapKeys swaps two keys.
func (a *App) SwapKeys(profileID, from, to string) error { return a.mgr.SwapKeys(profileID, from, to) }

// CopyKey duplicates a key's assignment to another key.
func (a *App) CopyKey(profileID, from, to string) error { return a.mgr.CopyKey(profileID, from, to) }

// ApproveKey approves imported command/script steps on a key.
func (a *App) ApproveKey(profileID, key string) error { return a.mgr.ApproveKey(profileID, key) }

// TestKey runs a saved key assignment and returns the run ID.
func (a *App) TestKey(profileID, key string) (string, error) {
	p := a.cur.Load().Profile(profileID)
	if p == nil || p.Keys[key] == nil {
		return "", errors.New("key is not assigned")
	}
	id, ok := a.wf.Start("key:"+profileID+":"+key, key, *p.Keys[key])
	if !ok {
		return "", errors.New("already running")
	}
	return id, nil
}

// TestAssignment runs an unsaved assignment from the editor.
func (a *App) TestAssignment(as storage.KeyAssignment) (string, error) {
	if err := a.mgr.ValidateAssignment(as); err != nil {
		return "", err
	}
	id, ok := a.wf.Start("test:draft", "", as)
	if !ok {
		return "", errors.New("a test is already running")
	}
	return id, nil
}

// TestStep runs a single step and waits for its result (max 2 minutes).
func (a *App) TestStep(inst storage.ActionInstance) actions.Result {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return a.exec.Run(ctx, inst)
}

// CancelRun cancels a running workflow.
func (a *App) CancelRun(runID string) bool { return a.wf.Cancel(runID) }

// CreateProfile creates a profile, optionally from a template.
func (a *App) CreateProfile(name, templateID string) (string, error) {
	return a.mgr.Create(name, templateID)
}

// RenameProfile renames a profile.
func (a *App) RenameProfile(id, name string) error { return a.mgr.Rename(id, name) }

// DuplicateProfile copies a profile.
func (a *App) DuplicateProfile(id string) (string, error) { return a.mgr.Duplicate(id) }

// DeleteProfile deletes a profile.
func (a *App) DeleteProfile(id string) error { return a.mgr.Delete(id) }

// SetActiveProfile switches profiles immediately.
func (a *App) SetActiveProfile(id string) error { return a.mgr.SetActive(id) }

// SetProfileHotkey sets a profile's activation shortcut.
func (a *App) SetProfileHotkey(id, hotkey string) error { return a.mgr.SetProfileHotkey(id, hotkey) }

// UpdateSettings saves preferences.
func (a *App) UpdateSettings(s storage.Settings) error { return a.mgr.UpdateSettings(s) }

// ResetSettings restores default preferences.
func (a *App) ResetSettings() error { return a.mgr.ResetSettings() }

// ShowOverlay shows the deck briefly (the "Preview overlay" button).
func (a *App) ShowOverlay() { a.ov.Show(a.overlayState(a.cur.Load())) }

// ToggleOverlay opens or closes the deck (overlay hotkey, tray menu).
func (a *App) ToggleOverlay() { a.ov.Toggle(a.overlayState(a.cur.Load())) }

// runFromOverlay runs a key clicked in the deck, like pressing it.
func (a *App) runFromOverlay(key int) { a.onKey(key) }

// saveOverlay stores a change made on the overlay itself (handle moved,
// deck resized).
func (a *App) saveOverlay(change func(*storage.OverlaySettings)) {
	s := a.cur.Load().Settings
	change(&s.Overlay)
	if err := a.mgr.UpdateSettings(s); err != nil {
		a.log.Warn("save overlay position", "err", err)
	}
}

// ListMonitors lists displays for overlay placement.
func (a *App) ListMonitors() []overlay.MonitorInfo { return overlay.Monitors() }

// ListApps lists installed applications (Start Menu on Windows, .app bundles on macOS).
func (a *App) ListApps() ([]platform.App, error) { return a.plat.ListApps() }

// BrowseFile opens a file picker and returns the path ("" if cancelled).
func (a *App) BrowseFile(title string) (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
}

// BrowseFolder opens a folder picker.
func (a *App) BrowseFolder(title string) (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
}

// ExportProfiles writes profiles to a JSON file chosen by the user.
func (a *App) ExportProfiles(ids []string) (string, error) {
	data, err := a.mgr.Export(ids)
	if err != nil {
		return "", err
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: "Export NumDeck profiles", DefaultFilename: "numdeck-profiles.json",
		Filters: []runtime.FileFilter{{DisplayName: "NumDeck profiles (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(path), ".json") {
		path += ".json"
	}
	return path, storage.WriteFileAtomic(path, data)
}

// ImportProfiles reads profiles from a JSON file chosen by the user.
func (a *App) ImportProfiles() (profiles.ImportReport, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Import NumDeck profiles",
		Filters: []runtime.FileFilter{{DisplayName: "NumDeck profiles (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return profiles.ImportReport{}, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return profiles.ImportReport{}, err
	}
	if st.Size() > profiles.MaxImportBytes {
		return profiles.ImportReport{}, errors.New("file is too large")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return profiles.ImportReport{}, err
	}
	return a.mgr.Import(data)
}

// OpenConfigDir opens the data folder in File Explorer or Finder.
func (a *App) OpenConfigDir() error { return a.plat.ShellOpen(a.dataDir, "", "") }

// OpenExternal opens an https URL in the default browser.
func (a *App) OpenExternal(url string) {
	if strings.HasPrefix(url, "https://") {
		runtime.BrowserOpenURL(a.ctx, url)
	}
}

// CompleteOnboarding finishes first-run setup.
func (a *App) CompleteOnboarding(profileID string, launchOnStartup bool) error {
	if err := a.mgr.CompleteOnboarding(profileID); err != nil {
		return err
	}
	s := a.cur.Load().Settings
	s.LaunchOnStartup = launchOnStartup
	return a.mgr.UpdateSettings(s)
}

// Diagnostics is shown in Settings → About.
type Diagnostics struct {
	Version       string `json:"version"`
	GoVersion     string `json:"goVersion"`
	OS            string `json:"os"`
	OSBuild       uint32 `json:"osBuild"`
	WebView2      string `json:"webView2"`
	SupportedOS   string `json:"supportedOs"`
	License       string `json:"license"`
	DataDir       string `json:"dataDir"`
	LogFile       string `json:"logFile"`
	HookInstalled bool   `json:"hookInstalled"`
	DroppedKeys   uint64 `json:"droppedKeys"`
	Goroutines    int    `json:"goroutines"`
	HeapMB        string `json:"heapMB"`
	ActionTypes   int    `json:"actionTypes"`
	NativeError   string `json:"nativeError"`
}

// GetDiagnostics returns local diagnostic information.
func (a *App) GetDiagnostics() Diagnostics {
	var ms goruntime.MemStats
	goruntime.ReadMemStats(&ms)
	return Diagnostics{
		Version: appinfo.Version, GoVersion: goruntime.Version(), OS: goruntime.GOOS + "/" + goruntime.GOARCH,
		OSBuild: a.plat.OSBuild(), WebView2: webView2Version(), SupportedOS: supportedOS(),
		License: appinfo.License, DataDir: a.dataDir, LogFile: a.logFile, HookInstalled: a.hook.Installed(),
		DroppedKeys: a.sig.Dropped.Load(), Goroutines: goruntime.NumGoroutine(),
		HeapMB: fmt.Sprintf("%.1f", float64(ms.HeapAlloc)/(1<<20)), ActionTypes: len(a.reg.List()),
		NativeError: a.nativeError,
	}
}

// Quit exits NumDeck, releasing the keyboard hook.
func (a *App) Quit() {
	a.quitting.Store(true)
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

func supportedOS() string {
	if goruntime.GOOS == "darwin" {
		return appinfo.SupportedMac
	}
	return appinfo.SupportedWindows
}
