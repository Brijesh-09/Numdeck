package actions

import (
	"numdeck/internal/platform"
	"numdeck/internal/storage"
)

// Preset is a ready-made configuration of one or more generic action types.
// Presets never have their own execution logic.
type Preset struct {
	ID          string                   `json:"id"`
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Category    string                   `json:"category"`
	Icon        string                   `json:"icon"`
	Color       string                   `json:"color"`
	Steps       []storage.ActionInstance `json:"steps"`
	// NeedsSetup is true when a required value (a path, a playlist URL...)
	// must be filled in by the user before it can be saved.
	NeedsSetup bool `json:"needsSetup"`
	// OS limits the preset to one system ("" = both).
	OS string `json:"os,omitempty"`
}

// Accent colours used by presets.
const (
	cBlue   = "#3b82f6"
	cViolet = "#8b5cf6"
	cGreen  = "#22c55e"
	cOrange = "#f97316"
	cPink   = "#ec4899"
	cRed    = "#ef4444"
	cTeal   = "#14b8a6"
	cAmber  = "#f59e0b"
	cSlate  = "#64748b"
	cIndigo = "#6366f1"
)

func step(t, name string, cfg map[string]any) storage.ActionInstance {
	if cfg == nil {
		cfg = map[string]any{}
	}
	return storage.ActionInstance{Type: t, Name: name, Config: cfg}
}

func link(id, name, cat, icon, color, desc, u string) Preset {
	return Preset{ID: id, Name: name, Category: cat, Icon: icon, Color: color, Description: desc,
		Steps: []storage.ActionInstance{step(TypeOpenURL, name, map[string]any{"url": u})}}
}

func app(id, name, cat, icon, color, desc, path, args string) Preset {
	return Preset{ID: id, Name: name, Category: cat, Icon: icon, Color: color, Description: desc,
		Steps: []storage.ActionInstance{step(TypeLaunchApp, name, map[string]any{"path": path, "args": args, "wait": false})}}
}

func sys(id, name, icon, color, op string) Preset {
	return Preset{ID: id, Name: name, Category: CatSystem, Icon: icon, Color: color, Description: systemOps[op].labelFor(platform.Current),
		Steps: []storage.ActionInstance{step(TypeSystem, name, map[string]any{"op": op})}}
}

func med(id, name, icon, key string) Preset {
	return Preset{ID: id, Name: name, Category: CatMedia, Icon: icon, Color: cPink, Description: name + osText(" (Windows media key)", " (media key)"),
		Steps: []storage.ActionInstance{step(TypeMedia, name, map[string]any{"key": key, "repeat": 1.0})}}
}

func blank(id, name, cat, icon, color, desc, t string, cfg map[string]any) Preset {
	return Preset{ID: id, Name: name, Category: cat, Icon: icon, Color: color, Description: desc, NeedsSetup: true,
		Steps: []storage.ActionInstance{step(t, name, cfg)}}
}

// windowsOnly lists presets that rely on Windows programs, shells or shortcuts.
var windowsOnly = map[string]bool{
	"explorer": true, "ai-voice": true, "voice-typing": true, "ai-clipboard": true, "snipping-tool": true,
	"record-gamebar": true, "task-view": true, "minimize-all": true, "lock": true, "task-manager": true,
	"desktop-next": true, "desktop-prev": true, "desktop-new": true, "mic": true, "clipboard": true,
	"notifications": true, "search": true, "vscode": true, "terminal": true, "powershell": true, "cmd": true,
	"docker": true, "vscode-project": true, "dev-server": true, "ps-script": true, "bat-script": true,
	"command": true, "custom-shell": true,
}

func onlyOn(os string, ps ...Preset) []Preset {
	for i := range ps {
		ps[i].OS = os
	}
	return ps
}

