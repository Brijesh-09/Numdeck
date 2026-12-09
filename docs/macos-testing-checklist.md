# macOS testing checklist

Manual checks for the macOS build. Work through them on a Mac with a numeric keypad: an Apple
Magic Keyboard with Numeric Keypad, a USB keypad, or a PC keyboard.

Items marked **✓ dev Mac** were checked on the development Mac (macOS 27, Apple silicon) with a
scratch data folder. They had no Accessibility permission and no keypad attached. Everything
else still needs a person at a keyboard.

## Setup

```bash
wails build -platform darwin/arm64      # or darwin/amd64, or darwin/universal
open build/bin/NumDeck.app
```

To test with a throwaway config:

```bash
open -n --env NUMDECK_DATA_DIR=/tmp/numdeck-test build/bin/NumDeck.app
```

The build is ad-hoc signed. Each rebuild is a new code signature, so macOS may treat it as a
new app. After rebuilding, remove NumDeck from System Settings › Privacy & Security ›
Accessibility and add it again.

## Launch and permission

- [x] App starts and shows onboarding with Mac wording (Clear key, menu bar, "Open at login"). **✓ dev Mac**
- [x] Without Accessibility, a banner says what is needed. The sidebar shows "Needs Accessibility permission" with a grey status dot. **✓ dev Mac**
- [ ] "Open System Settings" shows the macOS prompt and opens Privacy & Security › Accessibility.
- [ ] After NumDeck is switched on there, the banner disappears within about 2 s, with no restart, and the keypad starts working.
- [ ] Removing the permission while NumDeck runs: the keypad stops being intercepted and typing still works.

## Keypad interception (needs Accessibility)

- [ ] With NumDeck on, keypad 1–9 run their actions and the focused app does not receive the digit.
- [ ] Number-row 1–9 still type digits.
- [ ] Keypad 0, `.`, `+`, `-`, `*`, `/`, `=` and Enter type normally.
- [ ] ⌃, ⌥, ⇧ or ⌘ plus a keypad key passes through.
- [ ] Unassigned keys type their digit.
- [ ] **Clear** pauses NumDeck: the sidebar shows "Paused: press Clear to resume" and the keypad types digits. Pressing Clear again resumes.
- [ ] Clear itself does not reach the focused app while it toggles NumDeck.
- [ ] Holding a key with "Prevent repeats" on runs the action once.
- [ ] Toggle mode: ⌃⌥⌘K switches shortcut mode; Clear no longer matters.
- [ ] Bypass (⌃⌥⌘B) lets the keypad type for the set number of seconds.
- [ ] Emergency off (⌃⌥⇧⌘K) restores the keypad immediately.
- [ ] Number-row trigger, if enabled (for example ⌃⌥ + 1…9), runs keys 1–9.
- [ ] In a password field (Secure Input) keys pass through. This is expected; see limitations.
- [ ] After sleep and wake, interception still works.

## Global hotkeys (no permission needed)

- [x] Toggle, bypass, emergency and overlay hotkeys register without errors. **✓ dev Mac** (no conflict shown in Settings)
- [ ] Each one fires from another app.
- [ ] A profile hotkey switches profiles from anywhere.
- [ ] Picking a chord another app already owns shows "already in use" under the field.

## Menu bar

- [ ] The grid icon appears in the menu bar and is filled while NumDeck is active.
- [ ] The menu lists Open, shortcut toggle, overlay, Settings, the profiles (active one checked) and Quit, and each item works.
- [ ] Closing the window hides it; NumDeck keeps running in the menu bar. Open brings the window back to the front.

## Overlay

- [x] The NumDeck tab sits on the right edge; clicking it opens the deck beside it (228×212 at 100 %). **✓ dev Mac**
- [x] Clicking key 7 on the deck ran Calculator. **✓ dev Mac**
- [x] Dragging the tab to the left edge snapped it there; edge, offset and display were saved. **✓ dev Mac**
- [x] Dragging the corner grip resized the deck (138 %, saved); × closed it. **✓ dev Mac**
- [x] Settings › Overlay › Edge = Bottom moved the tab above the Dock; the deck opened above it. **✓ dev Mac**
- [ ] It never takes focus (typing in another app continues after clicking a deck key).
- [ ] Defaults (new or v3 config): opacity 50 %, the deck is click-through, the icon shows only
      while the NumDeck window is closed (red button, ⌘H or minimised) and hides when it reopens.
- [ ] With click-through on, pressing a keypad key pops the deck up briefly.
- [x] Opening the deck moves the icon into its header (left of the profile name); clicking it
      there minimises the deck back to the edge icon. **✓ dev Mac**
- [x] The window's close button only closes the window (the app is not hidden), so clicking the
      edge icon opens the deck without bringing the window back. **✓ dev Mac**
- [ ] With "Dock to screen edge" off, clicks pass through the pop-up deck.
- [ ] It appears on every Space and over full-screen apps.
- [ ] Position, monitor and opacity settings apply; a pressed key flashes.
- [ ] The overlay hotkey (⌃⌥⌘O) toggles it.

## Actions

- [x] `system` › Calculator opens Calculator ("completed"). **✓ dev Mac**
- [ ] `open_url`: https, mailto and app schemes (`slack:`, `spotify:`).
- [ ] `launch_app`: by name ("Safari"), by `.app` path, and a PATH tool (`code`) with arguments.
- [ ] `open_path`: a folder opens in Finder.
- [ ] `run_command`: zsh, bash and sh. Homebrew tools resolve (`/opt/homebrew/bin`). "Show window" opens Terminal.
- [ ] `run_script`: `.sh`, `.command`, `.py`, `.applescript`. Non-executable files open in their default app.
- [ ] `hotkey`: ⌘⇧T reopens a browser tab (needs Accessibility).
- [ ] `media`: play/pause, next, previous, volume, mute.
- [ ] `system`: screenshot, area capture, Mission Control, App Exposé, show desktop, Spotlight, Emoji & Symbols, next/previous Space, lock screen, Force Quit, screen saver, display sleep.
- [ ] `type_text`: typed mode and paste mode (⌘V), including emoji and accents.
- [ ] `ai_voice`: opens the app or site and sends its shortcut. The Windows voice-typing option is hidden.
- [ ] A profile imported from Windows: Windows-only choices (cmd, Task View on Windows, voice typing) show "only available on Windows" instead of failing silently.

## Settings and data

- [ ] "Open at login" creates `~/Library/LaunchAgents/app.numdeck.launcher.plist` and NumDeck starts at the next login. Switching it off removes the file.
- [ ] "Open at login" is refused with a clear message when NumDeck runs from a temporary or `go run` folder.
- [x] Configuration folder and diagnostics show macOS values (event tap, WKWebView). **✓ dev Mac**
- [ ] Export, import and reset work as on Windows.
- [ ] Notifications appear (only in the `.app` bundle, not with `wails dev`).
