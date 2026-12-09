package actions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"numdeck/internal/platform"
)

// Built-in action type names.
const (
	TypeOpenURL    = "open_url"
	TypeLaunchApp  = "launch_app"
	TypeOpenPath   = "open_path"
	TypeRunCommand = "run_command"
	TypeRunScript  = "run_script"
	TypeHotkey     = "hotkey"
	TypeMedia      = "media"
	TypeSystem     = "system"
	TypeTypeText   = "type_text"
	TypeCopyText   = "copy_text"
	TypeWait       = "wait"
	TypeAIVoice    = "ai_voice"
)

// RegisterBuiltins registers every built-in action type.
func RegisterBuiltins(r *Registry) {
	r.MustRegister(openURL(), launchApp(), openPath(), runCommand(), runScript(),
		hotkey(), media(), system(), typeText(), copyText(), wait(), aiVoice())
}

// NewDefaultRegistry returns a registry with all built-ins.
func NewDefaultRegistry() *Registry {
	r := NewRegistry()
	RegisterBuiltins(r)
	return r
}

var blockedSchemes = map[string]bool{"javascript": true, "vbscript": true, "data": true, "file": true}

func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return fmt.Errorf("enter a full address such as https://example.com")
	}
	if blockedSchemes[strings.ToLower(u.Scheme)] {
		if strings.EqualFold(u.Scheme, "file") {
			return fmt.Errorf("file: links are not allowed; use “Open file or folder” for local files")
		}
		return fmt.Errorf("%s: links are not allowed for security reasons", strings.ToLower(u.Scheme))
	}
	if (u.Scheme == "http" || u.Scheme == "https") && u.Host == "" {
		return fmt.Errorf("address has no host")
	}
	return nil
}

func openURL() Handler {
	return &fn{
		meta: Meta{Type: TypeOpenURL, Name: "Open URL", Category: CatCustom, Icon: "Globe",
			Description: osText("Open a website or app link (https:, mailto:, ms-settings:, spotify: …) in its default handler.",
				"Open a website or app link (https:, mailto:, x-apple.systempreferences:, spotify: …) in its default handler."),
			Fields: []Field{{Key: "url", Label: "URL", Type: FieldURL, Required: true, Placeholder: "https://"}}},
		validate: func(c Cfg) error { return validateURL(c.Str("url")) },
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			if err := env.Platform.ShellOpen(c.Str("url"), "", ""); err != nil {
				return Result{}, fmt.Errorf("could not open link: %w", err)
			}
			return Result{Status: StatusLaunched, Message: "Opened in the default handler"}, nil
		},
	}
}

// resolveProgram finds an executable by absolute path or on PATH. Bare names
// that are not on PATH are left to ShellExecute, which also searches the
// registered "App Paths" (e.g. chrome.exe, winword.exe).
func resolveProgram(env *Env, p string) (path string, viaShell bool, err error) {
	p = env.Platform.ExpandEnv(strings.Trim(p, `"`))
	if p == "" {
		return "", false, errors.New("no program set")
	}
	if env.Platform.OS() == platform.MacOS {
		return resolveMacProgram(p)
	}
	ext := strings.ToLower(filepath.Ext(p))
	if filepath.IsAbs(p) || strings.ContainsAny(p, `\/`) {
		if _, err := os.Stat(p); err != nil {
			return "", false, fmt.Errorf("%s was not found. Is it installed?", filepath.Base(p))
		}
		return p, ext != ".exe" && ext != ".com", nil
	}
	if lp, err := exec.LookPath(p); err == nil {
		return lp, strings.ToLower(filepath.Ext(lp)) != ".exe", nil
	}
	return p, true, nil
}

func procFields(defaultWait bool, defaultTimeout float64) []Field {
	return []Field{
		{Key: "workingDir", Label: "Start in folder", Type: FieldFolder},
		{Key: "wait", Label: "Wait for it to finish", Type: FieldBool, Default: defaultWait,
			Help: "Off: the workflow continues once the program has started (use for apps and dev servers). On: the workflow waits for exit and reports the exit code."},
		{Key: "timeoutSec", Label: "Timeout (seconds, when waiting)", Type: FieldNumber, Default: defaultTimeout, Min: f(1), Max: f(86400)},
	}
}