// macPresets are the macOS counterparts of Windows-only presets, plus
// Mac-specific controls.
func macPresets() []Preset {
	return onlyOn(platform.MacOS,
		sys("finder", "Finder", "Folder", cAmber, "file_explorer"),
		blank("ai-voice-mac", "AI voice", CatAI, "Mic", cViolet,
			"Open your AI app, wait, then press its voice shortcut. Set the shortcut the app documents for voice mode.",
			TypeAIVoice, map[string]any{"target": "https://chatgpt.com", "launchDelayMs": 3000.0, "shortcut": ""}),
		Preset{ID: "ai-clipboard-mac", Name: "Ask ChatGPT about clipboard", Category: CatAI, Icon: "Bot", Color: cTeal,
			Description: "Workflow: open ChatGPT, wait for it to load, then paste the clipboard (⌘V). Adjust the wait for your connection.",
			Steps: []storage.ActionInstance{
				step(TypeOpenURL, "Open ChatGPT", map[string]any{"url": "https://chatgpt.com"}),
				step(TypeWait, "Wait for page", map[string]any{"ms": 3500.0}),
				step(TypeHotkey, "Paste", map[string]any{"keys": "Win+V"}),
			}},
		sys("mission-control", "Mission Control", "LayoutGrid", cBlue, "task_view"),
		sys("app-windows", "App windows", "AppWindow", cBlue, "app_windows"),
		sys("hide-others", "Hide other apps", "Minimize2", cSlate, "hide_others"),
		sys("lock-mac", "Lock screen", "Lock", cRed, "lock"),
		sys("activity-monitor", "Activity Monitor", "Activity", cGreen, "task_manager"),
		sys("force-quit", "Force Quit", "Power", cRed, "force_quit"),
		sys("space-next", "Next Space", "ChevronRight", cIndigo, "desktop_next"),
		sys("space-prev", "Previous Space", "ChevronLeft", cIndigo, "desktop_prev"),
		sys("spotlight", "Spotlight", "Search", cBlue, "search"),
		sys("emoji", "Emoji & Symbols", "Smile", cAmber, "emoji"),
		sys("screen-saver", "Screen saver", "Moon", cIndigo, "screen_saver"),
		sys("sleep-display", "Display off", "Moon", cSlate, "sleep_display"),
		app("vscode-mac", "VS Code", CatDeveloper, "Code", cBlue, "Open Visual Studio Code.", "Visual Studio Code", ""),
		app("terminal-mac", "Terminal", CatDeveloper, "SquareTerminal", cSlate, "Open Terminal.", "Terminal", ""),
		app("docker-mac", "Docker Desktop", CatDeveloper, "Container", cBlue, "Open Docker Desktop.", "Docker", ""),
		blank("vscode-project-mac", "Project in VS Code", CatDeveloper, "Code", cBlue, "Open a folder in VS Code. Put the folder in Arguments, in quotes if it has spaces.",
			TypeLaunchApp, map[string]any{"path": "Visual Studio Code", "args": "", "wait": false}),
		blank("dev-server-mac", "Start dev server", CatDeveloper, "Rocket", cGreen,
			"Run your dev server in a Terminal window. Set the project folder; the workflow does not wait for it to exit.",
			TypeRunCommand, map[string]any{"shell": "zsh", "command": "npm run dev", "workingDir": "", "showWindow": true, "keepOpen": true, "wait": false, "timeoutSec": 60.0}),
		blank("shell-script", "Shell script", CatDeveloper, "FileCode", cSlate, "Run a .sh or .zsh script.", TypeRunScript,
			map[string]any{"path": "", "args": "", "wait": true, "timeoutSec": 300.0}),
		blank("command-mac", "Terminal command", CatDeveloper, "SquareTerminal", cSlate, "Run a custom command.", TypeRunCommand,
			map[string]any{"shell": "zsh", "command": "", "wait": true, "timeoutSec": 60.0}),
		blank("custom-shell-mac", "Shell command", CatCustom, "SquareTerminal", cSlate, "Run a shell command.", TypeRunCommand,
			map[string]any{"shell": "zsh", "command": "", "wait": true, "timeoutSec": 60.0}),
	)
}

