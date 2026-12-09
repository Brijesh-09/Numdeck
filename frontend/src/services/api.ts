// Typed wrapper around the generated Wails bindings. All backend access goes
// through here so components never touch window.go directly and tests can mock
// a single module.
import * as B from "@/wailsjs/go/main/App";
import { EventsOn } from "@/wailsjs/runtime/runtime";
import type {
  ActionInstance, ActionMeta, ActionResult, AppState, Diagnostics, ImportReport, InstalledApp,
  KeyAssignment, KeyPressEvent, MonitorInfo, Preset, RunEvent, Settings, Template,
} from "@/types";

// Generated bindings type arguments as model classes; our plain objects have
// the same JSON shape.
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const any = (v: unknown) => v as any;

export const api = {
  getState: () => B.GetState() as unknown as Promise<AppState>,
  dismissWarning: () => B.DismissWarning(),
  actionTypes: () => B.GetActionTypes() as unknown as Promise<ActionMeta[]>,
  presets: () => B.GetPresets() as unknown as Promise<Preset[]>,
  templates: () => B.GetTemplates() as unknown as Promise<Template[]>,
  validateAssignment: (a: KeyAssignment) => B.ValidateAssignment(any(a)),
  validateStep: (s: ActionInstance) => B.ValidateStep(any(s)),
  setShortcutsEnabled: (on: boolean) => B.SetShortcutsEnabled(on),
  toggleBypass: () => B.ToggleBypass(),
  setBypass: (seconds: number) => B.SetBypass(seconds),
  assignKey: (pid: string, key: string, a: KeyAssignment) => B.AssignKey(pid, key, any(a)),
  clearKey: (pid: string, key: string) => B.ClearKey(pid, key),
  swapKeys: (pid: string, a: string, b: string) => B.SwapKeys(pid, a, b),
  copyKey: (pid: string, from: string, to: string) => B.CopyKey(pid, from, to),
  approveKey: (pid: string, key: string) => B.ApproveKey(pid, key),
  testKey: (pid: string, key: string) => B.TestKey(pid, key),
  testAssignment: (a: KeyAssignment) => B.TestAssignment(any(a)),
  testStep: (s: ActionInstance) => B.TestStep(any(s)) as unknown as Promise<ActionResult>,
  cancelRun: (id: string) => B.CancelRun(id),
  createProfile: (name: string, template: string) => B.CreateProfile(name, template),
  renameProfile: (id: string, name: string) => B.RenameProfile(id, name),
  duplicateProfile: (id: string) => B.DuplicateProfile(id),
  deleteProfile: (id: string) => B.DeleteProfile(id),
  setActiveProfile: (id: string) => B.SetActiveProfile(id),
  setProfileHotkey: (id: string, hk: string) => B.SetProfileHotkey(id, hk),
  updateSettings: (s: Settings) => B.UpdateSettings(any(s)),
  resetSettings: () => B.ResetSettings(),
  showOverlay: () => B.ShowOverlay(),
  toggleOverlay: () => B.ToggleOverlay(),
  listMonitors: () => B.ListMonitors() as unknown as Promise<MonitorInfo[] | null>,
  listApps: () => B.ListApps() as unknown as Promise<InstalledApp[] | null>,
  browseFile: (title: string) => B.BrowseFile(title),
  browseFolder: (title: string) => B.BrowseFolder(title),
  exportProfiles: (ids: string[]) => B.ExportProfiles(ids),
  importProfiles: () => B.ImportProfiles() as unknown as Promise<ImportReport>,
  openConfigDir: () => B.OpenConfigDir(),
  openExternal: (url: string) => B.OpenExternal(url),
  completeOnboarding: (pid: string, startup: boolean) => B.CompleteOnboarding(pid, startup),
  requestAccessibility: () => B.RequestAccessibility(),
  diagnostics: () => B.GetDiagnostics() as unknown as Promise<Diagnostics>,
  quit: () => B.Quit(),
};

export const events = {
  onState: (fn: (s: AppState) => void) => EventsOn("state", fn),
  onRun: (fn: (e: RunEvent) => void) => EventsOn("run", fn),
  onKey: (fn: (e: KeyPressEvent) => void) => EventsOn("key", fn),
  onNumLock: (fn: (on: boolean) => void) => EventsOn("numlock", fn),
  onMode: (fn: (on: boolean) => void) => EventsOn("mode", fn),
  onProfile: (fn: (id: string) => void) => EventsOn("profile", fn),
  onNavigate: (fn: (page: string) => void) => EventsOn("navigate", fn),
};
