//go:build darwin

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"numdeck/internal/platform/macos"
)

type macPlatform struct{}

// New returns the macOS platform. The owner argument is unused (Windows
// clipboard ownership).
func New(owner func() uintptr) Platform { return macPlatform{} }

func (macPlatform) OS() string { return MacOS }

// hasScheme reports whether s looks like a URL ("https://", "mailto:",
// "x-apple.systempreferences:") rather than a path or app name.
func hasScheme(s string) bool {
	i := strings.Index(s, ":")
	if i <= 1 || strings.HasPrefix(s, "/") || strings.HasPrefix(s, "~") {
		return false
	}
	for _, c := range s[:i] {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

// ShellOpen opens a URL, file, folder or application through LaunchServices
// (/usr/bin/open). A bare name ("Safari", "Visual Studio Code") or an .app
// path is opened as an application, with args passed after --args.
func (p macPlatform) ShellOpen(target, args, dir string) error {
	target = p.ExpandEnv(target)
	var argv []string
	switch {
	case hasScheme(target):
		argv = []string{target}
	case strings.HasSuffix(strings.ToLower(strings.TrimRight(target, "/")), ".app"):
		argv = []string{"-a", target}
	case !strings.Contains(target, "/"):
		argv = []string{"-a", target} // application name
	default:
		argv = []string{target}
	}
	if args != "" {
		if argv[0] != "-a" {
			// Opening a document with arguments: open it with its default app.
			return fmt.Errorf("arguments can only be passed to applications")
		}
		split, err := SplitArgs(args)
		if err != nil {
			return err
		}
		argv = append(argv, append([]string{"--args"}, split...)...)
	}
	return RunOpen(dir, argv...)
}

func macFlags(c Chord) uint64 {
	var f uint64
	if c.Ctrl {
		f |= macos.FlagControl
	}
	if c.Alt {
		f |= macos.FlagOption
	}
	if c.Shift {
		f |= macos.FlagShift
	}
	if c.Win {
		f |= macos.FlagCommand
	}
	return f
}

// SendChord presses a key combination. "Win" is the Command key. Modifier
// key events are posted around the key so system shortcuts (Mission Control,
// screenshots) see them as well as applications.
func (macPlatform) SendChord(c Chord) error {
	if nx, ok := MacMediaKey(c.Key); ok && !c.Ctrl && !c.Alt && !c.Shift && !c.Win {
		if !macos.AccessibilityTrusted(false) {
			return macos.ErrNoAccessibility
		}
		return macos.PostMedia(nx)
	}
	code, ok := MacKeyCode(c.Key)
	if !ok {
		return fmt.Errorf("%s has no equivalent on a Mac keyboard", c)
	}
	if !macos.AccessibilityTrusted(false) {
		return macos.ErrNoAccessibility
	}
	type mod struct {
		on   bool
		code uint16
		flag uint64
	}
	mods := []mod{{c.Ctrl, MacControl, macos.FlagControl}, {c.Alt, MacOption, macos.FlagOption},
		{c.Shift, MacShift, macos.FlagShift}, {c.Win, MacCommand, macos.FlagCommand}}
	var flags uint64
	for _, m := range mods {
		if m.on {
			flags |= m.flag
			if err := macos.PostKey(m.code, true, flags); err != nil {
				return err
			}
		}
	}
	if err := macos.PostKey(code, true, macFlags(c)); err != nil {
		return err
	}
	if err := macos.PostKey(code, false, macFlags(c)); err != nil {
		return err
	}
	for i := len(mods) - 1; i >= 0; i-- {
		if mods[i].on {
			flags &^= mods[i].flag
			if err := macos.PostKey(mods[i].code, false, flags); err != nil {
				return err
			}
		}
	}
	return nil
}

// TypeText types Unicode text; newlines and tabs are sent as Return and Tab.
func (macPlatform) TypeText(text string) error {
	if !macos.AccessibilityTrusted(false) {
		return macos.ErrNoAccessibility
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var run []rune
	flush := func() error {
		if len(run) == 0 {
			return nil
		}
		err := macos.PostText(string(run))
		run = run[:0]
		return err
	}
	press := func(code uint16) error {
		if err := macos.PostKey(code, true, 0); err != nil {
			return err
		}
		return macos.PostKey(code, false, 0)
	}
	for _, r := range text {
		switch r {
		case '\n', '\t':
			if err := flush(); err != nil {
				return err
			}
			code := uint16(0x24) // Return
			if r == '\t' {
				code = 0x30
			}
			if err := press(code); err != nil {
				return err
			}
			time.Sleep(5 * time.Millisecond)
		default:
			run = append(run, r)
		}
	}
	return flush()
}

func (macPlatform) SetClipboardText(text string) error { return macos.SetClipboard(text) }

// LockWorkstation locks the screen. The system call needs no permission; if
// it is unavailable, Ctrl+Cmd+Q (the standard Lock Screen shortcut) is sent.
func (p macPlatform) LockWorkstation() error {
	if macos.LockScreen() {
		return nil
	}
	return p.SendChord(Chord{Ctrl: true, Win: true, Key: 'Q'})
}

// PrepareCmd is a no-op: macOS processes started by NumDeck have no console.
func (macPlatform) PrepareCmd(cmd *exec.Cmd, showWindow bool, rawCmdLine string) {}

func (macPlatform) OSBuild() uint32 { return uint32(macos.MajorVersion()) }

// ExpandEnv expands ~ and $VAR / ${VAR}.
func (macPlatform) ExpandEnv(s string) string {
	if s == "~" || strings.HasPrefix(s, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			s = home + s[1:]
		}
	}
	return os.ExpandEnv(s)
}

// ListApps lists .app bundles in the standard application folders.
func (macPlatform) ListApps() ([]App, error) {
	home, _ := os.UserHomeDir()
	roots := []string{"/Applications", "/Applications/Utilities", "/System/Applications",
		"/System/Applications/Utilities", filepath.Join(home, "Applications")}
	seen := map[string]bool{}
	var apps []App
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if !strings.HasSuffix(name, ".app") {
				// One level of folders such as "/Applications/Adobe Photoshop 2025".
				if e.IsDir() && !strings.HasPrefix(name, ".") && root == "/Applications" {
					sub, _ := os.ReadDir(filepath.Join(root, name))
					for _, s := range sub {
						if strings.HasSuffix(s.Name(), ".app") {
							n := strings.TrimSuffix(s.Name(), ".app")
							if !seen[strings.ToLower(n)] && !strings.Contains(strings.ToLower(n), "uninstall") {
								seen[strings.ToLower(n)] = true
								apps = append(apps, App{Name: n, Path: filepath.Join(root, name, s.Name())})
							}
						}
					}
				}
				continue
			}
			n := strings.TrimSuffix(name, ".app")
			if seen[strings.ToLower(n)] {
				continue
			}
			seen[strings.ToLower(n)] = true
			apps = append(apps, App{Name: n, Path: filepath.Join(root, name)})
		}
	}
	sort.Slice(apps, func(i, j int) bool { return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name) })
	return apps, nil
}
