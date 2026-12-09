# Action registry

NumDeck separates **action types** from **presets**.

- **Action types** (`internal/actions/builtin.go`) are generic handlers, such as `open_url` and
  `run_command`. Each one carries:
  - metadata
  - a field schema
  - validation
  - an availability check
  - execution
- **Presets** (`internal/actions/presets.go`) are ready-made configurations of those types, such as
  "New Google Meet" (`open_url` with `https://meet.google.com/new`) or "Next virtual desktop"
  (`system` with `desktop_next`). Presets have no code of their own.
- **Each OS gets its own wording and choices.** The registry is built for the OS NumDeck runs on
  (`platform.Current`). Labels come from `osText(windows, mac)`. Select options and fields carry an
  `OS` tag (`"windows"`, `"darwin"`, or empty for both), and the UI hides the other system's.
  Validation still accepts every option, so a profile made on the other system loads. When such
  a step runs, `available` reports which system it needs.
- **Workflows** are just keys with more than one step. Each step is an action instance
  `{id, type, name, config, needsReview}`.

## Built-in types

| Type | Purpose | Windows | macOS |
| --- | --- | --- | --- |
| `open_url` | Open a URL or URI (https, mailto, spotify, …) in its default handler. Rejects `javascript:`, `vbscript:`, `data:`, `file:` | `ShellExecute`; `ms-settings:` etc. | `/usr/bin/open`; `x-apple.systempreferences:` etc. |
| `launch_app` | Start a program with arguments; optional working dir, wait and timeout | PATH name, full path, App Paths | App name ("Safari"), `.app` path (via `open -a`), or an executable on PATH incl. Homebrew |
| `open_path` | Open a file or folder with its default app | Explorer | Finder |
| `run_command` | **Dangerous.** Run a command; output captured (capped), timeout | `cmd`, `powershell`, `pwsh`; hidden window by default | `zsh`, `bash`, `sh` (login shell), `pwsh`; "Show window" opens Terminal |
| `run_script` | **Dangerous.** Run a script or open any other file with its handler | `.ps1` (`-ExecutionPolicy Bypass` for that process), `.bat`/`.cmd`, `.exe` | `.sh`, `.zsh`, `.command`, `.applescript`, `.py`, `.js`, `.rb`; `#!` for executables |
| `hotkey` | Send a key chord to the focused window | `SendInput` | Quartz events; `Win` = ⌘, `Alt` = ⌥ (needs Accessibility) |
| `media` | Play/pause, next, previous, volume up/down/mute | Media virtual keys, plus Stop | System media key events |
| `system` | OS controls | 25: screenshot, snip, Task View, virtual desktops, lock, clipboard history, mic toggle… Windows 11-only ops declare `minBuild: 22000` and fail clearly on Windows 10 | 20: screenshot, area capture, Mission Control, App Exposé, Spaces, Spotlight, lock, Force Quit, Activity Monitor, display sleep… |
| `type_text` | Type text or paste it via the clipboard | Unicode `SendInput`; paste with Ctrl+V | Unicode key events; paste with ⌘V |
| `copy_text` | Put text on the clipboard | | |
| `wait` | Pause between workflow steps; honours cancellation | | |
| `ai_voice` | Open an AI app or site, wait, send its voice shortcut. Reports only what it can verify | Can also start Windows voice typing (`Win+H`) | No system dictation option |

Every result has a status:

| Status | Meaning |
| --- | --- |
| `completed` | The effect is known to have happened. |
| `launched` | A process or URL was started, and NumDeck can't observe what happens next. |
| `failed` | The action failed. |
| `cancelled` | The run was cancelled. |
| `skipped` | The step did not run. |

The UI shows `launched` honestly rather than claiming success.

## Adding an action type

