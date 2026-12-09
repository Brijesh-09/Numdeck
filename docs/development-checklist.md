# Development checklist

| Status | Meaning |
| --- | --- |
| ✅ **done** | Implemented, and covered by automated tests or checked in the macOS dev preview |
| 🟡 **built, untested on Windows** | Implemented and cross-compiled for `windows/amd64`, but never run on Windows |
| 🔵 **built, partly checked on macOS** | Built and launched on the dev Mac; the parts that need Accessibility or a keypad are not tested yet |
| ⏳ **pending** | Not done yet |
| ⛔ **blocked** | Needs something the development machine doesn't have |

Development machine: macOS (arm64). No Windows integration testing has been done. Every 🟡 row
needs the manual pass in [windows-testing-checklist.md](windows-testing-checklist.md), and every
🔵 row the pass in [macos-testing-checklist.md](macos-testing-checklist.md).

## Foundation

| Item | Status | Notes |
| --- | --- | --- |
| Wails v2 + Go + React/TS + Vite project | ✅ | `wails dev` runs on macOS against the real backend |
| Tailwind v4, shadcn-style components (Radix), Lucide, Zustand, sonner | ✅ | Components are hand-written in shadcn style on the `radix-ui` package; the shadcn CLI wasn't used |
| Structured logging (`slog`, rotating file, no sensitive values) | ✅ | |
| Single instance, start minimized, `--debug` | ✅ / 🟡 | Single-instance focus is untested on Windows |

## Keyboard (Phase 1)

| Item | Status | Notes |
| --- | --- | --- |
| Decision engine: keypad scan codes, Num Lock both states, modifiers, injected-input marker, repeat, paired suppression | ✅ | `internal/keyboard/engine_test.go` |
| `WH_KEYBOARD_LL` hook on a dedicated message-loop thread | 🟡 | |
| Hook reinstall on unlock, resume and shortcut re-enable | 🟡 | |
| Hook probe console app (`cmd/numdeck-probe`) | 🟡 | Run it before the full app |
| Activation modes: Num Lock, toggle | ✅ / 🟡 | Logic is tested; the hotkeys are untested on Windows |
| Global hotkeys: toggle, bypass, emergency, overlay, profile, alt-trigger | 🟡 | `RegisterHotKey`; conflicts surface in the UI |
| Temporary bypass, emergency disable | ✅ / 🟡 | |

## Actions and workflows

| Item | Status | Notes |
| --- | --- | --- |
| Extensible registry with schema validation | ✅ | `actions_test.go` |
| 12 action types | ✅ / 🟡 | Validation and dispatch are tested through a recording platform; real OS effects are untested |
| About 70 presets in 6 categories | ✅ | Every preset validates in tests |
| Windows 10 / 11 capability checks (`minBuild`) | ✅ | Tested with fake build numbers |
| Workflow engine: order, continue-on-error, timeout, cancel, no duplicate runs, events | ✅ | `-race` tests |
| Per-step and whole-key test runs from the editor | ✅ | Checked in the dev preview; the backend reports "not supported" on macOS, as expected |
| Dangerous-action review for imports | ✅ | |

## UI

| Item | Status | Notes |
| --- | --- | --- |
| 3×3 keypad dashboard, live state, flash on fire | ✅ | Vitest and the dev preview |
| Drag to swap; drag from the library onto a key | ✅ | Swap checked in the dev preview |
| Key editor: steps, reorder, schema forms, hotkey recorder, app picker, file and folder browse, colours and icons | ✅ / 🟡 | The app picker lists nothing off Windows |
| Live backend validation (for example a `javascript:` URL is rejected and Save is disabled) | ✅ | Dev preview |
| Profiles page: create, rename, duplicate, delete, hotkey, import, export | ✅ | Vitest and the dev preview |
| Settings page (general, keyboard, overlay, data, diagnostics) | ✅ | |
| Onboarding (keypad detection, template choice) | ✅ | Vitest and the dev preview |
| Light, dark and system theme; keyboard navigation; ARIA labels | ✅ | Narrator is untested |

