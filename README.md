# NumDeck

NumDeck turns keypad keys 1–9 of a standard keyboard into a 3×3 command deck for Windows and
macOS. Each key can open an app or website, control the system or media playback, send a
shortcut, type text, run a command or script, start an AI voice workflow, or run a multi-step
workflow. It needs no extra hardware and no account, and everything stays on the computer.

> **Status:**
> - **Windows:** the Windows-specific parts (keyboard hook, tray, overlay, `SendInput`,
>   registry, installer) cross-compile for `windows/amd64` but **have not yet been run on a real
>   Windows machine**. Work through [docs/windows-testing-checklist.md](docs/windows-testing-checklist.md).
> - **macOS:** the app was built and launched on a Mac (Apple silicon). Onboarding, settings, the
>   permission flow, global hotkey registration, the overlay and opening apps were checked there.
>   **Keypad interception has not been tested yet**: it needs the Accessibility permission and a
>   keypad. Work through [docs/macos-testing-checklist.md](docs/macos-testing-checklist.md).
>
> Current status is tracked in [docs/development-checklist.md](docs/development-checklist.md).

## Features

- **Global numpad interception.** On Windows a low-level keyboard hook (`WH_KEYBOARD_LL`), on
  macOS a Quartz event tap, takes over keypad 1–9 only. The number row, Num Lock off, modifier chords, unassigned keys and
  NumDeck's own injected input all keep their normal behaviour.
- **Activation modes.**
  - Num Lock mode (default): shortcuts are active while Num Lock is on. Macs have no Num Lock,
    so there the keypad's Clear key (Num Lock on PC keypads) pauses and resumes NumDeck.
  - Toggle mode: a global hotkey switches shortcuts on and off.
  - Both modes add a temporary bypass ("type numbers for 30 s") and an emergency off hotkey.
- **3×3 dashboard** in the physical keypad layout:
  - drag to swap keys, or drag from the action library onto a key
  - duplicate, test and clear keys
  - live highlight when a key fires
- **12 generic action types**, extensible through a registry, plus presets for each system:
  Google Meet, Gmail, ChatGPT, Claude, VS Code, Task View or Mission Control, virtual desktops
  or Spaces, media keys and more. Options that exist on only one system are labelled; a profile
  from the other system still loads and says which steps need changing.
- **Workflows.** A key can run several steps in order, with per-step test, reorder,
  continue-on-error, a total timeout and cancellation. The same key can't start the same
  workflow twice at once.
- **Docked overlay.** The NumDeck icon floats on the edge of the screen (no border or background)
  while the NumDeck window is closed. Click it to open the deck against that edge; the icon moves
  into the deck's header, where clicking it again minimises the deck back to the edge. By default the deck is
  a 50 %-opacity, click-through display: it pops up briefly when you press a keypad key, and the
  mouse passes through it. Turn off "Click through the deck" to click its keys, close it with ×
  and resize it from the corner.
  - Drag the tab to any edge (left, right, top or bottom) and any display; it snaps there and remembers the spot.
  - Settings › Overlay sets the deck size (70–160 %), opacity, click-through, and whether the icon
    shows while the window is open.
  - It is always on top and never takes focus (a layered window on Windows, `NSPanel`s on macOS).
  - The tab glows when a key runs (red on failure).
  - With "Dock to screen edge" off, the deck pops up briefly in a fixed corner and is click-through, as in earlier versions.
- **Profiles.**
  - Five templates: Productivity, Developer, Personal, AI Tools, Content Creator.
  - Per-profile hotkeys.
  - Import and export as JSON. Imported command and script steps are blocked until you review them.
- **System tray / menu bar**: switch profiles, toggle shortcuts, open settings, quit. NumDeck
  can start at sign-in: a per-user `Run` entry on Windows, a LaunchAgent on macOS.
- **Safe persistence**:
  - versioned JSON config with migrations
  - atomic writes and a backup
  - a corrupt file is kept aside and NumDeck falls back to the backup instead of losing data

## Requirements

