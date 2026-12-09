//go:build windows

// numdeck-probe is the Phase 1 feasibility prototype: a console program that
// installs NumDeck's keyboard engine without any UI so the interception
// behaviour can be validated on a real Windows machine.
//
//	go build -o numdeck-probe.exe ./cmd/numdeck-probe
//	numdeck-probe.exe            (Ctrl+C to quit and release the hook)
//
// With Num Lock on, keypad 1-9 are swallowed and logged; keypad 1 also opens
// https://example.com in the default browser. Num Lock off, the number row,
// modifiers and Shift+keypad keep native behaviour.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"numdeck/internal/keyboard"
	"numdeck/internal/platform"
	"numdeck/internal/platform/win32"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	loop := win32.NewLoop()
	if err := loop.Start(); err != nil {
		fmt.Println("native loop:", err)
		os.Exit(1)
	}
	sig := keyboard.NewSignals(64)
	eng := keyboard.NewEngine(sig)
	st := keyboard.State{Enabled: true, Mode: keyboard.ModeNumLock, PreventRepeat: true}
	for k := 1; k <= 9; k++ {
		st.Assigned[k] = true
	}
	eng.SetState(st)
	hook := keyboard.NewHook(loop, eng, log)
	if err := hook.Install(); err != nil {
		fmt.Println("hook:", err)
		os.Exit(1)
	}
	plat := platform.New(loop.HostWindow)
	hk := keyboard.NewHotkeys(loop)
	errs := hk.Set([]keyboard.HotkeyBinding{{Name: "emergency", Chord: "Ctrl+Alt+Shift+F12", Fn: func() {
		eng.Update(func(s *keyboard.State) { s.Enabled = false })
		fmt.Println("EMERGENCY DISABLE: keypad restored")
	}}})
	fmt.Println("hotkey errors:", errs)
	fmt.Printf("Hook installed. Num Lock is %v. Press keypad 1-9. Ctrl+C to quit.\n", eng.NumLock())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go keyboard.NewDispatcher(sig, func(k int) {
		fmt.Printf("keypad %d intercepted\n", k)
		if k == 1 {
			if err := plat.ShellOpen("https://example.com", "", ""); err != nil {
				fmt.Println("open:", err)
			}
		}
	}, func(on bool) { fmt.Println("Num Lock:", on) }).Run(ctx)
	<-ctx.Done()
	hook.Uninstall()
	loop.Stop()
	fmt.Println("hook released, dropped events:", sig.Dropped.Load())
}
