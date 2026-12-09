// Plain JSON shapes of the Go models (see internal/storage, internal/actions).

export interface ActionInstance {
  id: string;
  type: string;
  name: string;
  config: Record<string, unknown>;
  needsReview?: boolean;
}

export interface KeyAssignment {
  name: string;
  icon: string;
  color: string;
  steps: ActionInstance[];
  continueOnError: boolean;
  timeoutSec: number;
}

export interface Profile {
  id: string;
  name: string;
  hotkey: string;
  keys: Record<string, KeyAssignment | undefined>;
}

export interface KeyboardSettings {
  activationMode: "numlock" | "hotkey";
  toggleHotkey: string;
  bypassHotkey: string;
  bypassSeconds: number;
  emergencyHotkey: string;
  overlayHotkey: string;
  preventRepeat: boolean;
  altTrigger: string;
}

export interface OverlaySettings {
  enabled: boolean;
  showOnActivate: boolean;
  durationMs: number;
  opacity: number;
  position: string;
  monitor: number;
  persistent: boolean;
  /** Show the NumDeck handle on a screen edge; clicking it opens the deck. */
  dock: boolean;
  dockEdge: "left" | "right" | "top" | "bottom";
  /** Position along the edge, 0 (start) to 1 (end). */
  dockOffset: number;
  /** 0 = primary display, n = nth display. */
  dockMonitor: number;
  /** Deck size, 0.7–1.6. */
  scale: number;
  clickThrough: boolean;
  hideIconWithWindow: boolean;
}

export interface Settings {
  theme: "dark" | "light" | "system";
  launchOnStartup: boolean;
  startMinimized: boolean;
  minimizeToTray: boolean;
  keyboard: KeyboardSettings;
  overlay: OverlaySettings;
}

export interface Config {
  schemaVersion: number;
  profiles: Profile[];
  activeProfileId: string;
  shortcutsEnabled: boolean;
  onboarded: boolean;
  settings: Settings;
}

export interface AppState {
  config: Config;
  numLock: boolean;
  shortcutActive: boolean;
  bypassUntil: number;
  hookInstalled: boolean;
  nativeError: string;
  hotkeyErrors: Record<string, string>;
  loadWarning: string;
  startupEnabled: boolean;
  /** macOS: Accessibility permission not granted yet, so the keypad is not intercepted. */
  needsPermission: boolean;
  platform: string;
  version: string;
  running: Record<string, string>;
  dataDir: string;
}

export type FieldType = "text" | "textarea" | "number" | "bool" | "select" | "hotkey" | "url" | "file" | "folder" | "app";

export interface Field {
  key: string;
  label: string;
  type: FieldType;
  required: boolean;
  placeholder?: string;
  help?: string;
  options?: Option[];
  default?: unknown;
  min?: number;
  max?: number;
  /** Only shown on this OS ("windows" | "darwin"). */
  os?: string;
}

export interface Option {
  value: string;
  label: string;
  /** Only offered on this OS. */
  os?: string;
}

export interface ActionMeta {
  type: string;
  name: string;
  description: string;
  category: string;
  icon: string;
  fields: Field[];
  dangerous: boolean;
}

export interface Preset {
  id: string;
  name: string;
  description: string;
  category: string;
  icon: string;
  color: string;
  steps: ActionInstance[];
  needsSetup: boolean;
  os?: string;
}

export interface Template {
  id: string;
  name: string;
  description: string;
  keys: Record<string, string>;
}

export type StepStatus = "pending" | "running" | "completed" | "launched" | "failed" | "cancelled" | "skipped";

export interface ActionResult {
  status: StepStatus;
  message: string;
  output?: string;
  durationMs: number;
}

export interface StepState {
  index: number;
  name: string;
  type: string;
  status: StepStatus;
  result: ActionResult;
}

export interface RunEvent {
  kind: "started" | "step" | "finished" | "rejected";
  runId: string;
  source: string;
  key?: string;
  name: string;
  steps: StepState[];
  current: number;
  status: "running" | "completed" | "failed" | "cancelled" | "partial";
  message?: string;
}

export interface KeyPressEvent {
  key: string;
  profileId: string;
  name: string;
}

export interface InstalledApp {
  name: string;
  path: string;
}

export interface MonitorInfo {
  index: number;
  label: string;
  primary: boolean;
}

export interface ImportReport {
  imported: string[];
  needsReview: number;
  errors: string[];
}

export interface Diagnostics {
  version: string;
  goVersion: string;
  os: string;
  osBuild: number;
  webView2: string;
  supportedOs: string;
  license: string;
  dataDir: string;
  logFile: string;
  hookInstalled: boolean;
  droppedKeys: number;
  goroutines: number;
  heapMB: string;
  actionTypes: number;
  nativeError: string;
}