// runProcess starts cmd. When wait is false it returns once the process has
// started (reaping it in the background); otherwise it waits up to timeout.
func runProcess(ctx context.Context, env *Env, cmd *exec.Cmd, wait bool, timeout time.Duration) (Result, error) {
	if !wait {
		if err := cmd.Start(); err != nil {
			return Result{}, fmt.Errorf("could not start: %w", err)
		}
		pid := cmd.Process.Pid
		go func() { _ = cmd.Wait() }()
		return Result{Status: StatusLaunched, Message: fmt.Sprintf("Started (process %d)", pid)}, nil
	}
	var out bytes.Buffer
	cmd.Stdout = &limitWriter{w: &out, n: 8192}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("could not start: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	if timeout <= 0 {
		timeout = time.Minute
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-done:
		output := strings.TrimSpace(out.String())
		if err != nil {
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return Result{Status: StatusFailed, Output: output, Message: fmt.Sprintf("exited with code %d", ee.ExitCode())}, err
			}
			return Result{Output: output}, err
		}
		return Result{Status: StatusCompleted, Output: output, Message: "Finished (exit code 0)"}, nil
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		<-done
		return Result{}, ctx.Err()
	case <-timer.C:
		_ = cmd.Process.Kill()
		<-done
		return Result{Status: StatusFailed, Output: strings.TrimSpace(out.String()), Message: fmt.Sprintf("timed out after %s and was stopped", timeout)}, context.DeadlineExceeded
	}
}

type limitWriter struct {
	w interface{ Write([]byte) (int, error) }
	n int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.n > 0 {
		k := len(p)
		if k > l.n {
			k = l.n
		}
		l.w.Write(p[:k])
		l.n -= k
	}
	return len(p), nil
}

func launchApp() Handler {
	fields := append([]Field{
		{Key: "path", Label: "Application", Type: FieldApp, Required: true,
			Placeholder: osText(`code, notepad.exe or C:\Program Files\…\app.exe`, `Safari, /Applications/Visual Studio Code.app or a command such as code`),
			Help:        osText("Pick an installed app, an .exe/.lnk path, or a program name on PATH.", "Pick an installed app, an .app path, an app name, or a command-line program on your PATH.")},
		{Key: "args", Label: "Arguments", Type: FieldText, Placeholder: osText(`"C:\My Project" --flag`, `"~/My Project" --flag`),
			Help: "Quoted arguments stay together. They are passed to the program directly, not through a shell."},
	}, procFields(false, 60)...)
	return &fn{
		meta: Meta{Type: TypeLaunchApp, Name: "Launch application", Category: CatCustom, Icon: "AppWindow",
			Description: "Start an installed application or executable, optionally with arguments.", Fields: fields},
		validate: func(c Cfg) error { _, err := SplitArgs(c.Raw("args")); return err },
		available: func(env *Env, c Cfg) error {
			_, _, err := resolveProgram(env, c.Str("path"))
			return err
		},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			prog, viaShell, err := resolveProgram(env, c.Str("path"))
			if err != nil {
				return Result{}, err
			}
			args, _ := SplitArgs(env.Platform.ExpandEnv(c.Raw("args")))
			dir := env.Platform.ExpandEnv(c.Str("workingDir"))
			wait := c.Bool("wait", false)
			if viaShell && env.Platform.OS() == platform.MacOS {
				return launchMacApp(ctx, env, prog, args, dir, wait, time.Duration(c.Int("timeoutSec", 60))*time.Second)
			}
			if viaShell && !wait {
				if err := env.Platform.ShellOpen(prog, JoinArgs(args), dir); err != nil {
					return Result{}, fmt.Errorf("could not launch %s: %w", filepath.Base(prog), err)
				}
				return Result{Status: StatusLaunched, Message: "Launched " + filepath.Base(prog)}, nil
			}
			cmd := exec.Command(prog, args...)
			cmd.Dir = dir
			env.Platform.PrepareCmd(cmd, true, "")
			return runProcess(ctx, env, cmd, wait, time.Duration(c.Int("timeoutSec", 60))*time.Second)
		},
	}
}

