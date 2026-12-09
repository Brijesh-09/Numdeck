import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { appState, presets, types } from "./fixtures";

// Single mocked backend module: every Wails binding goes through services/api.
const api = vi.hoisted(() => ({
  getState: vi.fn(), dismissWarning: vi.fn(), actionTypes: vi.fn(), presets: vi.fn(), templates: vi.fn(),
  validateAssignment: vi.fn(async () => ""), validateStep: vi.fn(async () => ""),
  setShortcutsEnabled: vi.fn(async () => {}), toggleBypass: vi.fn(), setBypass: vi.fn(async () => {}),
  assignKey: vi.fn(async () => {}), clearKey: vi.fn(async () => {}), swapKeys: vi.fn(async () => {}),
  copyKey: vi.fn(async () => {}), approveKey: vi.fn(async () => {}), testKey: vi.fn(async () => "run1"),
  testAssignment: vi.fn(async () => "run2"), testStep: vi.fn(async () => ({ status: "completed", message: "ok", durationMs: 1 })),
  cancelRun: vi.fn(), createProfile: vi.fn(async () => "p3"), renameProfile: vi.fn(async () => {}),
  duplicateProfile: vi.fn(async () => "p4"), deleteProfile: vi.fn(async () => {}), setActiveProfile: vi.fn(async () => {}),
  setProfileHotkey: vi.fn(async () => {}), updateSettings: vi.fn(async () => {}), resetSettings: vi.fn(async () => {}),
  showOverlay: vi.fn(), toggleOverlay: vi.fn(), listMonitors: vi.fn(async () => []), listApps: vi.fn(async () => []), browseFile: vi.fn(),
  browseFolder: vi.fn(), exportProfiles: vi.fn(async () => ""), importProfiles: vi.fn(), openConfigDir: vi.fn(),
  openExternal: vi.fn(), completeOnboarding: vi.fn(async () => {}), diagnostics: vi.fn(async () => null), quit: vi.fn(),
  requestAccessibility: vi.fn(async () => true),
}));
const handlers = vi.hoisted(() => ({} as Record<string, (d: unknown) => void>));
vi.mock("@/services/api", () => {
  const on = (name: string) => (fn: (d: unknown) => void) => {
    handlers[name] = fn;
    return () => delete handlers[name];
  };
  return {
    api,
    events: {
      onState: on("state"), onRun: on("run"), onKey: on("key"), onNumLock: on("numlock"),
      onMode: on("mode"), onProfile: on("profile"), onNavigate: on("navigate"),
    },
  };
});

import App from "@/App";
import { useApp } from "@/stores/app";
import { chordFromEvent } from "@/features/actions/HotkeyInput";
import { filterPresets } from "@/features/actions/ActionLibrary";
import { keypadDigit } from "@/features/onboarding/Onboarding";
import { defaultConfig } from "@/features/actions/ConfigForm";
import { displayChord, forOS } from "@/lib/platform";

beforeEach(() => {
  vi.clearAllMocks();
  api.getState.mockResolvedValue(appState());
  api.actionTypes.mockResolvedValue(types);
  api.presets.mockResolvedValue(presets);
  api.templates.mockResolvedValue([]);
  useApp.setState({ ready: false, state: null, page: "keypad", selectedKey: null, draft: null, runs: {}, lastBySource: {}, flash: {} });
  window.matchMedia ??= ((q: string) => ({ matches: true, media: q, addEventListener() {}, removeEventListener() {} })) as never;
});

async function renderApp() {
  render(<App />);
  await screen.findByRole("grid", { name: "Numeric keypad" });
}

