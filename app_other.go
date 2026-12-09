//go:build !darwin

package main

func (a *App) installHook() (needsPermission bool, err error) { return false, a.hook.Install() }

func activateApp() {}

// RequestAccessibility is only needed on macOS.
func (a *App) RequestAccessibility() {}

// watchWindow: on Windows the minimize hook and hideWindow/showWindow report
// the window's state.
func (a *App) watchWindow() {}