func openPath() Handler {
	return &fn{
		meta: Meta{Type: TypeOpenPath, Name: "Open file or folder", Category: CatCustom, Icon: "FolderOpen",
			Description: osText("Open a file with its default app, or a folder in File Explorer.", "Open a file with its default app, or a folder in Finder."),
			Fields:      []Field{{Key: "path", Label: "File or folder", Type: FieldFile, Required: true}}},
		available: func(env *Env, c Cfg) error {
			if _, err := os.Stat(env.Platform.ExpandEnv(c.Str("path"))); err != nil {
				return fmt.Errorf("%s does not exist", c.Str("path"))
			}
			return nil
		},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			p := env.Platform.ExpandEnv(c.Str("path"))
			if err := env.Platform.ShellOpen(p, "", ""); err != nil {
				return Result{}, fmt.Errorf("could not open: %w", err)
			}
			return Result{Status: StatusLaunched, Message: "Opened " + filepath.Base(p)}, nil
		},
	}
}

var shells = []Option{
	{Value: "cmd", Label: "Command Prompt (cmd.exe)", OS: platform.Windows},
	{Value: "powershell", Label: "Windows PowerShell", OS: platform.Windows},
	{Value: "zsh", Label: "zsh (macOS default)", OS: platform.MacOS},
	{Value: "bash", Label: "bash", OS: platform.MacOS},
	{Value: "sh", Label: "sh", OS: platform.MacOS},
	{Value: "pwsh", Label: "PowerShell 7 (pwsh)"},
}

func runCommand() Handler {
	fields := append([]Field{
		{Key: "shell", Label: "Shell", Type: FieldSelect, Required: true, Options: shells, Default: osText("cmd", "zsh")},
		{Key: "command", Label: "Command", Type: FieldTextarea, Required: true, Placeholder: "npm run dev"},
		{Key: "showWindow", Label: osText("Show console window", "Run in a Terminal window"), Type: FieldBool, Default: false},
		{Key: "keepOpen", Label: osText("Keep window open afterwards", "Keep the Terminal window open afterwards"), Type: FieldBool, Default: false},
	}, procFields(true, 60)...)
	return &fn{
		meta: Meta{Type: TypeRunCommand, Name: "Run command", Category: CatDeveloper, Icon: "SquareTerminal", Dangerous: true,
			Description: osText("Run a shell command with cmd, PowerShell or pwsh.", "Run a shell command with zsh, bash, sh or pwsh."), Fields: fields},
		available: func(env *Env, c Cfg) error {
			if err := optionOnOS(env, shells, c.Str("shell"), "shell"); err != nil {
				return err
			}
			if c.Str("shell") == "pwsh" {
				if _, err := lookPath(env, "pwsh"); err != nil {
					return errors.New("PowerShell 7 (pwsh) is not installed")
				}
			}
			return nil
		},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			command := c.Raw("command")
			if env.Platform.OS() == platform.MacOS {
				return runMacCommand(ctx, env, c)
			}
			show := c.Bool("showWindow", false) || c.Bool("keepOpen", false)
			var cmd *exec.Cmd
			switch c.Str("shell") {
			case "powershell", "pwsh":
				exe := "powershell.exe"
				if c.Str("shell") == "pwsh" {
					exe = "pwsh.exe"
				}
				args := []string{"-NoLogo", "-NoProfile"}
				if c.Bool("keepOpen", false) {
					args = append(args, "-NoExit")
				} else {
					args = append(args, "-NonInteractive")
				}
				cmd = exec.Command(exe, append(args, "-Command", command)...)
				env.Platform.PrepareCmd(cmd, show, "")
			default:
				comspec := os.Getenv("ComSpec")
				if comspec == "" {
					comspec = "cmd.exe"
				}
				flag := "/C"
				if c.Bool("keepOpen", false) {
					flag = "/K"
				}
				cmd = exec.Command(comspec)
				// cmd.exe parses its own command line: /S + outer quotes keep
				// the command exactly as typed.
				env.Platform.PrepareCmd(cmd, show, fmt.Sprintf(`%s /D /S %s "%s"`, QuoteArg(comspec), flag, command))
			}
			cmd.Dir = env.Platform.ExpandEnv(c.Str("workingDir"))
			wait := c.Bool("wait", true) && !c.Bool("keepOpen", false)
			return runProcess(ctx, env, cmd, wait, time.Duration(c.Int("timeoutSec", 60))*time.Second)
		},
	}
}