| For | You need |
| --- | --- |
| Running on Windows | Windows 10 (1809+) or Windows 11, 64-bit, with the WebView2 runtime (preinstalled on Windows 11; the installer can bootstrap it) |
| Running on macOS | macOS 11 Big Sur or later, Apple silicon or Intel. The keypad and keyboard actions need the Accessibility permission. |
| Building | Go 1.26+ (per `go.mod`), Node.js 20+, Wails CLI v2.10+ (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`) |
| Windows installer | NSIS (`makensis`) on PATH |
| macOS build | Xcode Command Line Tools (`xcode-select --install`), for cgo |

## Development

```bash
cd numdeck
cd frontend && npm install && cd ..
wails dev
```

On macOS or Linux, `wails dev` runs the full UI against the real Go backend: config,
profiles, validation, workflows. Windows-only features report "native integration
unavailable", and a banner says so. Set `NUMDECK_DATA_DIR` to keep development data out of
your real profile:

```bash
NUMDECK_DATA_DIR=/tmp/numdeck-dev wails dev
```

Command-line flags: `--minimized` starts NumDeck in the tray or menu bar; `--debug` turns on
verbose logging.

Data lives in `%LOCALAPPDATA%\NumDeck\` on Windows and `~/Library/Application Support/NumDeck/`
on macOS:

- `config.json`
- `config.backup.json`
- `logs/numdeck.log` (rotates at 1 MB)
- `WebView2\` (Windows only)

## Tests

```bash
go test -race ./...
```

```bash
cd frontend && npm test
```

```bash
cd frontend && npx tsc -b
```

```bash
GOOS=windows GOARCH=amd64 go vet ./...
```

Run `go vet ./...` on a Mac as well: the macOS code uses cgo and is only compiled there.

The Go tests cover:

- the keyboard decision engine, which is pure and platform-independent
- chord parsing, action validation and execution against a recording platform
- the workflow engine (ordering, failure, cancel, timeout, duplicate runs)
- profile operations and import, storage, migrations and corrupt-file recovery

The Vitest suite covers the main UI flows against a mocked binding layer.

## Building for Windows

On Windows:

```bash
wails build -clean -platform windows/amd64 -nsis
```

This produces `build/bin/NumDeck.exe` and `build/bin/NumDeck-amd64-installer.exe`.

The installer:

- is defined in `build/windows/installer/project.nsi`
- installs per user without admin rights
- bootstraps WebView2 if it is missing
- removes the startup entry on uninstall, and keeps user data

Cross-compiling from macOS or Linux works for the executable. The installer step also needs
`makensis` installed:

```bash
wails build -clean -platform windows/amd64 -nsis -skipbindings
```

Code signing is not configured. An unsigned build triggers SmartScreen warnings.

## Building for macOS

On a Mac:

```bash
wails build -clean -platform darwin/arm64      # Apple silicon
wails build -clean -platform darwin/universal  # Apple silicon and Intel
```

This produces `build/bin/NumDeck.app` (bundle id `app.numdeck`). Copy it to `/Applications`,
open it, and allow it under System Settings › Privacy & Security › Accessibility (named "Device Control and Data Access" on newer macOS). NumDeck
notices the permission within a couple of seconds, so it needs no restart.

- The build is only ad-hoc signed. Downloaded copies are blocked by Gatekeeper until you
  right-click › Open, or sign and notarize them with a Developer ID.
- Every rebuild changes the signature, so macOS may ask for Accessibility again. If the keypad
  stops working after a rebuild, remove NumDeck from the Accessibility list and add it again.
- `wails dev` works for UI work, but notifications need the `.app` bundle.

### Hook probe (Phase 1 check)

`cmd/numdeck-probe` is a console program that runs only the keyboard engine. Run it on Windows
before testing the full app:

```bash
GOOS=windows GOARCH=amd64 go build -o numdeck-probe.exe ./cmd/numdeck-probe
```

## Documentation

- [Architecture](docs/architecture.md)
- [Action registry: adding action types and presets](docs/actions.md)
- [Manual Windows test checklist](docs/windows-testing-checklist.md)
- [Manual macOS test checklist](docs/macos-testing-checklist.md)
- [Known limitations](docs/limitations.md)
- [Development checklist](docs/development-checklist.md)
