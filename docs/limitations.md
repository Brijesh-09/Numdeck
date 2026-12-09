# Known limitations

These come from Windows or macOS themselves, or from deliberate design choices. Where possible,
NumDeck tells the user, through a status message, a disabled option or a clear error, rather than
failing silently. The sections up to "Data" describe Windows; macOS has its own section below.

## Platform and testing

- **Not yet tested on Windows.** NumDeck was developed on macOS. The Windows code cross-compiles,
  and the platform-independent logic is unit-tested, but the hook, tray, overlay, `SendInput`,
  registry and installer still need the manual pass in
  [windows-testing-checklist.md](windows-testing-checklist.md).
- **Keypad interception not yet tested on macOS.** The Mac build was launched and partly checked
  on the development Mac, but the event tap needs the Accessibility permission and a keypad. See
  [macos-testing-checklist.md](macos-testing-checklist.md) for what was and wasn't checked.
- **Windows 64-bit and macOS 11+ only.** The Windows build targets `windows/amd64`. ARM64 Windows
  would need its own build, which hasn't been tried. On Linux the app runs only as a development
  preview of the UI.
- **Unsigned.** Without a code-signing certificate, SmartScreen warns on first run. Some antivirus
  products flag any program that uses `WH_KEYBOARD_LL` and `SendInput`. The Mac build is only
  ad-hoc signed and not notarized (see the macOS section).

## Keyboard