describe("keypad", () => {
  it("renders keys in physical layout with assignments", async () => {
    await renderApp();
    const keys = screen.getAllByRole("button", { name: /^Key \d/ });
    expect(keys.map((k) => k.getAttribute("data-testid"))).toEqual(
      ["key-7", "key-8", "key-9", "key-4", "key-5", "key-6", "key-1", "key-2", "key-3"],
    );
    expect(screen.getByRole("button", { name: "Key 7: ChatGPT" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Key 1, unassigned" })).toBeInTheDocument();
  });

  it("opens the editor for an assigned key and saves changes", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Key 7: ChatGPT" }));
    const name = await screen.findByLabelText("Name");
    await userEvent.clear(name);
    await userEvent.type(name, "Chat");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(api.assignKey).toHaveBeenCalled());
    const [pid, key, a] = api.assignKey.mock.calls[0] as unknown as [string, string, { name: string }];
    expect([pid, key, a.name]).toEqual(["p1", "7", "Chat"]);
  });

  it("assigns a library preset to an empty selected key", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Key 1, unassigned" }));
    expect(await screen.findByText("Choose an action for key 1")).toBeInTheDocument();
    await userEvent.click(screen.getByTestId("preset-meet"));
    expect(await screen.findByDisplayValue("New Google Meet")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(api.assignKey).toHaveBeenCalledWith("p1", "1", expect.objectContaining({ name: "New Google Meet" })));
  });

  it("shows workflow step count and removes a step", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Key 5: Start work" }));
    expect(await screen.findByText("Workflow · 2 steps")).toBeInTheDocument();
    await userEvent.click(screen.getAllByRole("button", { name: "Remove step" })[1]);
    expect(screen.getByText("Action")).toBeInTheDocument();
  });

  it("flashes a key and reports a failed run from backend events", async () => {
    await renderApp();
    act(() => handlers.key({ key: "7", profileId: "p1", name: "ChatGPT" }));
    expect(useApp.getState().flash["7"]).toBeDefined();
    act(() => handlers.run({ kind: "finished", runId: "r", source: "key:p1:7", key: "7", name: "ChatGPT", steps: [], current: -1, status: "failed", message: "boom" }));
    expect(useApp.getState().flash["7"].ok).toBe(false);
  });

  it("toggles shortcut mode", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("switch", { name: "Shortcut mode" }));
    expect(api.setShortcutsEnabled).toHaveBeenCalledWith(false);
  });

  it("updates when the backend pushes new state", async () => {
    await renderApp();
    const next = appState();
    next.numLock = false;
    next.shortcutActive = false;
    act(() => handlers.state(next));
    expect(screen.getByText("Num Lock off")).toBeInTheDocument();
  });
});

describe("pages", () => {
  it("lists profiles and creates one", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Profiles" }));
    expect(await screen.findAllByTestId("profile-card")).toHaveLength(2);
    await userEvent.click(screen.getByRole("button", { name: /New profile/ }));
    await userEvent.type(screen.getByLabelText("Name"), "Gaming");
    await userEvent.click(screen.getByRole("button", { name: "Create" }));
    await waitFor(() => expect(api.createProfile).toHaveBeenCalledWith("Gaming", ""));
  });

  it("saves a settings change", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Settings" }));
    await userEvent.click(await screen.findByRole("switch", { name: "Start minimized" }));
    await waitFor(() => expect(api.updateSettings).toHaveBeenCalledWith(expect.objectContaining({ startMinimized: true })));
  });

  it("configures the docked overlay", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Open deck" }));
    expect(api.toggleOverlay).toHaveBeenCalledTimes(1);
    await userEvent.click(screen.getByRole("button", { name: "Settings" }));
    // Dock on: edge controls, no fixed position.
    expect(await screen.findByRole("combobox", { name: "Dock edge" })).toBeInTheDocument();
    expect(screen.getByRole("slider", { name: "Deck size" })).toHaveAttribute("aria-valuenow", "100");
    expect(screen.queryByRole("combobox", { name: "Overlay position" })).toBeNull();
    await userEvent.click(screen.getByRole("switch", { name: "Dock to screen edge" }));
    await waitFor(() => expect(api.updateSettings).toHaveBeenCalledWith(
      expect.objectContaining({ overlay: expect.objectContaining({ dock: false, dockEdge: "right" }) })));
    await userEvent.click(screen.getByRole("button", { name: "Open or close deck" }));
    expect(api.toggleOverlay).toHaveBeenCalledTimes(2);
  });

  it("moves and saves the opacity slider", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Settings" }));
    const thumb = await screen.findByRole("slider", { name: "Opacity" });
    expect(thumb).toHaveAttribute("aria-valuenow", "50");
    thumb.focus();
    await userEvent.keyboard("{ArrowLeft}{ArrowLeft}");
    await waitFor(() => expect(thumb).toHaveAttribute("aria-valuenow", "48"));
    await waitFor(() => expect(api.updateSettings).toHaveBeenLastCalledWith(
      expect.objectContaining({ overlay: expect.objectContaining({ opacity: 0.48 }) })));
  });

  it("switches the deck between click-through and clickable", async () => {
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Settings" }));
    const ct = await screen.findByRole("switch", { name: "Click through the deck" });
    expect(ct).toBeChecked();
    expect(screen.getByRole("switch", { name: "Show the icon only while NumDeck is closed" })).toBeChecked();
    await userEvent.click(ct);
    await waitFor(() => expect(api.updateSettings).toHaveBeenLastCalledWith(
      expect.objectContaining({ overlay: expect.objectContaining({ clickThrough: false, hideIconWithWindow: true }) })));
  });

  it("shows the fixed-position options with the dock off", async () => {
    const s = appState();
    s.config.settings.overlay.dock = false;
    api.getState.mockResolvedValue(s);
    await renderApp();
    await userEvent.click(screen.getByRole("button", { name: "Settings" }));
    expect(await screen.findByRole("combobox", { name: "Overlay position" })).toBeInTheDocument();
    expect(screen.queryByRole("combobox", { name: "Dock edge" })).toBeNull();
  });

  it("shows onboarding on first run and completes it", async () => {
    const s = appState();
    s.config.onboarded = false;
    api.getState.mockResolvedValue(s);
    await renderApp();
    expect(screen.getByText("Your keypad, now a command deck")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: /Continue/ }));
    expect(api.setBypass).toHaveBeenCalledWith(300);
    fireEvent.keyDown(window, { code: "Numpad5", key: "5", location: 3 });
    expect(await screen.findByText(/Keypad detected/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Skip setup" }));
    await waitFor(() => expect(api.completeOnboarding).toHaveBeenCalledWith("p1", true));
  });
});

