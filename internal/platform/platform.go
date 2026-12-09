// Package platform abstracts the OS services NumDeck actions need. Windows
// uses Win32 APIs, macOS uses Quartz event services and LaunchServices; other
// OSes get a stub that returns ErrUnsupported so logic can be tested anywhere.
package platform

import (
	"errors"
	"os/exec"
	"runtime"
)

// Operating systems NumDeck supports.
const (
	Windows = "windows"
	MacOS   = "darwin"
)

// Current is the OS that action metadata, presets and templates are built
// for. It is runtime.GOOS except in tests, which may override it.
var Current = runtime.GOOS

// ErrUnsupported is returned for functionality the current OS lacks.
var ErrUnsupported = errors.New("not supported on this operating system")

// App is an installed application (Start Menu shortcut on Windows, .app
// bundle on macOS).
type App struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Platform is the OS service surface used by actions.
type Platform interface {
	// ShellOpen opens a URL, file, folder or program through the shell
	// (ShellExecuteW "open"). args may be empty.
	ShellOpen(target, args, dir string) error
	// SendChord presses and releases a key combination.
	SendChord(c Chord) error
	// TypeText types Unicode text into the focused window.
	TypeText(text string) error
	// SetClipboardText replaces the clipboard with text.
	SetClipboardText(text string) error
	// LockWorkstation locks the session.
	LockWorkstation() error
	// PrepareCmd applies OS process attributes (e.g. hiding the console).
	// rawCmdLine, if set, replaces the command line verbatim (needed for
	// cmd.exe /C, whose quoting rules differ from normal argv escaping).
	PrepareCmd(cmd *exec.Cmd, showWindow bool, rawCmdLine string)
	// OSBuild returns the Windows build number, or the macOS major version
	// (14 for Sonoma, 15 for Sequoia...); 0 if unknown.
	OSBuild() uint32
	// ListApps lists installed applications.
	ListApps() ([]App, error)
	// ExpandEnv expands %VAR% (Windows) or $VAR and ~ (macOS) references.
	ExpandEnv(s string) string
	// OS returns Windows or MacOS (or another GOOS for stubs).
	OS() string
}