func runScript() Handler {
	fields := append([]Field{
		{Key: "path", Label: "Script", Type: FieldFile, Required: true, Placeholder: osText(`C:\Scripts\backup.ps1`, `~/Scripts/backup.sh`),
			Help: osText(".ps1 runs with Windows PowerShell; .bat/.cmd with cmd.exe; other files with their associated program.",
				"Executable files run directly (their #! line picks the interpreter); .sh/.zsh/.bash with that shell, .py with python3, .applescript/.scpt with osascript, .js with node; other files open in their default app.")},
		{Key: "args", Label: "Arguments", Type: FieldText},
		{Key: "showWindow", Label: osText("Show console window", "Run in a Terminal window"), Type: FieldBool, Default: false},
	}, procFields(true, 300)...)
	return &fn{
		meta: Meta{Type: TypeRunScript, Name: "Run script", Category: CatDeveloper, Icon: "FileCode", Dangerous: true,
			Description: osText("Run a local PowerShell, batch or other script.", "Run a local shell, Python, AppleScript or other script."), Fields: fields},
		validate: func(c Cfg) error { _, err := SplitArgs(c.Raw("args")); return err },
		available: func(env *Env, c Cfg) error {
			if _, err := os.Stat(env.Platform.ExpandEnv(c.Str("path"))); err != nil {
				return fmt.Errorf("script %s was not found", c.Str("path"))
			}
			return nil
		},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			p := env.Platform.ExpandEnv(c.Str("path"))
			args, _ := SplitArgs(env.Platform.ExpandEnv(c.Raw("args")))
			show := c.Bool("showWindow", false)
			if env.Platform.OS() == platform.MacOS {
				return runMacScript(ctx, env, c, p, args)
			}
			var cmd *exec.Cmd
			switch strings.ToLower(filepath.Ext(p)) {
			case ".ps1":
				// Process-scoped bypass so a script the user explicitly
				// configured runs under the default "Restricted" policy;
				// the machine policy is not changed.
				cmd = exec.Command("powershell.exe", append([]string{"-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", p}, args...)...)
				env.Platform.PrepareCmd(cmd, show, "")
			case ".bat", ".cmd":
				comspec := os.Getenv("ComSpec")
				if comspec == "" {
					comspec = "cmd.exe"
				}
				cmd = exec.Command(comspec)
				env.Platform.PrepareCmd(cmd, show, fmt.Sprintf(`%s /D /S /C "%s"`, QuoteArg(comspec), JoinArgs(append([]string{p}, args...))))
			case ".exe", ".com":
				cmd = exec.Command(p, args...)
				env.Platform.PrepareCmd(cmd, show, "")
			default:
				if err := env.Platform.ShellOpen(p, JoinArgs(args), filepath.Dir(p)); err != nil {
					return Result{}, err
				}
				return Result{Status: StatusLaunched, Message: "Opened with its associated program"}, nil
			}
			if d := c.Str("workingDir"); d != "" {
				cmd.Dir = env.Platform.ExpandEnv(d)
			} else {
				cmd.Dir = filepath.Dir(p)
			}
			return runProcess(ctx, env, cmd, c.Bool("wait", true), time.Duration(c.Int("timeoutSec", 300))*time.Second)
		},
	}
}

func hotkey() Handler {
	return &fn{
		meta: Meta{Type: TypeHotkey, Name: "Keyboard shortcut", Category: CatCustom, Icon: "Keyboard",
			Description: osText("Send a key combination to the active window, e.g. Ctrl+Shift+T.", "Send a key combination to the active window, e.g. ⌘⇧T."),
			Fields:      []Field{{Key: "keys", Label: "Shortcut", Type: FieldHotkey, Required: true, Placeholder: "Ctrl+Shift+T"}}},
		validate: func(c Cfg) error { _, err := platform.ParseChord(c.Str("keys")); return err },
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			ch, _ := platform.ParseChord(c.Str("keys"))
			if err := env.Platform.SendChord(ch); err != nil {
				return Result{}, fmt.Errorf("could not send %s: %w", ch, err)
			}
			return Result{Status: StatusCompleted, Message: "Sent " + platform.DisplayChord(ch.String(), env.Platform.OS())}, nil
		},
	}
}

var mediaKeys = map[string]uint16{
	"play_pause": platform.VKMediaPlayPause, "next": platform.VKMediaNext, "previous": platform.VKMediaPrev,
	"stop": platform.VKMediaStop, "volume_up": platform.VKVolumeUp, "volume_down": platform.VKVolumeDown,
	"mute": platform.VKVolumeMute,
}

