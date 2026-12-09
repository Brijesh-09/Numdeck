import { useState } from "react";
import { Circle, Keyboard } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";
import { displayChord, isMac, usePlatform } from "@/lib/platform";

/** Mac wording for editing a chord as text: Win → Cmd, Alt → Option. */
export function macWords(chord: string): string {
  return chord
    .split("+")
    .map((p) => (p === "Win" ? "Cmd" : p === "Alt" ? "Option" : p))
    .join("+");
}

const CODE_NAMES: Record<string, string> = {
  Escape: "Esc", Space: "Space", Enter: "Enter", NumpadEnter: "Enter", Tab: "Tab", Backspace: "Backspace",
  Delete: "Delete", Insert: "Insert", Home: "Home", End: "End", PageUp: "PageUp", PageDown: "PageDown",
  ArrowLeft: "Left", ArrowRight: "Right", ArrowUp: "Up", ArrowDown: "Down", PrintScreen: "PrintScreen",
  Pause: "Pause", Minus: "-", Equal: "=", BracketLeft: "[", BracketRight: "]", Backslash: "\\",
  Semicolon: ";", Quote: "'", Comma: ",", Period: ".", Slash: "/", Backquote: "`",
  NumpadMultiply: "Num*", NumpadAdd: "Num+", NumpadSubtract: "Num-", NumpadDecimal: "Num.", NumpadDivide: "Num/",
  MediaPlayPause: "MediaPlayPause", MediaTrackNext: "MediaNext", MediaTrackPrevious: "MediaPrev", MediaStop: "MediaStop",
  AudioVolumeUp: "VolumeUp", AudioVolumeDown: "VolumeDown", AudioVolumeMute: "VolumeMute", ContextMenu: "Apps",
};

/** Converts a keyboard event into NumDeck's chord syntax, or null for a lone modifier. */
export function chordFromEvent(e: Pick<KeyboardEvent, "code" | "ctrlKey" | "altKey" | "shiftKey" | "metaKey">): string | null {
  let key: string | undefined;
  if (/^Key[A-Z]$/.test(e.code)) key = e.code.slice(3);
  else if (/^Digit[0-9]$/.test(e.code)) key = e.code.slice(5);
  else if (/^Numpad[0-9]$/.test(e.code)) key = "Num" + e.code.slice(6);
  else if (/^F([1-9]|1[0-9]|2[0-4])$/.test(e.code)) key = e.code;
  else key = CODE_NAMES[e.code];
  if (!key) return null;
  const parts: string[] = [];
  if (e.ctrlKey) parts.push("Ctrl");
  if (e.altKey) parts.push("Alt");
  if (e.shiftKey) parts.push("Shift");
  if (e.metaKey) parts.push("Win");
  parts.push(key);
  return parts.join("+");
}

export function HotkeyInput({
  value, onChange, placeholder, invalid, id,
}: { value: string; onChange: (v: string) => void; placeholder?: string; invalid?: boolean; id?: string }) {
  const [recording, setRecording] = useState(false);
  const [focused, setFocused] = useState(false);
  const os = usePlatform();
  const mac = isMac(os);
  const shown = recording ? "Press a shortcut…" : !mac ? value : focused ? macWords(value) : displayChord(value, os);
  return (
    <div className="flex gap-1.5">
      <Input
        id={id}
        value={shown}
        readOnly={recording}
        placeholder={placeholder ?? (mac ? "e.g. Cmd+Shift+T" : "e.g. Ctrl+Shift+T")}
        onFocus={() => setFocused(true)}
        onChange={(e) => onChange(e.target.value)}
        onBlur={() => {
          setRecording(false);
          setFocused(false);
        }}
        onKeyDown={(e) => {
          if (!recording) return;
          e.preventDefault();
          if (e.code === "Escape" && !e.ctrlKey && !e.altKey && !e.shiftKey) {
            setRecording(false);
            return;
          }
          const c = chordFromEvent(e.nativeEvent);
          if (c) {
            onChange(c);
            setRecording(false);
          }
        }}
        className={cn("font-mono", recording && "border-primary text-primary", invalid && "border-destructive")}
      />
      <Button
        type="button"
        variant={recording ? "default" : "secondary"}
        size="icon"
        aria-label={recording ? "Recording shortcut" : "Record shortcut"}
        title={mac
          ? "Record: press the combination. Shortcuts macOS reserves (such as ⌘Tab) may need to be typed (e.g. Cmd+Tab)."
          : "Record: press the combination. Shortcuts with the Windows key may need to be typed (e.g. Win+Shift+S)."}
        onMouseDown={(e) => e.preventDefault()}
        onClick={(e) => {
          setRecording((r) => !r);
          (e.currentTarget.previousElementSibling as HTMLInputElement | null)?.focus();
        }}
      >
        {recording ? <Circle className="fill-current" /> : <Keyboard />}
      </Button>
    </div>
  );
}