- **Elevated windows (UIPI).** NumDeck runs without admin rights. When an elevated window has focus
  (Task Manager, an admin terminal, some installers and games' anti-cheat), Windows doesn't deliver
  keypad events to NumDeck's hook, and `SendInput` can't reach that window. Keys pass through
  normally there. Running NumDeck as administrator would change this, but it is not supported or
  recommended.
- **Secure desktop.** On the UAC prompt, lock screen and Ctrl+Alt+Del screen no hooks run. This is
  by design in Windows.
- **Hook timeout.** If the system is so loaded that the hook callback exceeds `LowLevelHooksTimeout`,
  Windows may silently remove the hook.
  - The callback does no I/O, to keep that unlikely.
  - NumDeck reinstalls the hook on unlock and resume.
  - There is no reliable notification for a silent removal at any other time. If keys stop
    working, turning shortcut mode off and on again (tray, UI or Ctrl+Alt+F9) reinstalls the hook.
- **Keyboards without a keypad.** The keypad has to send real keypad scan codes. Laptop "embedded
  numpads" usually do; some USB keypads with their own Num Lock logic may not. The Alt-trigger
  setting (modifier + 1–9) is the fallback.
- **Remote desktop and VMs.** Behaviour depends on whether the client forwards keys raw. Test per setup.
- **Keypad 0 and operators are never used.** Only 1–9 are intercepted, so 0, `.`, `+`, `-`, `*`, `/`
  and Enter stay available.

## Actions

- **Synthetic Win-key chords.** `Win+L` can't be sent through `SendInput`, so the Lock action calls
  `LockWorkstation` instead. Some other `Win+` chords are reserved by the shell and may be ignored
  on some builds.
- **Windows 11-only features.** These report "requires Windows 11" on Windows 10 instead of doing
  nothing:
  - Screen recording via Snipping Tool (`Shift+Win+R`)
  - Call microphone mute (`Alt+Win+K`), which also only works in apps that support it (Teams and
    other call apps)
- **Notification center.** On Windows 10 this opens the Action Center instead.
- **Microphone.** Windows has no public API to mute the system microphone globally without a
  driver or audio-endpoint COM code, and NumDeck does not do that. The mic action is the Windows
  call-mute shortcut.
- **AI voice launcher.** NumDeck can open the AI app and send a shortcut or start Windows voice
  typing (`Win+H`). It can't verify that the app actually entered voice mode, so the result says
  "sent". The app must be focused when the shortcut arrives, and the configured delay may need
  tuning.
- **"Launched" means started, not succeeded.** For URLs, apps and fire-and-forget commands NumDeck
  can confirm the start, not the outcome. Waited-for commands do report exit codes and output.
- **App picker.** It lists Start Menu shortcuts (.lnk), so Microsoft Store apps without a classic
  shortcut aren't listed. Use their URI (`spotify:`, `ms-settings:`) with Open URL, or a
  `shell:AppsFolder\…` path.
- **PowerShell scripts** run with `-ExecutionPolicy Bypass` for that process only, so `.ps1` actions
  work under the default Restricted policy. Group Policy-enforced policies still win.
- **Typing text** goes into whatever window has focus. Paste mode replaces the clipboard and does
  not restore it.

## Overlay and tray

- The overlay is drawn with GDI, using Segoe MDL2 / Fluent icon glyphs. Lucide icons without a
  close Windows glyph show a generic symbol.
- By default the deck is click-through, so you can't click keys on it; turn off "Click through
  the deck" for that. Only the icon itself catches clicks.
- On Windows, the icon hides when the window is closed to the tray or minimised, as reported by
  the window; minimising through other tools that bypass the window's messages is not seen.
- The docked handle sits inside the work area (beside the taskbar), not on top of it.
- The tab is just the NumDeck icon. On Windows its window uses a colour key for transparency,
  so the icon has no drop shadow or hover glow there and its edges are not anti-aliased.
- Balloon notifications follow Windows Focus Assist and notification settings.

## Data

- Settings and profiles are per Windows user (`%LOCALAPPDATA%\NumDeck`). There is no cloud sync.
- Uninstalling leaves the user data folder in place, so a reinstall keeps your profiles.

## macOS

- **Accessibility permission.** macOS lets an app read and send keystrokes only after the user
  allows it under System Settings › Privacy & Security › Accessibility ("Device Control and Data Access" on newer macOS). Until then:
  - the keypad isn't intercepted
  - `hotkey`, `type_text` and `media` actions can't send keys
  - NumDeck shows a banner, and switches on within about 2 s of the permission being granted
  - global hotkeys, the menu bar, the overlay and opening apps, URLs and commands work without it
- **Permission and rebuilds.** The build is ad-hoc signed, so every rebuild has a new signature.
  macOS can then keep showing NumDeck as allowed while ignoring the grant. Remove it from the
  Accessibility list and add it again after updating.
- **Gatekeeper.** The app isn't notarized. A downloaded copy is blocked until you right-click ›
  Open; distributing it needs a Developer ID certificate and notarization.
- **No Num Lock.** Macs have no Num Lock state, so NumDeck keeps its own "on/paused" state:
  - The keypad's Clear key (labelled Num Lock on PC keypads) toggles it.
  - The state resets to on when NumDeck starts.
  - There is no keyboard light for it; the sidebar, overlay and menu bar icon show it instead.
- **Secure Input.** While a password field, Terminal's "Secure Keyboard Entry" or some password
  managers have Secure Input on, macOS doesn't deliver keys to event taps. The keypad types
  normally there, and NumDeck can't type into those fields either.
- **Event tap timeout.** If NumDeck's tap is too slow, macOS disables it. NumDeck turns it back on
  as soon as macOS reports this, so a few key presses may pass through.
- **Reserved shortcuts.** Some chords belong to macOS (⌘Tab, ⌘Space when Spotlight uses it, ⌃←/→
  for Spaces). A global hotkey on one of them may not register, and NumDeck says it is "already in
  use". Hotkeys on F-keys need fn on Apple keyboards unless "Use F1, F2, etc. keys as standard
  function keys" is on.
- **Chord names.** Chords are stored the same way on both systems so profiles move between them:
  `Win` is ⌘ Command and `Alt` is ⌥ Option. The UI shows ⌃⌥⇧⌘ symbols and also accepts `Cmd`,
  `Option` and the symbols when typing a chord.
- **Windows-only actions.** These options are hidden on a Mac, and a profile imported from
  Windows that uses them reports "only available on Windows" when run:
  - the `cmd` and `powershell` shells
  - clipboard history, call mute, notification centre, quick settings and the Run dialog
  - new or close virtual desktop
  - Windows voice typing in the AI voice launcher; macOS Dictation can't be started by an app
- **System actions.** These work through public paths:
  - Mission Control, App Exposé and Show desktop run the Mission Control app.
  - Spaces, Spotlight, screenshots and Emoji & Symbols send their default shortcuts. If you
    changed those shortcuts in System Settings, the actions send the old ones.
  - "Turn off the display" runs `pmset displaysleepnow`.
  - Lock screen uses the system's lock call, falling back to ⌃⌘Q.
- **Commands** run through a login shell (`zsh -l -c`) so Homebrew, nvm and pyenv paths load.
  This adds a little start-up time. `/opt/homebrew/bin` and `/usr/local/bin` are added to PATH
  because apps opened from Finder get a minimal one.
- **"Show window"** for commands and scripts opens a Terminal window through a temporary
  `.command` file, which NumDeck deletes a minute later.
- **App picker.** It lists `.app` bundles in /Applications, /Applications/Utilities,
  /System/Applications and ~/Applications.
- **Overlay icons** use SF Symbols. Lucide icons without a close SF Symbol show a generic symbol.
- **Notifications** work only when NumDeck runs as the `.app` bundle (not under `wails dev`), and
  macOS asks permission the first time.
- **Open at login.** It writes `~/Library/LaunchAgents/app.numdeck.launcher.plist`, which
  points at the app's current location, so move NumDeck to /Applications first. It is refused
  when NumDeck runs from a temporary or `go run` folder. Deleting the app does not remove the
  plist: turn the setting off first.
- **Data** lives in `~/Library/Application Support/NumDeck`. There is no uninstaller; dragging the
  app to the Bin keeps your profiles.