func media() Handler {
	return &fn{
		meta: Meta{Type: TypeMedia, Name: "Media control", Category: CatMedia, Icon: "Music",
			Description: osText("Play/pause, skip tracks and change volume using Windows media keys.", "Play/pause, skip tracks and change volume using the Mac media keys."),
			Fields: []Field{{Key: "key", Label: "Control", Type: FieldSelect, Required: true, Default: "play_pause", Options: mediaOptions},
				{Key: "repeat", Label: "Repeat (volume steps)", Type: FieldNumber, Default: 1.0, Min: f(1), Max: f(20)}}},
		available: func(env *Env, c Cfg) error { return optionOnOS(env, mediaOptions, c.Str("key"), "media control") },
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			vk := mediaKeys[c.Str("key")]
			n := c.Int("repeat", 1)
			for i := 0; i < n; i++ {
				if err := env.Platform.SendChord(platform.Chord{Key: vk}); err != nil {
					return Result{}, err
				}
			}
			return Result{Status: StatusCompleted, Message: "Sent media key"}, nil
		},
	}
}

// sysImpl is how a system control is performed on one OS.
type sysImpl struct {
	label    string   // shown in the UI; defaults to the op's label
	chord    string   // keyboard shortcut the OS provides ("Win" = Command on macOS)
	uri      string   // or a URI / program to open
	app      string   // macOS: application to open by name
	appArgs  string   // macOS: arguments for app
	command  []string // macOS: program and arguments to run
	lock     bool
	minBuild uint32 // Windows: minimum build, 22000 = Windows 11
	note     string
}

// systemOp is a system control with a Windows and/or macOS implementation.
type systemOp struct {
	label    string
	win, mac *sysImpl
}

const missionControl = "/System/Applications/Mission Control.app/Contents/MacOS/Mission Control"

// Windows 10 1809 = 17763; Windows 11 = 22000.
var systemOps = map[string]systemOp{
	"screenshot": {label: "Take screenshot (saved to Pictures\\Screenshots)", win: &sysImpl{chord: "Win+PrintScreen"},
		mac: &sysImpl{label: "Take screenshot (saved to the Desktop)", chord: "Shift+Win+3"}},
	"snip": {label: "Snip an area (Snipping Tool)", win: &sysImpl{chord: "Shift+Win+S"},
		mac: &sysImpl{label: "Capture an area", chord: "Shift+Win+4"}},
	"snipping_tool": {label: "Open Snipping Tool", win: &sysImpl{uri: `shell:AppsFolder\Microsoft.ScreenSketch_8wekyb3d8bbwe!App`, note: "Store version of Snipping Tool"}},
	"record_screen": {label: "Record screen (Snipping Tool, Windows 11)", win: &sysImpl{chord: "Shift+Win+R", minBuild: 22000, note: "requires Snipping Tool 11.2300 or later"},
		mac: &sysImpl{label: "Screenshot and recording toolbar", chord: "Shift+Win+5"}},
	"record_gamebar": {label: "Record app window (Xbox Game Bar)", win: &sysImpl{chord: "Alt+Win+R", note: "requires Xbox Game Bar; records the focused app or game"}},
	"task_view": {label: "Task View", win: &sysImpl{chord: "Win+Tab"},
		mac: &sysImpl{label: "Mission Control", command: []string{missionControl}}},
	"app_windows":  {label: "App windows (App Exposé)", mac: &sysImpl{command: []string{missionControl, "2"}}},
	"show_desktop": {label: "Show desktop", win: &sysImpl{chord: "Win+D"}, mac: &sysImpl{command: []string{missionControl, "1"}}},
	"minimize_all": {label: "Minimize all windows", win: &sysImpl{chord: "Win+M"},
		mac: &sysImpl{label: "Minimize all windows of the current app", chord: "Alt+Win+M"}},
	"hide_others":       {label: "Hide other apps", mac: &sysImpl{chord: "Alt+Win+H"}},
	"lock":              {label: "Lock computer", win: &sysImpl{lock: true}, mac: &sysImpl{label: "Lock screen", lock: true}},
	"task_manager":      {label: "Task Manager", win: &sysImpl{chord: "Ctrl+Shift+Esc"}, mac: &sysImpl{label: "Activity Monitor", app: "Activity Monitor"}},
	"force_quit":        {label: "Force Quit Applications", mac: &sysImpl{chord: "Alt+Win+Esc"}},
	"settings":          {label: "Windows Settings", win: &sysImpl{uri: "ms-settings:"}, mac: &sysImpl{label: "System Settings", uri: "x-apple.systempreferences:"}},
	"desktop_next":      {label: "Next virtual desktop", win: &sysImpl{chord: "Ctrl+Win+Right"}, mac: &sysImpl{label: "Next Space", chord: "Ctrl+Right"}},
	"desktop_prev":      {label: "Previous virtual desktop", win: &sysImpl{chord: "Ctrl+Win+Left"}, mac: &sysImpl{label: "Previous Space", chord: "Ctrl+Left"}},
	"desktop_new":       {label: "New virtual desktop", win: &sysImpl{chord: "Ctrl+Win+D"}},
	"desktop_close":     {label: "Close virtual desktop", win: &sysImpl{chord: "Ctrl+Win+F4"}},
	"mic_toggle":        {label: "Toggle microphone mute (calls, Windows 11)", win: &sysImpl{chord: "Alt+Win+K", minBuild: 22000, note: "works in apps that support Windows call mute (e.g. Teams)"}},
	"clipboard_history": {label: "Clipboard history", win: &sysImpl{chord: "Win+V"}},
	"notifications":     {label: "Notification center", win: &sysImpl{chord: "Win+N"}},
	"quick_settings":    {label: "Quick settings / Action center", win: &sysImpl{chord: "Win+A"}},
	"search":            {label: "Windows Search", win: &sysImpl{chord: "Win+S"}, mac: &sysImpl{label: "Spotlight", chord: "Win+Space"}},
	"voice_typing":      {label: "Voice typing", win: &sysImpl{chord: "Win+H"}},
	"file_explorer":     {label: "File Explorer", win: &sysImpl{chord: "Win+E"}, mac: &sysImpl{label: "Finder", app: "Finder"}},
	"calculator":        {label: "Calculator", win: &sysImpl{uri: "calculator:"}, mac: &sysImpl{app: "Calculator"}},
	"run_dialog":        {label: "Run dialog", win: &sysImpl{chord: "Win+R"}},
	"emoji":             {label: "Emoji panel", win: &sysImpl{chord: "Win+."}, mac: &sysImpl{label: "Emoji & Symbols", chord: "Ctrl+Win+Space"}},
	"screen_saver":      {label: "Start screen saver", mac: &sysImpl{app: "ScreenSaverEngine"}},
	"sleep_display":     {label: "Turn off the display", mac: &sysImpl{command: []string{"/usr/bin/pmset", "displaysleepnow"}}},
}

