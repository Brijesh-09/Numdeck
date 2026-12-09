package profiles

import (
	"fmt"

	"numdeck/internal/actions"
	"numdeck/internal/platform"
	"numdeck/internal/storage"
)

// Template is a default profile layout built from presets.
type Template struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Keys        map[string]string `json:"keys"` // key -> preset ID
}

// macSubstitutes replaces Windows-only presets in templates on macOS.
var macSubstitutes = map[string]string{
	"explorer": "finder", "terminal": "terminal-mac", "vscode": "vscode-mac", "docker": "docker-mac",
	"task-manager": "activity-monitor", "lock": "lock-mac", "ai-voice": "ai-clipboard-mac", "voice-typing": "spotlight",
	"record-gamebar": "app-windows", "mic": "hide-others", "clipboard": "emoji", "task-view": "mission-control",
	"search": "spotlight", "desktop-next": "space-next", "desktop-prev": "space-prev",
}

// Templates lists the default profile templates for the current OS.
func Templates() []Template { return TemplatesFor(platform.Current) }

// TemplatesFor lists the default profile templates for os.
func TemplatesFor(os string) []Template {
	ts := windowsTemplates()
	if os != platform.MacOS {
		return ts
	}
	for i := range ts {
		keys := map[string]string{}
		for k, id := range ts[i].Keys {
			if sub, ok := macSubstitutes[id]; ok {
				id = sub
			}
			keys[k] = id
		}
		ts[i].Keys = keys
	}
	return ts
}

func windowsTemplates() []Template {
	return []Template{
		{ID: "productivity", Name: "Productivity", Description: "Meetings, mail, calendar and team chat.",
			Keys: map[string]string{"7": "meet", "8": "gmail-compose", "9": "gcal", "4": "slack", "5": "teams", "6": "notion", "1": "gdrive", "2": "explorer", "3": "calculator"}},
		{ID: "developer", Name: "Developer", Description: "Editor, terminals, GitHub and a Start Work workflow.",
			Keys: map[string]string{"7": "@start-work", "8": "vscode", "9": "terminal", "4": "github", "5": "docker", "6": "task-manager", "1": "chatgpt", "2": "claude", "3": "lock"}},
		{ID: "personal", Name: "Personal", Description: "Music, video and volume controls.",
			Keys: map[string]string{"7": "youtube", "8": "spotify", "9": "netflix", "4": "prev-track", "5": "play-pause", "6": "next-track", "1": "vol-down", "2": "mute", "3": "vol-up"}},
		{ID: "ai", Name: "AI Tools", Description: "Assistants, prompts and voice input.",
			Keys: map[string]string{"7": "chatgpt", "8": "claude", "9": "gemini", "4": "perplexity", "5": "copilot", "6": "ai-voice", "1": "prompt-insert", "2": "prompt-copy", "3": "voice-typing"}},
		{ID: "creator", Name: "Content Creator", Description: "Capture, recording and mic control.",
			Keys: map[string]string{"7": "screenshot", "8": "snip", "9": "record", "4": "record-gamebar", "5": "mic", "6": "clipboard", "1": "play-pause", "2": "youtube", "3": "show-desktop"}},
	}
}

// startWork is the built-in multi-step example workflow.
func startWork() storage.KeyAssignment {
	return storage.KeyAssignment{
		Name: "Start work", Icon: "Rocket", Color: "#22c55e", ContinueOnError: true,
		Steps: []storage.ActionInstance{
			{Type: actions.TypeOpenURL, Name: "Open Slack", Config: map[string]any{"url": "slack://open"}},
			{Type: actions.TypeOpenURL, Name: "Open Gmail", Config: map[string]any{"url": "https://mail.google.com"}},
			{Type: actions.TypeWait, Name: "Wait 2 s", Config: map[string]any{"ms": 2000.0}},
			{Type: actions.TypeLaunchApp, Name: "VS Code", Config: map[string]any{"path": "code", "args": "", "wait": false}},
			{Type: actions.TypeLaunchApp, Name: "Windows Terminal", Config: map[string]any{"path": "wt.exe", "args": "", "wait": false}},
		},
	}
}

// startWorkFor returns the Start Work workflow for os.
func startWorkFor(os string) storage.KeyAssignment {
	a := startWork()
	if os == platform.MacOS {
		a.Steps[3].Config = map[string]any{"path": "Visual Studio Code", "args": "", "wait": false}
		a.Steps[4] = storage.ActionInstance{Type: actions.TypeLaunchApp, Name: "Terminal", Config: map[string]any{"path": "Terminal", "args": "", "wait": false}}
	}
	return a
}

// AssignmentFromPreset converts a preset into a key assignment.
func AssignmentFromPreset(p actions.Preset) storage.KeyAssignment {
	a := storage.KeyAssignment{Name: p.Name, Icon: p.Icon, Color: p.Color}
	for _, s := range p.Steps {
		cfg := map[string]any{}
		for k, v := range s.Config {
			cfg[k] = v
		}
		a.Steps = append(a.Steps, storage.ActionInstance{ID: newID(), Type: s.Type, Name: s.Name, Config: cfg})
	}
	return a
}

// BuildProfile instantiates a template as a new profile.
func BuildProfile(t Template, name string) (*storage.Profile, error) {
	if name == "" {
		name = t.Name
	}
	p := &storage.Profile{ID: newID(), Name: name, Keys: map[string]*storage.KeyAssignment{}}
	for key, pid := range t.Keys {
		var a storage.KeyAssignment
		if pid == "@start-work" {
			a = startWorkFor(platform.Current)
			for i := range a.Steps {
				a.Steps[i].ID = newID()
			}
		} else {
			pr, ok := actions.PresetByID(pid)
			if !ok {
				return nil, fmt.Errorf("template %s: unknown preset %s", t.ID, pid)
			}
			a = AssignmentFromPreset(pr)
		}
		p.Keys[key] = &a
	}
	return p, nil
}

// TemplateByID finds a template.
func TemplateByID(id string) (Template, bool) {
	for _, t := range Templates() {
		if t.ID == id {
			return t, true
		}
	}
	return Template{}, false
}

// DefaultConfig is the first-run configuration: one profile per template.
func DefaultConfig() *storage.Config {
	cfg := &storage.Config{SchemaVersion: storage.SchemaVersion, ShortcutsEnabled: true, Settings: storage.DefaultSettings()}
	for _, t := range Templates() {
		p, err := BuildProfile(t, "")
		if err != nil {
			panic(err) // templates are static; covered by tests
		}
		cfg.Profiles = append(cfg.Profiles, p)
	}
	cfg.ActiveProfileID = cfg.Profiles[0].ID
	cfg.Normalize()
	return cfg
}
