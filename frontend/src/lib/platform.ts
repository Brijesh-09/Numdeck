import type { Field, Option } from "@/types";
import { useApp } from "@/stores/app";

export type OS = "windows" | "darwin" | string;

export const isMac = (os?: OS) => os === "darwin";
export const isSupported = (os?: OS) => os === "windows" || os === "darwin";

/** The OS the backend runs on (from AppState). */
export function usePlatform(): OS {
  return useApp((s) => s.state?.platform ?? "windows");
}

const MAC_KEYS: Record<string, string> = {
  Left: "←", Right: "→", Up: "↑", Down: "↓", Enter: "↩", Esc: "⎋", Tab: "⇥", Backspace: "⌫", Delete: "⌦",
};

/**
 * Renders a stored chord for display. Chords are stored the same way on both
 * systems ("Win" is the Command key on a Mac); on macOS they are shown with
 * ⌃⌥⇧⌘ symbols, e.g. "Ctrl+Shift+Win+3" → "⌃⇧⌘3".
 */
export function displayChord(chord: string, os?: OS): string {
  if (!chord || !isMac(os)) return chord;
  const parts = chord.split("+");
  // "Ctrl++" ends with an empty part for the plus key.
  let key = parts.pop() ?? "";
  if (key === "" && parts.length && parts[parts.length - 1] === "") {
    parts.pop();
    key = "+";
  }
  const mods = new Set(parts.map((p) => p.toLowerCase()));
  let out = "";
  if (mods.has("ctrl") || mods.has("control")) out += "⌃";
  if (mods.has("alt") || mods.has("option")) out += "⌥";
  if (mods.has("shift")) out += "⇧";
  if (mods.has("win") || mods.has("cmd") || mods.has("command")) out += "⌘";
  const lone: Record<string, string> = { Win: "⌘", Ctrl: "⌃", Alt: "⌥", Shift: "⇧" };
  return out + (lone[key] ?? MAC_KEYS[key] ?? key);
}

/** Options and fields tagged for another OS are hidden. */
export const forOS = <T extends Option | Field>(items: T[] | undefined, os: OS): T[] =>
  (items ?? []).filter((i) => !i.os || i.os === os);

/** OS-specific wording used across the UI. */
export function words(os: OS) {
  const mac = isMac(os);
  return {
    tray: mac ? "menu bar" : "tray",
    fileManager: mac ? "Finder" : "File Explorer",
    winKey: mac ? "⌘" : "Win",
    startup: mac ? "Open at login" : "Launch on Windows startup",
    system: mac ? "macOS" : "Windows",
    appSource: mac ? "Applications folder" : "Start Menu",
  };
}
