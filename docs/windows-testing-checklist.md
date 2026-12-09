# Manual Windows test checklist

None of the items below has been run yet. NumDeck was built and unit-tested on macOS; the
Windows code cross-compiles but has not run on Windows. Record each result as **pass**, **fail**
(with notes and `logs\numdeck.log`), or **n/a**, along with:

- the Windows version and build
- whether the keyboard has a keypad
- the display scaling

Test on at least Windows 10 22H2 and Windows 11 23H2 or later, and on one machine with two
monitors at different scaling.

## 0. Hook probe (do this first)

1. Build the probe: `GOOS=windows GOARCH=amd64 go build -o numdeck-probe.exe ./cmd/numdeck-probe`. Run it from a console.
2. Num Lock **on**:
   - [ ] Keypad 1–9 are swallowed in Notepad and logged.
   - [ ] Keypad 1 opens example.com.
3. Num Lock **off**:
   - [ ] Keypad 1–9 work as arrows, Home, End, PgUp and PgDn in Notepad, and the probe ignores them.
4. [ ] Number-row 1–9 always type digits.
5. Keypad 0, `.`, `+`, `-`, `*`, `/` and Enter:
   - [ ] They are never intercepted.
   - [ ] Keypad Enter is not mistaken for Enter, and the arrow-key cluster is not mistaken for the keypad.
6. [ ] Shift+keypad and Ctrl+keypad keep their native behaviour.
7. [ ] Hold keypad 5 for 2 s: one action, no auto-repeat flood, no key stuck afterwards.
8. [ ] Toggle Num Lock rapidly while pressing keypad keys: no stuck keys, and the state is reported correctly.
9. [ ] Lock and unlock the session (Win+L), then sleep and resume: the hook still works and the log shows "reinstalling keyboard hook".
10. [ ] Ctrl+C exits the probe and the keypad returns to normal.

## 1. Install and first run

- [ ] The NSIS installer runs without admin rights and installs per-user to `%LOCALAPPDATA%\Programs\NumDeck`. WebView2 is bootstrapped if it is missing.
- [ ] Start Menu and desktop shortcuts work.
- [ ] Uninstall (Settings → Apps) removes the app and the startup entry, and keeps user data in `%LOCALAPPDATA%\NumDeck`.
- [ ] First launch shows onboarding.
- [ ] Onboarding's keypad test detects a keypad press in both Num Lock states.
- [ ] Choosing a template creates the expected keys.
- [ ] A second launch focuses the existing window instead of starting a second instance (single-instance lock).
- [ ] SmartScreen behaviour for the unsigned build is noted.

## 2. Keyboard behaviour in the full app

- [ ] Each template's keys fire from:
  - Notepad
  - Chrome/Edge
  - File Explorer
  - VS Code
  - a fullscreen game or video
- [ ] Unassigned keys type numbers normally.
- [ ] Toggle mode: Ctrl+Alt+F9 switches shortcuts on and off; the tray icon and the UI badge follow.
- [ ] Bypass: Ctrl+Alt+F11 lets keypad keys type numbers for 30 s, then shortcuts resume.
- [ ] Emergency: Ctrl+Alt+Shift+F12 turns shortcuts off immediately and shows a notification.
- [ ] Alt-trigger setting: modifier + 1–9 fires keys on a keyboard with no keypad.
- [ ] Hotkey clash: register Ctrl+Alt+F9 in another app first. NumDeck shows a hotkey error instead of failing silently.
- [ ] Profile hotkeys switch profiles from any app.
- [ ] Elevated window focused (Task Manager, or an admin cmd): note behaviour. Expected: keys pass through, because UIPI blocks the hook. See limitations.
- [ ] UAC prompt / secure desktop: NumDeck does not interfere.
- [ ] Remote Desktop and VM windows: note behaviour.

## 3. Actions

### Open and launch

- [ ] `open_url`:
  - https opens in the default browser
  - `ms-settings:display` opens Settings
  - `mailto:` opens the mail client
- [ ] `launch_app`:
  - `notepad` (PATH)
  - `code` (App Paths / PATH)
  - full path with spaces and arguments
  - App picker lists Start Menu apps
- [ ] `open_path`: a folder opens in Explorer; a .pdf opens in its default app.

### Commands and scripts

- [ ] `run_command` with cmd:
  - quoting with `&&`, `|` and `%PATH%`
  - output is captured in the test result
  - the timeout stops a long command
- [ ] `run_command` with PowerShell and with pwsh (if installed).
- [ ] `run_script`:
  - .ps1 under the Restricted policy
  - .bat with arguments
  - .py through its file association