var systemOrder = []string{"screenshot", "snip", "snipping_tool", "record_screen", "record_gamebar", "task_view", "app_windows",
	"show_desktop", "minimize_all", "hide_others", "lock", "task_manager", "force_quit", "settings", "desktop_next", "desktop_prev",
	"desktop_new", "desktop_close", "mic_toggle", "clipboard_history", "notifications", "quick_settings", "search",
	"voice_typing", "file_explorer", "calculator", "run_dialog", "emoji", "screen_saver", "sleep_display"}

func (op systemOp) impl(os string) *sysImpl {
	if os == platform.MacOS {
		return op.mac
	}
	return op.win
}

func (op systemOp) labelFor(os string) string {
	if im := op.impl(os); im != nil && im.label != "" {
		return im.label
	}
	return op.label
}

// systemOptions lists each control once per OS it exists on, with that OS's label.
func systemOptions() []Option {
	var opts []Option
	for _, k := range systemOrder {
		op := systemOps[k]
		switch {
		case op.win != nil && op.mac != nil && op.labelFor(platform.Windows) == op.labelFor(platform.MacOS):
			opts = append(opts, Option{Value: k, Label: op.label})
		default:
			if op.win != nil {
				opts = append(opts, Option{Value: k, Label: op.labelFor(platform.Windows), OS: platform.Windows})
			}
			if op.mac != nil {
				opts = append(opts, Option{Value: k, Label: op.labelFor(platform.MacOS), OS: platform.MacOS})
			}
		}
	}
	return opts
}

