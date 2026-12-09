//go:build windows

package platform

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"

	"numdeck/internal/platform/win32"
)

// InjectedMarker must match keyboard.InjectedMarker; duplicated to avoid an
// import cycle. Events carrying it are ignored by NumDeck's hook.
const InjectedMarker uintptr = 0x4E554D44

type winPlatform struct {
	clipboardOwner func() uintptr
}

// New returns the Windows platform. owner returns an HWND to own the
// clipboard (may return 0).
func New(owner func() uintptr) Platform {
	return &winPlatform{clipboardOwner: owner}
}

func (p *winPlatform) ShellOpen(target, args, dir string) error {
	var a, d *uint16
	if args != "" {
		a = win32.UTF16(args)
	}
	if dir != "" {
		d = win32.UTF16(dir)
	}
	// ShellExecute returns >32 on success; x/sys wraps the error.
	return windows.ShellExecute(0, win32.UTF16("open"), win32.UTF16(target), a, d, windows.SW_SHOWNORMAL)
}

// extendedVK lists keys that need KEYEVENTF_EXTENDEDKEY when synthesized.
func extendedVK(vk uint16) bool {
	switch {
	case vk >= VKPrior && vk <= VKDown, vk == VKInsert, vk == VKDelete,
		vk == VKLWin, vk == VKRWin, vk == VKApps, vk == 0x6F, vk == VKNumLock,
		vk == VKRControl, vk == VKRMenu, vk == VKSnapshot,
		vk >= 0xA6 && vk <= 0xB7:
		return true
	}
	return false
}

func keyEvent(vk uint16, up bool) win32.KeyEvent {
	ev := win32.KeyEvent{VK: vk, Scan: win32.MapVirtualKey(vk)}
	if extendedVK(vk) {
		ev.Flags |= win32.KEYEVENTF_EXTENDEDKEY
	}
	if up {
		ev.Flags |= win32.KEYEVENTF_KEYUP
	}
	return ev
}

func (p *winPlatform) SendChord(c Chord) error {
	var mods []uint16
	if c.Ctrl {
		mods = append(mods, VKLControl)
	}
	if c.Alt {
		mods = append(mods, VKLMenu)
	}
	if c.Shift {
		mods = append(mods, VKLShift)
	}
	if c.Win {
		mods = append(mods, VKLWin)
	}
	var evs []win32.KeyEvent
	for _, m := range mods {
		evs = append(evs, keyEvent(m, false))
	}
	evs = append(evs, keyEvent(c.Key, false), keyEvent(c.Key, true))
	for i := len(mods) - 1; i >= 0; i-- {
		evs = append(evs, keyEvent(mods[i], true))
	}
	return win32.SendKeyboardInputs(evs, InjectedMarker)
}

func (p *winPlatform) TypeText(text string) error {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var evs []win32.KeyEvent
	flush := func() error {
		err := win32.SendKeyboardInputs(evs, InjectedMarker)
		evs = evs[:0]
		return err
	}
	for _, r := range text {
		if r == '\n' {
			evs = append(evs, keyEvent(VKReturn, false), keyEvent(VKReturn, true))
			continue
		}
		if r == '\t' {
			evs = append(evs, keyEvent(VKTab, false), keyEvent(VKTab, true))
			continue
		}
		for _, u := range windowsUTF16(r) {
			evs = append(evs,
				win32.KeyEvent{Scan: u, Flags: win32.KEYEVENTF_UNICODE},
				win32.KeyEvent{Scan: u, Flags: win32.KEYEVENTF_UNICODE | win32.KEYEVENTF_KEYUP})
		}
		// Send in chunks so slow targets keep up.
		if len(evs) >= 200 {
			if err := flush(); err != nil {
				return err
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	return flush()
}

func windowsUTF16(r rune) []uint16 { return utf16.Encode([]rune{r}) }

func (p *winPlatform) SetClipboardText(text string) error {
	var owner uintptr
	if p.clipboardOwner != nil {
		owner = p.clipboardOwner()
	}
	return win32.SetClipboardText(owner, text)
}

func (p *winPlatform) OS() string { return Windows }

func (p *winPlatform) LockWorkstation() error { return win32.LockWorkStation() }

func (p *winPlatform) OSBuild() uint32 {
	return windows.RtlGetVersion().BuildNumber
}

func (p *winPlatform) PrepareCmd(cmd *exec.Cmd, showWindow bool, rawCmdLine string) {
	attr := &syscall.SysProcAttr{CmdLine: rawCmdLine}
	if !showWindow {
		attr.HideWindow = true
		attr.CreationFlags = windows.CREATE_NO_WINDOW
	} else {
		attr.CreationFlags = windows.CREATE_NEW_CONSOLE
	}
	cmd.SysProcAttr = attr
}

func (p *winPlatform) ExpandEnv(s string) string {
	out, err := windowsExpand(s)
	if err != nil {
		return s
	}
	return out
}

func windowsExpand(s string) (string, error) {
	if !strings.Contains(s, "%") {
		return s, nil
	}
	src := win32.UTF16(s)
	n, err := windows.ExpandEnvironmentStrings(src, nil, 0)
	if err != nil || n == 0 {
		return s, err
	}
	buf := make([]uint16, n)
	if _, err := windows.ExpandEnvironmentStrings(src, &buf[0], n); err != nil {
		return s, err
	}
	return windows.UTF16ToString(buf), nil
}

// ListApps scans the per-user and all-users Start Menu for shortcuts. Store
// (UWP) apps are not listed; they can be launched via their protocol or
// shell:AppsFolder path with the "Launch application" action.
func (p *winPlatform) ListApps() ([]App, error) {
	roots := []string{
		filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs`),
		filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`),
	}
	seen := map[string]bool{}
	var apps []App
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".lnk" && ext != ".url" && ext != ".appref-ms" {
				return nil
			}
			name := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
			ln := strings.ToLower(name)
			if strings.Contains(ln, "uninstall") || strings.HasPrefix(ln, "readme") || seen[ln] {
				return nil
			}
			seen[ln] = true
			apps = append(apps, App{Name: name, Path: path})
			return nil
		})
	}
	sort.Slice(apps, func(i, j int) bool { return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name) })
	return apps, nil
}
