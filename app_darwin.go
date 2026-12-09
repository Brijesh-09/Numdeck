//go:build darwin

package main

import (
	"errors"
	"time"

	"numdeck/internal/platform"
	"numdeck/internal/platform/macos"
)

const accessibilityPane = "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"

// installHook installs the keyboard event tap. Without the Accessibility
// permission it reports needsPermission and keeps checking, so the keypad
// starts working as soon as the user grants it, without a restart.
func (a *App) installHook() (needsPermission bool, err error) {
	err = a.hook.Install()
	if errors.Is(err, macos.ErrNoAccessibility) {
		go a.watchAccessibility()
		return true, nil
	}
	return false, err
}

func (a *App) watchAccessibility() {
	for !a.quitting.Load() {
		time.Sleep(2 * time.Second)
		if !macos.AccessibilityTrusted(false) {
			continue
		}
		if err := a.hook.Install(); err != nil {
			continue // macOS can take a moment to apply the change
		}
		a.log.Info("accessibility permission granted; keyboard event tap installed")
		a.needsPermission.Store(false)
		a.applyConfig(a.cur.Load())
		return
	}
}

// activateApp brings NumDeck to the front (it may be hidden with ⌘H or by
// closing the window).
func activateApp() { macos.Activate() }

// RequestAccessibility shows macOS's permission prompt and opens the
// Accessibility pane of System Settings.
func (a *App) RequestAccessibility() {
	if macos.AccessibilityTrusted(true) {
		return
	}
	_ = platform.RunOpen("", accessibilityPane)
}

// watchWindow follows the NumDeck window being closed (it only hides on
// macOS), minimised or reopened, which Wails doesn't report.
func (a *App) watchWindow() { macos.WatchWindows(a.setWindowVisible) }