1. **Write the handler.** Implement `actions.Handler`, or use the `fn` closure adapter as the built-ins do:

   ```go
   func openTeamsMeeting() Handler {
       return &fn{
           meta: Meta{
               Type: "teams_meeting", Name: "Join Teams meeting", Category: CatProductivity, Icon: "Users",
               Description: "Open a Teams meeting link in the desktop app.",
               Fields: []Field{
                   {Key: "link", Label: "Meeting link", Type: FieldURL, Required: true, Placeholder: "https://teams.microsoft.com/l/meetup-join/…"},
               },
           },
           validate: func(c Cfg) error {
               if !strings.HasPrefix(c.Str("link"), "https://teams.microsoft.com/") {
                   return errors.New("use a teams.microsoft.com meeting link")
               }
               return nil
           },
           exec: func(ctx context.Context, c Cfg, env *Env) (Result, error) {
               u := "msteams:" + strings.TrimPrefix(c.Str("link"), "https://teams.microsoft.com")
               if err := env.Platform.ShellOpen(u, "", ""); err != nil {
                   return Result{}, err
               }
               return Result{Status: StatusLaunched, Message: "Opened Teams"}, nil
           },
       }
   }
   ```

2. **Register it.** Add it to `RegisterBuiltins` in `builtin.go`. Type names must be unique;
   `Register` returns an error for a duplicate.

3. **Rely on the schema.** Generic validation (`validateFields` in `registry.go`) already enforces:
   - required fields
   - value types (text, number, bool)
   - number `Min`/`Max`
   - `select` options
   - a 20 000-character text limit
   - rejection of unknown keys

   Put only extra rules in `validate`.

4. **Check availability.** Use `available` to report anything missing on the machine, such as an app,
   the Windows build or the wrong OS. The executor calls it before `Execute`.

   For an action that works on both systems, branch on `env.Platform.OS()` in `Execute` and put
   Mac helpers in `builtin_mac.go`. Tag OS-specific fields and options with `OS`.

5. **Mark it if it is dangerous.** Set `Dangerous: true` if the action runs arbitrary code.
   Imported steps of that type then need review before they run.

6. **Honour `ctx`.** Workflows cancel through the context. Use `Sleep(ctx, d)` instead of `time.Sleep`.

7. **Never log configuration values.** They may hold commands, text or tokens. The executor already
   logs the type and outcome.

8. **Test it** in `actions_test.go` against the recording platform (`recPlatform`). It captures
   `ShellOpen`, `SendChord`, `TypeText` and the other calls without touching the OS.

The frontend needs no changes. It renders the editor from `GetActionTypes()`. The field type
picks the control:

| Field type | Control |
| --- | --- |
| `text`, `textarea` | Text input |
| `number` | Number input |
| `bool` | Switch |
| `select` | Dropdown |
| `hotkey` | Shortcut recorder |
| `url` | URL input |
| `file`, `folder` | Browse dialog |
| `app` | App picker (Start Menu on Windows, Applications folders on macOS) |

If you use a new `Icon` name:

1. Add it to `frontend/src/lib/icons.tsx` (Lucide).
2. Add a matching Segoe MDL2 / Fluent glyph to `glyphs` in `internal/overlay/overlay.go`, and an
   SF Symbol to `internal/overlay/symbols.go`, so the overlay can draw it on both systems.

## Adding a preset

Add an entry to `basePresets()` (both systems, or Windows if it is also listed in `windowsOnly`)
or `macPresets()` in `presets.go`. `PresetsFor(os)` gives the UI the list for the running
system. Use one of these helpers:

| Helper | Builds |
| --- | --- |
| `link` | `open_url` |
| `app` | `launch_app` |
| `sys` | `system` |
| `med` | `media` |
| `blank` | A preset that needs a value from the user, such as a path. It is marked `NeedsSetup`. |

For a multi-step preset, build `Steps` directly with `step(type, name, cfg)`.

`TestPresetsValidate` checks that every preset without `NeedsSetup` passes validation, and that
preset IDs are unique.

## Profile templates

Templates (`internal/profiles/templates.go`) map keys 1–9 to presets or inline assignments.
New profiles created from a template get fresh step IDs. On macOS, `macSubstitutes` swaps
Windows-only presets for their Mac equivalents, for example Task View for Mission Control. The
Developer template uses Visual Studio Code and Terminal.