// Presets returns the action library for every OS. Use PresetsFor to get
// the ones that apply to one system.
func Presets() []Preset {
	list := basePresets()
	for i := range list {
		if windowsOnly[list[i].ID] {
			list[i].OS = platform.Windows
		}
	}
	return append(list, macPresets()...)
}

// PresetsFor returns the presets available on os.
func PresetsFor(os string) []Preset {
	var out []Preset
	for _, p := range Presets() {
		if p.OS == "" || p.OS == os {
			out = append(out, p)
		}
	}
	return out
}

func basePresets() []Preset {
	return []Preset{
		// Productivity
		link("meet", "New Google Meet", CatProductivity, "Video", cGreen, "Start an instant meeting at meet.google.com/new.", "https://meet.google.com/new"),
		link("gmail-compose", "Compose Gmail", CatProductivity, "Mail", cRed, "Open a new Gmail message.", "https://mail.google.com/mail/?view=cm&fs=1"),
		link("outlook", "Outlook", CatProductivity, "Mail", cBlue, "Open Outlook on the web. Use “Launch application” for the desktop app.", "https://outlook.office.com/mail/"),
		link("gcal", "Google Calendar", CatProductivity, "Calendar", cBlue, "Open Google Calendar.", "https://calendar.google.com"),
		link("notion", "Notion", CatProductivity, "NotebookPen", cSlate, "Open Notion (the desktop app handles the link if installed).", "https://www.notion.so"),
		link("slack", "Slack", CatProductivity, "MessageSquare", cViolet, "Open the Slack desktop app (slack: link).", "slack://open"),
		link("teams", "Microsoft Teams", CatProductivity, "Users", cIndigo, "Open Microsoft Teams (msteams: link).", "msteams:"),
		link("gdrive", "Google Drive", CatProductivity, "HardDrive", cAmber, "Open Google Drive.", "https://drive.google.com"),
		sys("calculator", "Calculator", "Calculator", cSlate, "calculator"),
		sys("explorer", "File Explorer", "Folder", cAmber, "file_explorer"),

		// AI
		link("chatgpt", "ChatGPT", CatAI, "Bot", cTeal, "Open ChatGPT.", "https://chatgpt.com"),
		link("claude", "Claude", CatAI, "Sparkles", cOrange, "Open Claude.", "https://claude.ai/new"),
		link("gemini", "Gemini", CatAI, "Sparkles", cBlue, "Open Google Gemini.", "https://gemini.google.com/app"),
		link("perplexity", "Perplexity", CatAI, "Search", cTeal, "Open Perplexity.", "https://www.perplexity.ai"),
		link("copilot", "Microsoft Copilot", CatAI, "BrainCircuit", cIndigo, "Open Microsoft Copilot.", "https://copilot.microsoft.com"),
		{ID: "ai-voice", Name: "AI voice", Category: CatAI, Icon: "Mic", Color: cViolet, NeedsSetup: false,
			Description: "Open ChatGPT, wait, then start Windows voice typing. Configure the app's own voice shortcut if it has one.",
			Steps: []storage.ActionInstance{step(TypeAIVoice, "AI voice", map[string]any{
				"target": "https://chatgpt.com", "launchDelayMs": 3000.0, "shortcut": "", "voiceTyping": true})}},
		{ID: "voice-typing", Name: "Voice typing", Category: CatAI, Icon: "Mic", Color: cGreen, Description: "Windows voice typing (Win+H).",
			Steps: []storage.ActionInstance{step(TypeSystem, "Voice typing", map[string]any{"op": "voice_typing"})}},
		{ID: "prompt-insert", Name: "Insert prompt", Category: CatAI, Icon: "TextCursorInput", Color: cViolet,
			Description: "Type a saved prompt into the focused window.",
			Steps: []storage.ActionInstance{step(TypeTypeText, "Insert prompt", map[string]any{
				"text": "Summarize the text above in five bullet points, then list any action items.", "method": "paste"})}},
		{ID: "prompt-copy", Name: "Copy prompt", Category: CatAI, Icon: "ClipboardCopy", Color: cViolet,
			Description: "Copy a saved prompt to the clipboard.",
			Steps: []storage.ActionInstance{step(TypeCopyText, "Copy prompt", map[string]any{
				"text": "Review this code for bugs and explain each issue briefly:"})}},
		{ID: "ai-clipboard", Name: "Ask ChatGPT about clipboard", Category: CatAI, Icon: "Bot", Color: cTeal,
			Description: "Workflow: open ChatGPT, wait for it to load, then paste the clipboard (Ctrl+V). Adjust the wait for your connection.",
			Steps: []storage.ActionInstance{
				step(TypeOpenURL, "Open ChatGPT", map[string]any{"url": "https://chatgpt.com"}),
				step(TypeWait, "Wait for page", map[string]any{"ms": 3500.0}),
				step(TypeHotkey, "Paste", map[string]any{"keys": "Ctrl+V"}),
			}},

		// System
		sys("screenshot", "Screenshot", "Camera", cSlate, "screenshot"),
		sys("snip", "Snip area", "Scissors", cPink, "snip"),
		sys("snipping-tool", "Snipping Tool", "Scissors", cPink, "snipping_tool"),
		sys("record", "Record screen", "CircleDot", cRed, "record_screen"),
		sys("record-gamebar", "Record app (Game Bar)", "CircleDot", cRed, "record_gamebar"),
		sys("task-view", "Task View", "LayoutGrid", cBlue, "task_view"),
		sys("show-desktop", "Show desktop", "Monitor", cSlate, "show_desktop"),
		sys("minimize-all", "Minimize windows", "Minimize2", cSlate, "minimize_all"),
		sys("lock", "Lock PC", "Lock", cRed, "lock"),
		sys("task-manager", "Task Manager", "Activity", cGreen, "task_manager"),
		sys("settings", "Settings", "Settings", cSlate, "settings"),
		sys("desktop-next", "Next desktop", "ChevronRight", cIndigo, "desktop_next"),
		sys("desktop-prev", "Previous desktop", "ChevronLeft", cIndigo, "desktop_prev"),
		sys("desktop-new", "New desktop", "Plus", cIndigo, "desktop_new"),
		sys("mic", "Mute microphone", "MicOff", cRed, "mic_toggle"),
		sys("clipboard", "Clipboard history", "Clipboard", cAmber, "clipboard_history"),
		sys("notifications", "Notifications", "Bell", cAmber, "notifications"),
		sys("search", "Windows Search", "Search", cBlue, "search"),

		// Media
		med("play-pause", "Play / pause", "Play", "play_pause"),
		med("next-track", "Next track", "SkipForward", "next"),
		med("prev-track", "Previous track", "SkipBack", "previous"),
		med("vol-up", "Volume up", "Volume2", "volume_up"),
		med("vol-down", "Volume down", "Volume1", "volume_down"),
		med("mute", "Mute", "VolumeX", "mute"),
		link("spotify", "Spotify", CatMedia, "Headphones", cGreen, "Open the Spotify app (spotify: link).", "spotify:"),
		link("youtube", "YouTube", CatMedia, "Tv", cRed, "Open YouTube.", "https://www.youtube.com"),
		link("netflix", "Netflix", CatMedia, "Film", cRed, "Open Netflix.", "https://www.netflix.com"),
		blank("playlist", "Play playlist", CatMedia, "ListMusic", cGreen, "Open a specific playlist. Paste its Spotify, YouTube or other link.",
			TypeOpenURL, map[string]any{"url": ""}),
		blank("media-app", "Media app", CatMedia, "Radio", cPink, "Launch your media player.", TypeLaunchApp, map[string]any{"path": "", "args": "", "wait": false}),

		// Developer
		app("vscode", "VS Code", CatDeveloper, "Code", cBlue, "Open Visual Studio Code.", "code", ""),
		app("terminal", "Windows Terminal", CatDeveloper, "SquareTerminal", cSlate, "Open Windows Terminal.", "wt.exe", ""),
		app("powershell", "PowerShell", CatDeveloper, "SquareTerminal", cIndigo, "Open Windows PowerShell.", "powershell.exe", "-NoLogo"),
		app("cmd", "Command Prompt", CatDeveloper, "SquareTerminal", cSlate, "Open Command Prompt.", "cmd.exe", ""),
		app("docker", "Docker Desktop", CatDeveloper, "Container", cBlue, "Open Docker Desktop.", `%ProgramFiles%\Docker\Docker\Docker Desktop.exe`, ""),
		link("github", "GitHub", CatDeveloper, "GitBranch", cSlate, "Open GitHub.", "https://github.com"),
		blank("project-dir", "Open project", CatDeveloper, "FolderOpen", cAmber, osText("Open a project folder in File Explorer.", "Open a project folder in Finder."), TypeOpenPath, map[string]any{"path": ""}),
		blank("vscode-project", "Project in VS Code", CatDeveloper, "Code", cBlue, "Open a folder in VS Code. Put the folder in quotes in Arguments.",
			TypeLaunchApp, map[string]any{"path": "code", "args": "", "wait": false}),
		blank("dev-server", "Start dev server", CatDeveloper, "Rocket", cGreen,
			"Run your dev server in a new console window. Set the project folder; the workflow does not wait for it to exit.",
			TypeRunCommand, map[string]any{"shell": "cmd", "command": "npm run dev", "workingDir": "", "showWindow": true, "keepOpen": true, "wait": false, "timeoutSec": 60.0}),
		blank("ps-script", "PowerShell script", CatDeveloper, "FileCode", cIndigo, "Run a .ps1 script.", TypeRunScript, map[string]any{"path": "", "args": "", "wait": true, "timeoutSec": 300.0}),
		blank("bat-script", "Batch script", CatDeveloper, "FileCode", cSlate, "Run a .bat or .cmd script.", TypeRunScript, map[string]any{"path": "", "args": "", "wait": true, "timeoutSec": 300.0}),
		blank("command", "Terminal command", CatDeveloper, "SquareTerminal", cSlate, "Run a custom command.", TypeRunCommand,
			map[string]any{"shell": "powershell", "command": "", "wait": true, "timeoutSec": 60.0}),

		// Custom (one per generic type)
		blank("custom-url", "Open URL", CatCustom, "Globe", cBlue, "Open any website or link.", TypeOpenURL, map[string]any{"url": ""}),
		blank("custom-app", "Launch app", CatCustom, "AppWindow", cIndigo, "Launch any installed application or executable with arguments.", TypeLaunchApp, map[string]any{"path": "", "args": "", "wait": false}),
		blank("custom-file", "Open file or folder", CatCustom, "FolderOpen", cAmber, "Open a file or folder.", TypeOpenPath, map[string]any{"path": ""}),
		blank("custom-hotkey", "Keyboard shortcut", CatCustom, "Keyboard", cSlate, "Send any key combination.", TypeHotkey, map[string]any{"keys": ""}),
		blank("custom-text", "Insert text", CatCustom, "TextCursorInput", cViolet, "Type predefined text.", TypeTypeText, map[string]any{"text": "", "method": "type"}),
		blank("custom-copy", "Copy text", CatCustom, "ClipboardCopy", cViolet, "Copy predefined text to the clipboard.", TypeCopyText, map[string]any{"text": ""}),
		blank("custom-shell", "Shell command", CatCustom, "SquareTerminal", cSlate, "Run a shell command.", TypeRunCommand, map[string]any{"shell": "cmd", "command": "", "wait": true, "timeoutSec": 60.0}),
		blank("custom-script", "Local script", CatCustom, "FileCode", cSlate, "Run a local script.", TypeRunScript, map[string]any{"path": "", "args": "", "wait": true, "timeoutSec": 300.0}),
		{ID: "custom-wait", Name: "Wait", Category: CatCustom, Icon: "Timer", Color: cSlate, Description: "Pause a workflow.",
			Steps: []storage.ActionInstance{step(TypeWait, "Wait", map[string]any{"ms": 1000.0})}},
	}
}

// PresetByID finds a preset.
func PresetByID(id string) (Preset, bool) {
	for _, p := range Presets() {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}