### Keys, text and Windows controls

- [ ] `hotkey`:
  - Ctrl+Shift+T reopens a tab
  - Win+Tab opens Task View
  - Win-key chords don't leave the Start menu open
- [ ] `media`:
  - play/pause, next and previous with Spotify or a browser
  - volume up/down with repeat
- [ ] `system`, every op. Note the Windows 10 versus 11 differences:
  - `record_screen` and `mic_toggle` fail with a clear message on Windows 10
  - `notifications` opens the Action Center on Windows 10
- [ ] `type_text`:
  - Unicode (emoji, accents) in Notepad and a browser
  - paste mode restores nothing (by design) and works in Office
- [ ] `copy_text`, `wait`.
- [ ] `ai_voice`:
  - opens ChatGPT or Claude
  - sends the configured shortcut after the delay
  - Win+H starts voice typing
  - result says "sent", not "voice started"

### Workflows

- [ ] A 4-step workflow runs in order.
- [ ] A failing step stops the run, unless continue-on-error is set; then the status is "partial".
- [ ] Cancel from the UI stops a long `wait`.
- [ ] Pressing the key again while it runs is rejected, not queued.

## 4. Overlay

- [ ] The NumDeck tab sits on the right edge, centred. Clicking it opens the deck beside it; clicking again or × closes it.
- [ ] Defaults: opacity 50 %, clicks pass through the deck, and pressing a keypad key pops it up briefly.
- [ ] Opening the deck moves the icon into its header, above the deck; clicking it there minimises the deck.
- [ ] The icon shows only while the NumDeck window is closed to the tray or minimised, and hides when it reopens.
- [ ] With "Click through the deck" off, clicking a key on the deck runs it, and focus stays in the window you were using.
- [ ] Dragging the tab to each edge (and to a second monitor) snaps it there; the spot is saved after a restart.
- [ ] Dragging the deck's corner grip resizes it; Settings › Overlay › Deck size follows.
- [ ] Ctrl+Alt+F10 opens and closes the deck without stealing focus: typing in Notepad continues.
- [ ] With "Dock to screen edge" off: the deck pops up briefly, clicks pass through it, and every corner and the centre work.
- [ ] Monitor choice: primary, a specific monitor, or the one following the mouse.
- [ ] Text is crisp at 100 %, 150 % and 200 % scaling, and on mixed-DPI monitors.
- [ ] Icons render: the Segoe Fluent Icons font on Windows 11, MDL2 on Windows 10.
- [ ] Highlight flashes the pressed key. A failure shows red.
- [ ] Persistent mode stays visible. Auto-hide respects the duration.
- [ ] Not visible in Alt+Tab or on the taskbar.

## 5. Tray and window

- [ ] Tray icon: active and inactive icons; the tooltip shows the profile and the mode.
- [ ] The tray menu works:
  - switch profile
  - toggle shortcuts
  - show the overlay
  - open NumDeck
  - quit
- [ ] Close button hides to the tray. Minimize hides to the tray when that setting is on.
- [ ] Restart explorer.exe: the tray icon comes back (`TaskbarCreated`).
- [ ] Start with Windows: the HKCU Run value is created and removed. After sign-in NumDeck starts in the tray with `--minimized`.
- [ ] Failure notification balloon appears when a key fails while the window is hidden.

## 6. Profiles and data

- [ ] Create, rename, duplicate, delete and switch profiles; set and clear a profile hotkey.
- [ ] Export all profiles, then import them on another machine:
  - names are de-duplicated as "(2)"
  - `run_command` steps show "needs review" and refuse to run until approved
- [ ] Import an invalid or oversized file: you get a clear error and nothing changes.
- [ ] Corrupt `config.json` by hand, then start NumDeck:
  - the backup is restored
  - a warning is shown
  - `config.corrupt-*.json` is kept
- [ ] Put a v1 config in place: it migrates to v2 and loses no keys.
- [ ] Kill the process during a save loop: the config is never truncated.

## 7. Performance and stability

- [ ] Idle CPU is about 0 % and memory is noted, with the window hidden and with it shown.
- [ ] Typing quickly in other apps shows no input lag with NumDeck running.
- [ ] Run for 8 hours or more with sleep and resume cycles: the hook still works and memory stays stable.
- [ ] Logs rotate at 1 MB and contain no command text or typed text.

## 8. Accessibility

- [ ] Keyboard-only navigation through every page; focus rings are visible.
- [ ] Narrator reads key tiles ("Key 7: New Google Meet") and switches.
- [ ] High-contrast mode is legible. Light theme and the system theme follow Windows.
