// Package win32 contains the raw Win32 bindings and the native UI thread
// ("Loop") NumDeck uses for its keyboard hook, global hotkeys, tray icon and
// overlay window. Everything here is Windows-only; this file exists so the
// package can be listed on other platforms.
//
// Only 64-bit Windows (amd64, arm64) is supported: the INPUT struct layout
// below assumes 8-byte pointers.
package win32
