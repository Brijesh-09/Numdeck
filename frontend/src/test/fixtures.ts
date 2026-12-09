import type { ActionMeta, AppState, Preset } from "@/types";

export const types: ActionMeta[] = [
  { type: "open_url", name: "Open URL", description: "Open a link", category: "Custom", icon: "Globe", dangerous: false,
    fields: [{ key: "url", label: "URL", type: "url", required: true }] },
  { type: "wait", name: "Wait", description: "Pause", category: "Custom", icon: "Timer", dangerous: false,
    fields: [{ key: "ms", label: "Duration (ms)", type: "number", required: true, default: 1000 }] },
  { type: "run_command", name: "Run command", description: "Run a shell command", category: "Developer", icon: "SquareTerminal", dangerous: true,
    fields: [
      { key: "shell", label: "Shell", type: "select", required: true, options: [{ value: "cmd", label: "cmd", os: "windows" }, { value: "powershell", label: "PowerShell", os: "windows" }, { value: "zsh", label: "zsh", os: "darwin" }] },
      { key: "command", label: "Command", type: "textarea", required: true },
      { key: "wait", label: "Wait for it to finish", type: "bool", required: false, default: true },
    ] },
];

export const presets: Preset[] = [
  { id: "chatgpt", name: "ChatGPT", description: "Open ChatGPT.", category: "AI", icon: "Bot", color: "#14b8a6", needsSetup: false,
    steps: [{ id: "", type: "open_url", name: "ChatGPT", config: { url: "https://chatgpt.com" } }] },
  { id: "meet", name: "New Google Meet", description: "Start an instant meeting.", category: "Productivity", icon: "Video", color: "#22c55e", needsSetup: false,
    steps: [{ id: "", type: "open_url", name: "Meet", config: { url: "https://meet.google.com/new" } }] },
  { id: "command", name: "Terminal command", description: "Run a custom command.", category: "Developer", icon: "SquareTerminal", color: "#64748b", needsSetup: true,
    steps: [{ id: "", type: "run_command", name: "Cmd", config: { shell: "cmd", command: "" } }] },
];

export function appState(): AppState {
  return {
    config: {
      schemaVersion: 2,
      activeProfileId: "p1",
      shortcutsEnabled: true,
      onboarded: true,
      profiles: [
        {
          id: "p1", name: "Work", hotkey: "",
          keys: {
            "7": { name: "ChatGPT", icon: "Bot", color: "#14b8a6", continueOnError: false, timeoutSec: 0,
              steps: [{ id: "s1", type: "open_url", name: "ChatGPT", config: { url: "https://chatgpt.com" } }] },
            "5": { name: "Start work", icon: "Rocket", color: "#22c55e", continueOnError: true, timeoutSec: 0,
              steps: [
                { id: "s2", type: "open_url", name: "Mail", config: { url: "https://mail.google.com" } },
                { id: "s3", type: "wait", name: "Wait", config: { ms: 1000 } },
              ] },
          },
        },
        { id: "p2", name: "Personal", hotkey: "Ctrl+Alt+2", keys: {} },
      ],
      settings: {
        theme: "dark", launchOnStartup: false, startMinimized: false, minimizeToTray: true,
        keyboard: { activationMode: "numlock", toggleHotkey: "Ctrl+Alt+F9", bypassHotkey: "Ctrl+Alt+F11", bypassSeconds: 30,
          emergencyHotkey: "Ctrl+Alt+Shift+F12", overlayHotkey: "Ctrl+Alt+F10", preventRepeat: true, altTrigger: "" },
        overlay: { enabled: true, showOnActivate: false, durationMs: 2500, opacity: 0.5, position: "bottom-right", monitor: -1, persistent: false,
          dock: true, dockEdge: "right", dockOffset: 0.5, dockMonitor: 0, scale: 1,
          clickThrough: true, hideIconWithWindow: true },
      },
    },
    numLock: true, shortcutActive: true, bypassUntil: 0, hookInstalled: true, needsPermission: false, nativeError: "", hotkeyErrors: {},
    loadWarning: "", startupEnabled: false, platform: "windows", version: "1.0.0", running: {}, dataDir: "C:\\NumDeck",
  };
}
