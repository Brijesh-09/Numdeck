# Architecture

NumDeck is a Wails v2 app with a Go backend and a React + TypeScript frontend, rendered in WebView2
on Windows and WKWebView on macOS.

- Windows integration uses `golang.org/x/sys/windows` and direct Win32 calls, with no cgo.
- macOS integration is one Objective-C file, `internal/platform/macos/native.m`, called through cgo.
  See [macOS](#macos) below.

## Why Wails v2

Wails v2 is the stable release line. The features NumDeck needs are already there:

- `SingleInstanceLock`
- a custom `WindowClassName`
- `StartHidden`
- `OnBeforeClose`
- WebView2 bootstrap in the NSIS template

Tray, overlay and hooks are implemented directly on Win32, so v3's built-in tray API was not needed.

## Process layout

```
main.go             flags, data dir, logging, wails.Run
app.go              App: owns all services, Wails bindings (39), events
internal/
  storage/          Config schema (v2), validation, migrations, atomic JSON repository
  profiles/         Manager: every mutation = clone → mutate → validate → save → swap; templates; import/export
  actions/          Registry of action types, presets, Executor (per-step run with NeedsReview guard)
  workflows/        Engine: runs a key's steps in a goroutine with context, timeout, cancel, events
  keyboard/         Engine (pure decision logic), Hook (WH_KEYBOARD_LL), Hotkeys (RegisterHotKey), Dispatcher
  platform/         Platform interface: ShellExecute, SendInput, clipboard, Start Menu scan…
  platform/win32/   Message-loop thread + hidden host window, GDI helpers, raw Win32 bindings
  overlay/          Docked handle + deck: shared layout/snap maths (overlay.go), layered GDI windows on Windows
  tray/             Shell_NotifyIcon tray icon and menu; minimize-to-tray window subclass
  startup/          HKCU\…\Run registration
  logging/          slog to rotating file
cmd/numdeck-probe/  Console prototype for validating the hook on real hardware
frontend/           React app (Vite, Tailwind v4, shadcn-style components, Zustand)
```

Native files come in three variants:

- `_windows.go` for Win32
- `_darwin.go` for macOS
- `_other.go` (`!windows && !darwin`) for everything else

So the module builds and tests everywhere. On Linux the `_other.go` versions return "native
integration unavailable".

## Native thread

`win32.Loop` locks one OS thread (`runtime.LockOSThread`). On that thread it:

- creates a hidden top-level host window. It is not message-only, because message-only windows miss the
  `TaskbarCreated` and `WM_POWERBROADCAST` broadcasts
- pumps messages

All of these live on that thread:

- the low-level keyboard hook
- `RegisterHotKey` hotkeys
- the tray icon
- the overlay window
- session and power notifications

Other goroutines reach the thread with `loop.Invoke` (synchronous) or `loop.Post` (asynchronous). Both are delivered with a `WM_APP+1` message.

## Key path

1. **Hook callback.**
   - `Hook.proc` builds a `RawEvent` and calls `Engine.Decide`.
   - `Decide` only reads atomics and hook-thread-local state, so it returns within microseconds.
     This matters because Windows removes hooks that exceed `LowLevelHooksTimeout`.
2. **Matching.** A key is a candidate when all of these hold:
   - Its scan code is 0x47–0x51 (the keypad block) and it doesn't have the extended flag.
     This matches both `VK_NUMPAD7` and `VK_HOME`, so it works in either Num Lock state.
   - It is not NumDeck's own injected input: `dwExtraInfo` is not `InjectedMarker`.
   - No Ctrl, Alt, Shift or Win key is held. Windows' fake-shift events are ignored when tracking this.
   - Shortcut mode is active: Num Lock is on, or toggle mode is on, and no bypass is running.
   - The active profile has that key assigned.
3. **Suppression.**
   - Matching key-downs are swallowed. The matching key-up is remembered and swallowed too, even
     if the state changes in between, so no application sees a stray key-up or a stuck key.
   - With `preventRepeat`, auto-repeat downs are swallowed without firing.
4. **Signalling.**
   - `Decide` does a non-blocking send of a `Signal` on a bounded channel.
   - When the channel is full, the event is counted as dropped and never blocks the hook.
   - `keyboard.Dispatcher` reads the channel on a normal goroutine and calls `App.onKey`.
5. **Execution.**
   - `App.onKey` resolves the assignment and hands it to `workflows.Engine.Start`.
   - The source `key:<profile>:<key>` blocks a duplicate run while one is in progress.
   - The workflow runs each step through `actions.Executor`, which looks up the handler in the registry.
   - Run events (`started`, `step`, `finished`) go to the UI, the overlay highlight and,
     on failure while the window is hidden, a tray balloon.

### Hook resilience

- The hook is reinstalled when the session is unlocked (`WTSRegisterSessionNotification`) and on
  resume from sleep (`WM_POWERBROADCAST`). Windows can silently drop a hook at those points.
- `Engine.ResetKeys` clears held-key state so a key-up lost during the gap can't wedge anything.

### Num Lock state

- The engine keeps a cache. It updates it from the keypad's own VK, because `VK_NUMPAD1`
  means Num Lock is on and `VK_END` with a keypad scan code means it is off.
- After a Num Lock key-up it also re-reads `GetKeyState(VK_NUMLOCK)` on the loop thread.

## macOS

The same services run on macOS. Only the native layer differs.

```
internal/platform/macos/    native.h / native.m (Objective-C, manual retain/release) + macos.go (cgo bridge)
internal/platform/          platform_darwin.go: /usr/bin/open, Quartz key events, NSPasteboard, .app scan
                            keys_mac.go: Windows VK ↔ macOS key code tables, Carbon modifiers, ⌃⌥⇧⌘ display
internal/keyboard/          hook_darwin.go (event tap), hotkeys_darwin.go (Carbon), engine_mac.go (DecideMac)
internal/tray/              tray_darwin.go: NSStatusItem menu
internal/overlay/           overlay_darwin.go + symbols.go: handle and deck NSPanels drawn natively, SF Symbols.
                            Go decides state and geometry (DockLayout, SnapToEdge); native.m only draws and
                            reports clicks, drops and resizes back through ndGoOverlay. nd_watch_windows
                            reports the main window's visibility and replaces Wails' close handler so the
                            close button orders the window out instead of hiding the whole app
internal/startup/           startup_darwin.go: ~/Library/LaunchAgents/app.numdeck.launcher.plist
app_darwin.go               Accessibility check, polling and the System Settings prompt
```

- **Threads.**
  - Cocoa owns the main thread, which Wails runs. `win32.Loop` is a no-op on macOS: `Invoke`
    runs inline and `Post` uses a goroutine.
  - UI calls (status item, overlay, notifications) hop to the main thread with
    `dispatch_async`. Where Go needs a result, it waits up to 2 s.
- **Keypad.**
  - A `CGEventTap` at session level runs on its own locked OS thread with `CFRunLoopRun`. It sees
    key-down, key-up and modifier-change events.
  - The callback calls `Engine.DecideMac`, which maps Mac keypad key codes 0x53–0x5C to the
    same keypad events the Windows hook produces, and returns at once. So matching, suppression
    and signalling are shared with Windows (see [Key path](#key-path)).
  - The number row has different key codes, so it is never matched.
- **Num Lock.**
  - Macs have no Num Lock state. `Hook` calls `Engine.UseSoftNumLock()`, so keypad keys no longer
    infer the state.
  - Clear (0x47), which is the Num Lock key on PC keypads, flips NumDeck's own state.
- **Own input.** Events NumDeck posts carry `0x4E554D44` ("NUMD") in
  `kCGEventSourceUserData`. The tap passes them through, like `dwExtraInfo` on Windows.
- **Resilience.** When macOS disables the tap (`kCGEventTapDisabledByTimeout` or `ByUserInput`),
  the callback re-enables it and the engine clears held-key state.
- **Permission.**
  - Without Accessibility the tap isn't created and `AppState.needsPermission` is set.
  - `watchAccessibility` polls `AXIsProcessTrusted` every 2 s and installs the tap when the
    permission appears.
  - Nothing prompts at start-up. The prompt only appears when the user clicks "Open System
    Settings".
- **Hotkeys** use Carbon `RegisterEventHotKey`, which needs no permission. Chords keep their
  Windows virtual-key form in the config, so profiles move between systems: `Win` is ⌘ and `Alt`
  is ⌥. `MacKeyCode` translates them when registering and sending.
- **Sending keys.** `CGEventPost` sends chords and Unicode text. Media keys are sent as
  `NSSystemDefined` events with `NX_KEYTYPE_*` codes.
- **OS-aware registry.** `platform.Current` (normally `runtime.GOOS`; tests override it) chooses:
  - action wording, and the options and fields for each OS
  - presets and profile templates
  - default hotkeys: on a Mac ⌃⌥⌘K, ⌃⌥⌘B, ⌃⌥⇧⌘K and ⌃⌥⌘O, because F-keys there need fn

## Persistence

- **Writes.** `storage.Repository.Save`:
  1. validates the config
  2. copies the current `config.json` to `config.backup.json`, itself atomically
  3. writes a temp file in the same folder and calls `fsync`
  4. renames the temp file over `config.json`
  5. retries the rename briefly, because antivirus or indexers can hold the file on Windows
- **Loads.**
  1. Parse the file and migrate it (`Migrate`: v1 → v2 turns single `action` into `steps`), then validate.
  2. If that fails, try the backup.
  3. If that also fails, use the defaults.
  4. An unreadable file is renamed to `config.corrupt-<timestamp>.json`, never overwritten.
     The UI shows a warning.
- **Updates.** `profiles.Manager` holds the current `*Config` behind a mutex. Each change:
  1. deep-clones the config
  2. mutates the clone
  3. normalizes and validates it
  4. saves it
  5. swaps the pointer

  A failed save leaves the in-memory state untouched.
- **Applying.** `App.applyConfig` pushes the new config to:
  - the keyboard engine (atomics)
  - hotkeys (re-registered only when the binding signature changes)
  - the overlay, the tray and startup registration
  - the UI (`state` event)

## Frontend

- `services/api.ts` is the only module that touches the generated `wailsjs` bindings and runtime
  events. Tests mock this one module.
- `stores/app.ts` is a Zustand store that holds:
  - the backend `AppState`
  - the selected key and its draft assignment
  - run progress and flash state per key
- Features:
  - keypad grid with tiles
  - action library
  - key editor with steps, schema-driven config forms, hotkey capture and an app picker
  - profiles, settings, onboarding
- Validation runs on the backend (`ValidateAssignment`, `ValidateStep`) while you type, so the UI
  and runtime apply the same rules.
- The CSP in `index.html` allows only same-origin scripts. External links go through
  `OpenExternal`, which allows https only.

## Security model

- Actions run with the user's privileges. NumDeck never asks for elevation.
- `run_command` and `run_script` are marked dangerous:
  - Imported profiles mark such steps `needsReview`.
  - The executor refuses to run them until the user approves the key.
- `open_url` rejects `javascript:`, `vbscript:`, `data:` and `file:` schemes.
- Logs record the action type and outcome, never the command text, typed text or clipboard contents.
- Import is capped at 2 MB, validated against the schema, and given fresh IDs.