## Native shell integration

| Item | Status | Notes |
| --- | --- | --- |
| Docked overlay: edge handle, click to open, drag to snap, grip resize, clickable keys, DPI aware | 🟡 | Layout/snap logic unit-tested; Win32 windows not run |
| Tray icon, menu, balloon notifications, `TaskbarCreated` re-add | 🟡 | |
| Close and minimize to tray (window subclass) | 🟡 | |
| Launch on startup (HKCU Run) | 🟡 | |

## Persistence

| Item | Status | Notes |
| --- | --- | --- |
| Versioned schema, v1 → v2 migration | ✅ | `storage_test.go` |
| Atomic save, backup, corrupt-file recovery | ✅ | Tested on macOS; Windows rename retry is untested |
| Import/export format with size limit, ID regeneration, name de-duplication | ✅ | `manager_test.go` |

## Testing, docs, packaging

| Item | Status | Notes |
| --- | --- | --- |
| Go unit tests (`go test -race ./...`) | ✅ | |
| Frontend tests (Vitest, 18) and `tsc -b` | ✅ | Includes Mac chord display, option filtering and Mac wording |
| `GOOS=windows` build and vet | ✅ | Only the expected `unsafe.Pointer` vet notes |
| Docs: README, architecture, actions, Windows and macOS checklists, limitations | ✅ | |
| Windows executable cross-compiled | ✅ | `wails build -platform windows/amd64` |
| NSIS installer | ⛔ | Needs `makensis` (not installed here) or a Windows build machine. Run `wails build -platform windows/amd64 -nsis` |
| Manual Windows test pass | ⛔ | Needs Windows 10 and 11 machines |
| Code signing | ⏳ | Needs a certificate |
| End-to-end UI tests in WebView2 | ⏳ | Not set up; Vitest covers flows against mocked bindings |

## macOS support

| Item | Status | Notes |
| --- | --- | --- |
| macOS build (`wails build -platform darwin/arm64`) | ✅ | `NumDeck.app`, bundle id `app.numdeck`, macOS 11+, ad-hoc signed |
| OS-aware actions, presets, templates and default hotkeys | ✅ | Go tests: `TestMacMetadata`, `TestMacExecution`, `TestMacCommandRuns`, `TestMacPresets`, `TestTemplatesPerOS` |
| Chord ↔ Mac key code mapping, Carbon modifiers, ⌃⌥⇧⌘ display | ✅ | `TestMacMapping`, `TestDisplayChord` |
| Keypad decision logic (`DecideMac`, Clear as soft Num Lock) | ✅ | `TestDecideMac` |
| Mac UI wording (onboarding, sidebar, settings, permission banner) | ✅ | Vitest, and checked in the running app |
| Accessibility detection and banner | ✅ | Checked in the running app without the permission |
| Accessibility granted → tap installs without restart | 🔵 | Needs the user to grant the permission |
| Keypad interception (event tap) | 🔵 | Needs Accessibility and a keypad |
| Global hotkeys (Carbon) | 🔵 | Registered without conflicts in the running app; firing them not tested |
| Docked overlay (`NSPanel`s, SF Symbols) | ✅ | In the running app: handle on the right edge, click opens the deck, key 7 ran Calculator, drag snapped to left, grip resize to 138 %, close, Edge setting moved it to the bottom; all saved. Spaces/full-screen not tested |
| Menu bar item and menu | 🔵 | Created at start-up; not inspected |
| Opening apps (`system` › Calculator) | ✅ | Ran from the key editor's Test button |
| Commands, scripts, Terminal window | 🔵 | `TestMacCommandRuns` runs a real zsh command; Terminal not tested |
| Sending keys, text, media keys | 🔵 | Needs Accessibility |
| Open at login (LaunchAgent) | 🔵 | Not switched on during testing, to avoid changing the login items |
| Notifications | 🔵 | Only in the `.app` bundle; not triggered |
| Developer ID signing and notarization | ⏳ | Needs an Apple Developer account |
