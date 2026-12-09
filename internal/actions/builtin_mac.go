package actions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"numdeck/internal/platform"
)

// osText picks the Windows or macOS wording for metadata, by the OS the
// registry is built for (platform.Current).
func osText(windows, mac string) string {
	if platform.Current == platform.MacOS {
		return mac
	}
	return windows
}

func osName(os string) string {
	if os == platform.MacOS {
		return "macOS"
	}
	return "Windows"
}

func otherOS(os string) string {
	if os == platform.MacOS {
		return platform.Windows
	}
	return platform.MacOS
}

// optionOnOS reports a configured select value that only exists on the other
// OS (for example a profile imported from Windows that uses cmd on a Mac).
func optionOnOS(env *Env, opts []Option, value, what string) error {
	cur := env.Platform.OS()
	for _, o := range opts {
		if o.Value == value && (o.OS == "" || o.OS == cur) {
			return nil
		}
	}
	for _, o := range opts {
		if o.Value == value {
			return fmt.Errorf("the %s %q is only available on %s; pick another in the editor", what, o.Label, osName(o.OS))
		}
	}
	return nil
}

var mediaOptions = []Option{
	{Value: "play_pause", Label: "Play / pause"}, {Value: "next", Label: "Next track"},
	{Value: "previous", Label: "Previous track"}, {Value: "stop", Label: "Stop", OS: platform.Windows},
	{Value: "volume_up", Label: "Volume up"}, {Value: "volume_down", Label: "Volume down"},
	{Value: "mute", Label: "Mute / unmute"},
}

// Apps started from Finder or at login get a minimal PATH; add the usual
// Homebrew and local folders so commands like code, node or python3 resolve.
var macExtraPath = []string{"/opt/homebrew/bin", "/opt/homebrew/sbin", "/usr/local/bin"}