describe("helpers", () => {
  it("converts keyboard events into chords", () => {
    const e = (code: string, m: Partial<KeyboardEvent> = {}) => ({ code, ctrlKey: false, altKey: false, shiftKey: false, metaKey: false, ...m });
    expect(chordFromEvent(e("KeyT", { ctrlKey: true, shiftKey: true }))).toBe("Ctrl+Shift+T");
    expect(chordFromEvent(e("F9", { ctrlKey: true, altKey: true }))).toBe("Ctrl+Alt+F9");
    expect(chordFromEvent(e("Numpad4"))).toBe("Num4");
    expect(chordFromEvent(e("ArrowLeft", { metaKey: true, ctrlKey: true }))).toBe("Ctrl+Win+Left");
    expect(chordFromEvent(e("ShiftLeft", { shiftKey: true }))).toBeNull();
  });

  it("identifies keypad digits in both Num Lock states", () => {
    expect(keypadDigit({ code: "Numpad7", location: 3 })).toBe("7");
    expect(keypadDigit({ code: "End", location: 3 })).toBe("1");
    expect(keypadDigit({ code: "End", location: 0 })).toBeNull();
    expect(keypadDigit({ code: "Digit1", location: 0 })).toBeNull();
  });

  it("filters the action library", () => {
    expect(filterPresets(presets, "meet", "All").map((p) => p.id)).toEqual(["meet"]);
    expect(filterPresets(presets, "", "AI").map((p) => p.id)).toEqual(["chatgpt"]);
  });

  it("builds default configs from metadata", () => {
    expect(defaultConfig(types[2])).toEqual({ shell: "cmd", wait: true });
    expect(defaultConfig(types[2], "darwin")).toEqual({ shell: "zsh", wait: true });
  });

  it("shows chords with Mac symbols on macOS only", () => {
    expect(displayChord("Ctrl+Shift+Win+3", "darwin")).toBe("⌃⇧⌘3");
    expect(displayChord("Ctrl+Alt+Win+K", "darwin")).toBe("⌃⌥⌘K");
    expect(displayChord("Win+Left", "darwin")).toBe("⌘←");
    expect(displayChord("Ctrl++", "darwin")).toBe("⌃+");
    expect(displayChord("Ctrl+Shift+T", "windows")).toBe("Ctrl+Shift+T");
    expect(displayChord("", "darwin")).toBe("");
  });

  it("hides options for the other OS", () => {
    const opts = types[2].fields[0].options!;
    expect(forOS(opts, "darwin").map((o) => o.value)).toEqual(["zsh"]);
    expect(forOS(opts, "windows").map((o) => o.value)).toEqual(["cmd", "powershell"]);
  });
});

describe("macOS", () => {
  it("uses Mac wording and asks for Accessibility", async () => {
    api.getState.mockResolvedValue({ ...appState(), platform: "darwin", needsPermission: true, numLock: false, hookInstalled: false });
    await renderApp();
    expect(screen.getByText("Needs Accessibility permission")).toBeInTheDocument();
    expect(screen.queryByText(/Development preview/)).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Open System Settings" }));
    expect(api.requestAccessibility).toHaveBeenCalled();
  });

  it("shows the Clear key as the pause switch", async () => {
    api.getState.mockResolvedValue({ ...appState(), platform: "darwin", numLock: false, shortcutActive: false });
    await renderApp();
    expect(screen.getByText(/Paused: press Clear to resume/)).toBeInTheDocument();
    expect(screen.getByText(/Keypad paused \(Clear toggles\)/)).toBeInTheDocument();
    expect(screen.getByText(/Press the keypad's Clear key to pause/)).toBeInTheDocument();
  });
});
