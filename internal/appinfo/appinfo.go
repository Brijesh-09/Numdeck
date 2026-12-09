// Package appinfo holds build metadata.
package appinfo

// Version is set at build time with -ldflags "-X numdeck/internal/appinfo.Version=x.y.z".
var Version = "1.0.0"

const (
	Name             = "NumDeck"
	SupportedWindows = "Windows 10 (version 1809 or later) and Windows 11, 64-bit, with the Microsoft Edge WebView2 Runtime"
	SupportedMac     = "macOS 11 Big Sur or later (Apple silicon or Intel)"
	License          = "MIT License"
	// MainWindowClass is the Win32 class name of the main window, used to
	// find it for minimize-to-tray.
	MainWindowClass = "NumDeckMainWindow"
	// SingleInstanceID identifies NumDeck for single-instance enforcement.
	SingleInstanceID = "numdeck-5f6b3a0e-2c1d-4e8a-9b7f-0d3c2a1e4f56"
)