func macPATH() string {
	parts := filepath.SplitList(os.Getenv("PATH"))
	have := map[string]bool{}
	for _, p := range parts {
		have[p] = true
	}
	for _, p := range macExtraPath {
		if !have[p] {
			parts = append(parts, p)
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, p := range []string{filepath.Join(home, ".local", "bin"), filepath.Join(home, "bin")} {
			if !have[p] {
				parts = append(parts, p)
			}
		}
	}
	return strings.Join(parts, string(os.PathListSeparator))
}

func macEnv() []string {
	env := os.Environ()
	out := env[:0:0]
	for _, kv := range env {
		if !strings.HasPrefix(kv, "PATH=") {
			out = append(out, kv)
		}
	}
	return append(out, "PATH="+macPATH())
}

// lookPath finds a program, on macOS also in the extra folders.
func lookPath(env *Env, name string) (string, error) {
	if env.Platform.OS() != platform.MacOS {
		return exec.LookPath(name)
	}
	for _, dir := range filepath.SplitList(macPATH()) {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

// resolveMacProgram classifies an application reference: an .app bundle or
// an app name (viaShell, opened with /usr/bin/open -a), or an executable.
func resolveMacProgram(p string) (path string, viaShell bool, err error) {
	trimmed := strings.TrimRight(p, "/")
	if strings.HasSuffix(strings.ToLower(trimmed), ".app") {
		if strings.Contains(trimmed, "/") {
			if _, err := os.Stat(trimmed); err != nil {
				return "", false, fmt.Errorf("%s was not found. Is it installed?", filepath.Base(trimmed))
			}
			return trimmed, true, nil
		}
		return strings.TrimSuffix(trimmed, ".app"), true, nil
	}
	if strings.Contains(p, "/") {
		st, err := os.Stat(p)
		if err != nil {
			return "", false, fmt.Errorf("%s was not found", p)
		}
		if st.IsDir() || st.Mode()&0o111 == 0 {
			return p, true, nil // a document or folder: open it
		}
		return p, false, nil
	}
	for _, dir := range filepath.SplitList(macPATH()) {
		c := filepath.Join(dir, p)
		if st, err := os.Stat(c); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return c, false, nil
		}
	}
	return p, true, nil // an application name such as "Safari"
}

// launchMacApp opens an app bundle or app name through LaunchServices.
func launchMacApp(ctx context.Context, env *Env, app string, args []string, dir string, wait bool, timeout time.Duration) (Result, error) {
	if !wait {
		if err := env.Platform.ShellOpen(app, JoinArgs(args), dir); err != nil {
			return Result{}, fmt.Errorf("could not open %s: %w", filepath.Base(app), err)
		}
		return Result{Status: StatusLaunched, Message: "Opened " + strings.TrimSuffix(filepath.Base(app), ".app")}, nil
	}
	argv := []string{"-W", "-a", app}
	if len(args) > 0 {
		argv = append(argv, append([]string{"--args"}, args...)...)
	}
	cmd := exec.Command("/usr/bin/open", argv...)
	cmd.Dir = dir
	return runProcess(ctx, env, cmd, true, timeout)
}

var macShells = map[string]string{"zsh": "/bin/zsh", "bash": "/bin/bash", "sh": "/bin/sh"}

// shQuote quotes s for POSIX shells.
func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// openInTerminal runs a shell command line in a new Terminal window via a
// temporary .command file (no Automation permission needed).
func openInTerminal(dir, commandLine string, keepOpen bool) (Result, error) {
	f, err := os.CreateTemp("", "numdeck-*.command")
	if err != nil {
		return Result{}, err
	}
	var b strings.Builder
	b.WriteString("#!/bin/zsh -l\n")
	if dir != "" {
		b.WriteString("cd " + shQuote(dir) + " || exit 1\n")
	}
	b.WriteString(commandLine + "\n")
	if !keepOpen {
		b.WriteString("exit\n")
	}
	if _, err := f.WriteString(b.String()); err != nil {
		f.Close()
		return Result{}, err
	}
	f.Close()
	if err := os.Chmod(f.Name(), 0o700); err != nil {
		return Result{}, err
	}
	// Terminal reads the file when it starts the shell; remove it afterwards.
	time.AfterFunc(time.Minute, func() { _ = os.Remove(f.Name()) })
	if err := platform.RunOpen("", "-a", "Terminal", f.Name()); err != nil {
		return Result{}, fmt.Errorf("could not open Terminal: %w", err)
	}
	return Result{Status: StatusLaunched, Message: "Running in a Terminal window"}, nil
}

func runMacCommand(ctx context.Context, env *Env, c Cfg) (Result, error) {
	command := c.Raw("command")
	dir := env.Platform.ExpandEnv(c.Str("workingDir"))
	shell := c.Str("shell")
	if c.Bool("showWindow", false) || c.Bool("keepOpen", false) {
		line := command
		if exe, ok := macShells[shell]; ok && shell != "zsh" {
			line = exe + " -c " + shQuote(command)
		} else if shell == "pwsh" {
			line = "pwsh -NoLogo -Command " + shQuote(command)
		}
		return openInTerminal(dir, line, c.Bool("keepOpen", false))
	}
	var cmd *exec.Cmd
	if exe, ok := macShells[shell]; ok {
		// -l loads the login profile (Homebrew, nvm, pyenv set PATH there).
		cmd = exec.Command(exe, "-l", "-c", command)
	} else if shell == "pwsh" {
		p, err := lookPath(env, "pwsh")
		if err != nil {
			return Result{}, errors.New("PowerShell 7 (pwsh) is not installed")
		}
		cmd = exec.Command(p, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", command)
	} else {
		return Result{}, fmt.Errorf("the %s shell is not available on macOS", shell)
	}
	cmd.Dir = dir
	cmd.Env = macEnv()
	return runProcess(ctx, env, cmd, c.Bool("wait", true), time.Duration(c.Int("timeoutSec", 60))*time.Second)
}

// macInterpreter picks how to run a script file.
func macInterpreter(env *Env, p string) ([]string, error) {
	st, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(p))
	byExt := map[string]string{".sh": "/bin/sh", ".zsh": "/bin/zsh", ".command": "/bin/zsh", ".bash": "/bin/bash",
		".applescript": "/usr/bin/osascript", ".scpt": "/usr/bin/osascript"}
	if exe, ok := byExt[ext]; ok && (st.Mode()&0o111 == 0 || ext == ".applescript" || ext == ".scpt") {
		return []string{exe, p}, nil
	}
	if st.Mode()&0o111 != 0 && !st.IsDir() && ext != ".app" {
		return []string{p}, nil // #! line chooses the interpreter
	}
	if exe, ok := byExt[ext]; ok {
		return []string{exe, p}, nil
	}
	tools := map[string]string{".py": "python3", ".js": "node", ".rb": "ruby", ".pl": "perl", ".ps1": "pwsh"}
	if tool, ok := tools[ext]; ok {
		exe, err := lookPath(env, tool)
		if err != nil {
			return nil, fmt.Errorf("%s is needed to run %s files but was not found", tool, ext)
		}
		if tool == "pwsh" {
			return []string{exe, "-NoLogo", "-NoProfile", "-File", p}, nil
		}
		return []string{exe, p}, nil
	}
	return nil, nil // open with its default app
}

func runMacScript(ctx context.Context, env *Env, c Cfg, p string, args []string) (Result, error) {
	argv, err := macInterpreter(env, p)
	if err != nil {
		return Result{}, err
	}
	if argv == nil {
		if err := platform.RunOpen(filepath.Dir(p), p); err != nil {
			return Result{}, err
		}
		return Result{Status: StatusLaunched, Message: "Opened with its default app"}, nil
	}
	argv = append(argv, args...)
	dir := filepath.Dir(p)
	if d := c.Str("workingDir"); d != "" {
		dir = env.Platform.ExpandEnv(d)
	}
	if c.Bool("showWindow", false) {
		quoted := make([]string, len(argv))
		for i, a := range argv {
			quoted[i] = shQuote(a)
		}
		return openInTerminal(dir, strings.Join(quoted, " "), true)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = macEnv()
	return runProcess(ctx, env, cmd, c.Bool("wait", true), time.Duration(c.Int("timeoutSec", 300))*time.Second)
}