func system() Handler {
	return &fn{
		meta: Meta{Type: TypeSystem, Name: osText("Windows control", "macOS control"), Category: CatSystem, Icon: "Monitor",
			Description: osText("Screenshots, Task View, virtual desktops, lock, Settings and other Windows features.",
				"Screenshots, Mission Control, Spaces, lock screen, System Settings and other macOS features."),
			Fields: []Field{{Key: "op", Label: "Control", Type: FieldSelect, Required: true, Options: systemOptions(), Default: "task_view"}}},
		available: func(env *Env, c Cfg) error {
			op := systemOps[c.Str("op")]
			im := op.impl(env.Platform.OS())
			if im == nil {
				return fmt.Errorf("%s is not available on %s", op.labelFor(otherOS(env.Platform.OS())), osName(env.Platform.OS()))
			}
			if b := env.Platform.OSBuild(); env.Platform.OS() == platform.Windows && im.minBuild > 0 && b > 0 && b < im.minBuild {
				return fmt.Errorf("%s needs Windows 11", op.label)
			}
			return nil
		},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			key := c.Str("op")
			op := systemOps[key]
			osName := env.Platform.OS()
			im := op.impl(osName)
			if im == nil {
				return Result{}, fmt.Errorf("%s is not available on this system", op.label)
			}
			do := *im
			if key == "notifications" && env.Platform.OSBuild() > 0 && env.Platform.OSBuild() < 22000 {
				do.chord = "Win+A" // Windows 10 Action Center holds notifications
			}
			label := op.labelFor(osName)
			switch {
			case do.lock:
				if err := env.Platform.LockWorkstation(); err != nil {
					return Result{}, err
				}
				return Result{Status: StatusCompleted, Message: "Locked"}, nil
			case do.uri != "":
				if err := env.Platform.ShellOpen(do.uri, "", ""); err != nil {
					return Result{}, err
				}
				return Result{Status: StatusLaunched, Message: "Opened " + label}, nil
			case do.app != "":
				if err := env.Platform.ShellOpen(do.app, do.appArgs, ""); err != nil {
					return Result{}, err
				}
				return Result{Status: StatusLaunched, Message: "Opened " + label}, nil
			case len(do.command) > 0:
				cmd := exec.CommandContext(ctx, do.command[0], do.command[1:]...)
				if out, err := cmd.CombinedOutput(); err != nil {
					return Result{Output: strings.TrimSpace(string(out))}, fmt.Errorf("%s: %w", label, err)
				}
				return Result{Status: StatusCompleted, Message: label}, nil
			default:
				ch, err := platform.ParseChord(do.chord)
				if err != nil {
					return Result{}, err
				}
				if err := env.Platform.SendChord(ch); err != nil {
					return Result{}, err
				}
				msg := "Sent " + platform.DisplayChord(ch.String(), osName)
				if do.note != "" {
					msg += " (" + do.note + ")"
				}
				return Result{Status: StatusCompleted, Message: msg}, nil
			}
		},
	}
}

func typeText() Handler {
	return &fn{
		meta: Meta{Type: TypeTypeText, Name: "Insert text", Category: CatCustom, Icon: "TextCursorInput",
			Description: "Type predefined text (such as an AI prompt or snippet) into the active window.",
			Fields: []Field{
				{Key: "text", Label: "Text", Type: FieldTextarea, Required: true},
				{Key: "method", Label: "Method", Type: FieldSelect, Default: "type", Options: []Option{
					{Value: "type", Label: "Type characters (keeps clipboard)"}, {Value: "paste", Label: "Paste via clipboard (faster, replaces clipboard)"}}},
			}},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			text := c.Raw("text")
			if c.Str("method") == "paste" {
				if err := env.Platform.SetClipboardText(text); err != nil {
					return Result{}, fmt.Errorf("clipboard: %w", err)
				}
				time.Sleep(30 * time.Millisecond)
				paste := platform.Chord{Ctrl: true, Key: 'V'}
				if env.Platform.OS() == platform.MacOS {
					paste = platform.Chord{Win: true, Key: 'V'} // ⌘V
				}
				if err := env.Platform.SendChord(paste); err != nil {
					return Result{}, err
				}
				return Result{Status: StatusCompleted, Message: "Pasted text"}, nil
			}
			if err := env.Platform.TypeText(text); err != nil {
				return Result{}, err
			}
			return Result{Status: StatusCompleted, Message: fmt.Sprintf("Typed %d characters", len([]rune(text)))}, nil
		},
	}
}

func copyText() Handler {
	return &fn{
		meta: Meta{Type: TypeCopyText, Name: "Copy text to clipboard", Category: CatCustom, Icon: "ClipboardCopy",
			Description: "Put predefined text on the clipboard.",
			Fields:      []Field{{Key: "text", Label: "Text", Type: FieldTextarea, Required: true}}},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			if err := env.Platform.SetClipboardText(c.Raw("text")); err != nil {
				return Result{}, fmt.Errorf("clipboard: %w", err)
			}
			return Result{Status: StatusCompleted, Message: "Copied to clipboard"}, nil
		},
	}
}

// Sleep waits for d or until ctx is cancelled.
func Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func wait() Handler {
	return &fn{
		meta: Meta{Type: TypeWait, Name: "Wait", Category: CatCustom, Icon: "Timer",
			Description: "Pause a workflow for a number of milliseconds.",
			Fields:      []Field{{Key: "ms", Label: "Duration (ms)", Type: FieldNumber, Required: true, Default: 1000.0, Min: f(0), Max: f(600000)}}},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			d := time.Duration(c.Int("ms", 1000)) * time.Millisecond
			if err := Sleep(ctx, d); err != nil {
				return Result{}, err
			}
			return Result{Status: StatusCompleted, Message: fmt.Sprintf("Waited %s", d)}, nil
		},
	}
}

func aiVoice() Handler {
	return &fn{
		meta: Meta{Type: TypeAIVoice, Name: "AI voice launcher", Category: CatAI, Icon: "Mic",
			Description: osText("Open an AI app or site, wait for it, then press its voice shortcut or start Windows voice typing. NumDeck can confirm the shortcut was sent, not that voice mode started.",
				"Open an AI app or site, wait for it, then press its voice shortcut. NumDeck can confirm the shortcut was sent, not that voice mode started."),
			Fields: []Field{
				{Key: "target", Label: "AI app or URL", Type: FieldApp, Placeholder: osText("https://chatgpt.com or path to app", "https://chatgpt.com, ChatGPT or Claude"),
					Help: "Leave empty to use only the shortcut / voice typing."},
				{Key: "launchDelayMs", Label: "Wait before shortcut (ms)", Type: FieldNumber, Default: 2500.0, Min: f(0), Max: f(60000)},
				{Key: "shortcut", Label: "Voice shortcut in that app", Type: FieldHotkey, Placeholder: "e.g. the app's push-to-talk shortcut",
					Help: "Use the shortcut the app documents for voice mode; NumDeck sends it to the focused window."},
				{Key: "voiceTyping", Label: "Start Windows voice typing (Win+H)", Type: FieldBool, Default: false, OS: platform.Windows},
			}},
		validate: func(c Cfg) error {
			if c.Str("target") == "" && c.Str("shortcut") == "" && !c.Bool("voiceTyping", false) {
				return errors.New(osText("set an app/URL, a shortcut or voice typing", "set an app/URL or a voice shortcut"))
			}
			if s := c.Str("shortcut"); s != "" {
				if _, err := platform.ParseChord(s); err != nil {
					return err
				}
			}
			if t := c.Str("target"); strings.Contains(t, "://") {
				return validateURL(t)
			}
			return nil
		},
		available: func(env *Env, c Cfg) error {
			if c.Bool("voiceTyping", false) && env.Platform.OS() == platform.MacOS {
				return errors.New("Windows voice typing is not available on macOS; set the app's own voice shortcut instead")
			}
			return nil
		},
		exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
			var steps []string
			if t := c.Str("target"); t != "" {
				target := env.Platform.ExpandEnv(t)
				if !strings.Contains(target, ":") || filepath.IsAbs(target) {
					if p, _, err := resolveProgram(env, target); err == nil {
						target = p
					} else {
						return Result{}, err
					}
				}
				if err := env.Platform.ShellOpen(target, "", ""); err != nil {
					return Result{}, fmt.Errorf("could not open AI app: %w", err)
				}
				steps = append(steps, "opened app")
				if err := Sleep(ctx, time.Duration(c.Int("launchDelayMs", 2500))*time.Millisecond); err != nil {
					return Result{}, err
				}
			}
			if s := c.Str("shortcut"); s != "" {
				ch, _ := platform.ParseChord(s)
				if err := env.Platform.SendChord(ch); err != nil {
					return Result{}, err
				}
				steps = append(steps, "sent "+platform.DisplayChord(ch.String(), env.Platform.OS()))
			}
			if c.Bool("voiceTyping", false) {
				if err := env.Platform.SendChord(platform.Chord{Win: true, Key: 'H'}); err != nil {
					return Result{}, err
				}
				steps = append(steps, "started Windows voice typing")
			}
			return Result{Status: StatusLaunched, Message: strings.Join(steps, ", ") + " (voice activation not verifiable)"}, nil
		},
	}
}
