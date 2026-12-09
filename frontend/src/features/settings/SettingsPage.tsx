import { useEffect, useState } from "react";
import { Download, FolderOpen, RotateCcw, Upload } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Slider } from "@/components/ui/slider";
import { Switch } from "@/components/ui/switch";
import { api } from "@/services/api";
import { useApp } from "@/stores/app";
import { HotkeyInput } from "@/features/actions/HotkeyInput";
import { displayChord, isMac, isSupported, words } from "@/lib/platform";
import type { Diagnostics, MonitorInfo, Settings } from "@/types";

function Section({ id, title, children }: { id: string; title: string; children: React.ReactNode }) {
  return (
    <section id={id} className="scroll-mt-6">
      <h2 className="mb-2 font-display text-[13px] font-semibold uppercase tracking-wider text-muted-foreground">{title}</h2>
      <div className="divide-y divide-border rounded-2xl border border-border bg-card">{children}</div>
    </section>
  );
}

function Row({ label, hint, error, children, htmlFor }: { label: string; hint?: string; error?: string; children: React.ReactNode; htmlFor?: string }) {
  return (
    <div className="flex items-center justify-between gap-6 px-4 py-3">
      <div className="min-w-0">
        <label htmlFor={htmlFor} className="text-[13px] font-medium">{label}</label>
        {hint && <p className="text-[12px] text-muted-foreground">{hint}</p>}
        {error && <p className="text-[12px] text-destructive" role="alert">{error}</p>}
      </div>
      <div className="w-64 shrink-0 flex justify-end">{children}</div>
    </div>
  );
}

/** A row with a slider whose label shows the value live while dragging; the
 * setting is saved when the drag ends. */
function SliderRow({ label, hint, value, min, max, step, disabled, ariaLabel, onCommit }: {
  label: (v: number) => string; hint?: string; value: number; min: number; max: number; step: number;
  disabled?: boolean; ariaLabel: string; onCommit: (v: number) => void;
}) {
  const [draft, setDraft] = useState<number | null>(null);
  return (
    <Row label={label(draft ?? value)} hint={hint}>
      <Slider min={min} max={max} step={step} value={[value]} disabled={disabled} ariaLabel={ariaLabel}
        onDraft={([v]) => setDraft(v)}
        onValueCommit={([v]) => { setDraft(null); if (v !== value) onCommit(v); }} />
    </Row>
  );
}

const EDGES = [["left", "Left"], ["right", "Right"], ["top", "Top"], ["bottom", "Bottom"]].map(([value, label]) => ({ value, label }));

const POSITIONS = [
  ["top-left", "Top left"], ["top-center", "Top centre"], ["top-right", "Top right"], ["center", "Centre"],
  ["bottom-left", "Bottom left"], ["bottom-center", "Bottom centre"], ["bottom-right", "Bottom right"],
].map(([value, label]) => ({ value, label }));

/** Debounced hotkey field: saves after typing stops. */
function HotkeySetting({ value, onSave, error }: { value: string; onSave: (v: string) => void; error?: string }) {
  const [v, setV] = useState(value);
  useEffect(() => setV(value), [value]);
  useEffect(() => {
    if (v === value) return;
    const t = setTimeout(() => onSave(v), 600);
    return () => clearTimeout(t);
  }, [v]); // eslint-disable-line react-hooks/exhaustive-deps
  return <div className="w-full"><HotkeyInput value={v} onChange={setV} invalid={Boolean(error)} placeholder="Not set" /></div>;
}

export function SettingsPage() {
  const state = useApp((s) => s.state!);
  const call = useApp((s) => s.call);
  const s = state.config.settings;
  const he = state.hotkeyErrors;
  const k = s.keyboard;
  const [monitors, setMonitors] = useState<MonitorInfo[]>([]);
  const [diag, setDiag] = useState<Diagnostics | null>(null);
  const [confirmReset, setConfirmReset] = useState(false);

  useEffect(() => {
    api.listMonitors().then((m) => setMonitors(m ?? [])).catch(() => {});
    api.diagnostics().then(setDiag).catch(() => {});
  }, []);

  const save = (patch: (s: Settings) => Settings) => call(api.updateSettings(patch(structuredClone(s))));
  const kb = (p: Partial<Settings["keyboard"]>) => save((x) => ({ ...x, keyboard: { ...x.keyboard, ...p } }));
  const ov = (p: Partial<Settings["overlay"]>) => save((x) => ({ ...x, overlay: { ...x.overlay, ...p } }));
  const native = isSupported(state.platform);
  const mac = isMac(state.platform);
  const w = words(state.platform);

  return (
    <div className="h-full overflow-y-auto px-10 py-8">
      <div className="mx-auto max-w-3xl space-y-8">
        <div>
          <h1 className="font-display text-2xl font-semibold tracking-tight">Settings</h1>
          <p className="text-[13px] text-muted-foreground">Changes save automatically.</p>
        </div>

        <Section id="general" title="General">
          <Row label={w.startup} hint={mac
            ? "Starts NumDeck in the menu bar when you log in (a LaunchAgent in your user Library). Works once NumDeck runs from a fixed place such as Applications."
            : "Starts NumDeck in the tray when you sign in. Per-user, no admin rights needed."} htmlFor="s-startup">
            <Switch id="s-startup" checked={s.launchOnStartup} disabled={!native} onCheckedChange={(v) => save((x) => ({ ...x, launchOnStartup: v }))} />
          </Row>
          <Row label="Start minimized" hint={`Open in the ${w.tray} instead of showing this window.`} htmlFor="s-min">
            <Switch id="s-min" checked={s.startMinimized} onCheckedChange={(v) => save((x) => ({ ...x, startMinimized: v }))} />
          </Row>
          {!mac && (
            <Row label="Minimize to system tray" hint="Minimizing hides the window to the tray. Closing the window always keeps NumDeck running; quit from the tray." htmlFor="s-tray">
              <Switch id="s-tray" checked={s.minimizeToTray} onCheckedChange={(v) => save((x) => ({ ...x, minimizeToTray: v }))} />
            </Row>
          )}
          <Row label="Theme">
            <Select ariaLabel="Theme" value={s.theme} onValueChange={(v) => save((x) => ({ ...x, theme: v as Settings["theme"] }))}
              options={[{ value: "dark", label: "Dark" }, { value: "light", label: "Light" }, { value: "system", label: `Match ${w.system}` }]} />
          </Row>
        </Section>

        <Section id="keyboard" title="Keyboard">
          <Row label="Activation" hint={mac
            ? "Macs have no Num Lock, so the keypad's Clear key (Num Lock on PC keyboards) pauses and resumes NumDeck. Toggle mode: shortcut mode alone decides."
            : "Num Lock mode: keypad runs actions while Num Lock is on. Toggle mode: shortcut mode alone decides, whatever Num Lock is."}>
            <Select ariaLabel="Activation mode" value={k.activationMode} onValueChange={(v) => kb({ activationMode: v as "numlock" | "hotkey" })}
              options={[{ value: "numlock", label: mac ? "Clear key toggles" : "Num Lock on" }, { value: "hotkey", label: "Toggle shortcut" }]} />
          </Row>
          <Row label="Toggle shortcut mode" hint="Turns shortcut mode on and off from anywhere." error={he.toggle}>
            <HotkeySetting value={k.toggleHotkey} error={he.toggle} onSave={(v) => kb({ toggleHotkey: v })} />
          </Row>
          <Row label="Temporary bypass" hint="Lets the keypad type numbers for a while." error={he.bypass}>
            <HotkeySetting value={k.bypassHotkey} error={he.bypass} onSave={(v) => kb({ bypassHotkey: v })} />
          </Row>
          <Row label="Bypass duration (seconds)" htmlFor="s-bypass">
            <Input id="s-bypass" type="number" min={1} max={3600} className="w-24" value={k.bypassSeconds}
              onChange={(e) => { const n = Number(e.target.value); if (n >= 1 && n <= 3600) kb({ bypassSeconds: n }); }} />
          </Row>
          <Row label="Emergency disable" hint="Turns all shortcuts off immediately and restores the keypad." error={he.emergency}>
            <HotkeySetting value={k.emergencyHotkey} error={he.emergency} onSave={(v) => kb({ emergencyHotkey: v })} />
          </Row>
          <Row label="Show overlay" error={he.overlay}>
            <HotkeySetting value={k.overlayHotkey} error={he.overlay} onSave={(v) => kb({ overlayHotkey: v })} />
          </Row>
          <Row label="Prevent repeats when a key is held" hint="Holding a key runs its action once." htmlFor="s-rep">
            <Switch id="s-rep" checked={k.preventRepeat} onCheckedChange={(v) => kb({ preventRepeat: v })} />
          </Row>
          <Row label="No keypad? Use the number row" hint="Also trigger keys 1–9 with a modifier plus the number row (works whenever shortcut mode is on)."
            error={Object.entries(he).filter(([k]) => k.startsWith("alt:")).map(([, v]) => v)[0]}>
            <Select ariaLabel="Number row trigger" value={k.altTrigger || "off"} onValueChange={(v) => kb({ altTrigger: v === "off" ? "" : v })}
              options={[{ value: "off", label: "Off" }, ...["Ctrl+Alt", "Ctrl+Shift", "Alt+Shift", "Ctrl+Alt+Shift"].map((m) => ({ value: m, label: mac ? `${displayChord(`${m}+1`, state.platform).slice(0, -1)} 1…9` : `${m} + 1…9` }))]} />
          </Row>
        </Section>

        <Section id="overlay" title="Overlay">
          <Row label="Show overlay" hint="A grid of your keys that floats above other windows. It never takes focus." htmlFor="o-en">
            <Switch id="o-en" checked={s.overlay.enabled} onCheckedChange={(v) => ov({ enabled: v })} />
          </Row>
          <Row label="Dock to screen edge" hint="The NumDeck icon sits on the edge of the screen. Click it to open the deck beside it; drag it to move it to any edge." htmlFor="o-dock">
            <Switch id="o-dock" checked={s.overlay.dock} disabled={!s.overlay.enabled} onCheckedChange={(v) => ov({ dock: v })} />
          </Row>
          {s.overlay.dock ? (
            <>
              <Row label="Edge">
                <Select ariaLabel="Dock edge" value={s.overlay.dockEdge} disabled={!s.overlay.enabled}
                  onValueChange={(v) => ov({ dockEdge: v as Settings["overlay"]["dockEdge"] })} options={EDGES} />
              </Row>
              <SliderRow label={(v) => `Position along the edge: ${v}%`} min={0} max={100} step={1}
                value={Math.round(s.overlay.dockOffset * 100)} disabled={!s.overlay.enabled}
                ariaLabel="Position along the edge" onCommit={(v) => ov({ dockOffset: v / 100 })} />
              <Row label="Display">
                <Select ariaLabel="Dock display" value={String(s.overlay.dockMonitor)} disabled={!s.overlay.enabled}
                  onValueChange={(v) => ov({ dockMonitor: Number(v) })}
                  options={[{ value: "0", label: mac ? "Main display" : "Primary display" },
                    ...monitors.map((m) => ({ value: String(m.index), label: m.label }))]} />
              </Row>
            </>
          ) : (
            <>
              <Row label="Position">
                <Select ariaLabel="Overlay position" value={s.overlay.position} onValueChange={(v) => ov({ position: v })} options={POSITIONS} />
              </Row>
              <Row label="Display">
                <Select ariaLabel="Overlay display" value={String(s.overlay.monitor)} onValueChange={(v) => ov({ monitor: Number(v) })}
                  options={[{ value: "-1", label: "Where the mouse is" }, { value: "0", label: "Primary display" },
                    ...monitors.map((m) => ({ value: String(m.index), label: m.label }))]} />
              </Row>
            </>
          )}
          {s.overlay.dock && (
            <>
              <Row label="Click through the deck" hint="The deck is a display for the keypad: the mouse passes through it. Turn off to click its keys, close it with × and resize it from the corner." htmlFor="o-ct">
                <Switch id="o-ct" checked={s.overlay.clickThrough} disabled={!s.overlay.enabled} onCheckedChange={(v) => ov({ clickThrough: v })} />
              </Row>
              <Row label="Show the icon only while NumDeck is closed" hint="Hides the edge icon while the NumDeck window is open." htmlFor="o-hide">
                <Switch id="o-hide" checked={s.overlay.hideIconWithWindow} disabled={!s.overlay.enabled} onCheckedChange={(v) => ov({ hideIconWithWindow: v })} />
              </Row>
            </>
          )}
          <SliderRow label={(v) => `Deck size: ${v}%`} hint={s.overlay.dock && !s.overlay.clickThrough ? "You can also drag the deck's corner grip." : undefined}
            min={70} max={160} step={5} value={Math.round(s.overlay.scale * 100)} disabled={!s.overlay.enabled}
            ariaLabel="Deck size" onCommit={(v) => ov({ scale: v / 100 })} />
          <Row label="Open when shortcut mode turns on" hint="Shows the deck briefly each time shortcut mode turns on or you switch profile." htmlFor="o-act">
            <Switch id="o-act" checked={s.overlay.showOnActivate} disabled={!s.overlay.enabled} onCheckedChange={(v) => ov({ showOnActivate: v })} />
          </Row>
          <Row label="Keep open" hint="The deck stays on screen instead of opening from the icon." htmlFor="o-per">
            <Switch id="o-per" checked={s.overlay.persistent} disabled={!s.overlay.enabled} onCheckedChange={(v) => ov({ persistent: v })} />
          </Row>
          <SliderRow label={(v) => `Display time: ${(v / 1000).toFixed(1)} s`} hint="How long the deck stays when it opens by itself."
            min={500} max={10000} step={250} value={s.overlay.durationMs} disabled={!s.overlay.enabled || s.overlay.persistent}
            ariaLabel="Display time" onCommit={(v) => ov({ durationMs: v })} />
          <SliderRow label={(v) => `Opacity: ${v}%`} hint="Applies to the deck and the NumDeck icon."
            min={30} max={100} step={1} value={Math.round(s.overlay.opacity * 100)} disabled={!s.overlay.enabled}
            ariaLabel="Opacity" onCommit={(v) => ov({ opacity: v / 100 })} />
          <div className="px-4 py-3">
            <Button variant="secondary" size="sm" disabled={!native || !s.overlay.enabled} onClick={() => api.toggleOverlay()}>Open or close deck</Button>
          </div>
        </Section>

        <Section id="data" title="Data">
          <Row label="Export profiles" hint="Save all profiles to a JSON file.">
            <Button variant="secondary" size="sm" onClick={async () => {
              const p = await call(api.exportProfiles([]));
              if (p) toast.success("Exported", { description: p });
            }}><Download />Export</Button>
          </Row>
          <Row label="Import profiles" hint="Imported commands and scripts stay disabled until you approve them.">
            <Button variant="secondary" size="sm" onClick={async () => {
              const r = await call(api.importProfiles());
              if (r?.imported?.length) toast.success(`Imported ${r.imported.join(", ")}`);
              if (r?.errors?.length) toast.warning("Some profiles were skipped", { description: r.errors.join("\n") });
            }}><Upload />Import</Button>
          </Row>
          <Row label="Reset settings" hint="Restores default preferences. Profiles are kept.">
            <Button variant="destructive" size="sm" onClick={() => setConfirmReset(true)}><RotateCcw />Reset</Button>
          </Row>
          <Row label="Configuration folder" hint={state.dataDir}>
            <Button variant="secondary" size="sm" disabled={!native} onClick={() => call(api.openConfigDir())}><FolderOpen />Open</Button>
          </Row>
        </Section>

        <Section id="about" title="About">
          <div className="grid gap-1.5 px-4 py-4 text-[13px]">
            <p><span className="font-semibold">NumDeck {state.version}</span> · {diag?.license ?? "MIT License"}</p>
            <p className="text-muted-foreground">{diag?.supportedOs}</p>
          </div>
          {diag && (
            <dl className="grid grid-cols-[180px_1fr] gap-x-4 gap-y-1 px-4 py-4 font-mono text-[12px]">
              {([
                ["OS", mac ? `macOS ${diag.osBuild}` : `${diag.os}${diag.osBuild ? ` build ${diag.osBuild}` : ""}`],
                [mac ? "Web view" : "WebView2", diag.webView2],
                ["Go", diag.goVersion],
                [mac ? "Keyboard event tap" : "Keyboard hook", diag.hookInstalled ? "installed" : "not installed"],
                ["Dropped key events", String(diag.droppedKeys)],
                ["Goroutines", String(diag.goroutines)],
                ["Go heap", `${diag.heapMB} MB`],
                ["Action types", String(diag.actionTypes)],
                ["Log file", diag.logFile || "—"],
                ...(diag.nativeError ? [["Native errors", diag.nativeError]] : []),
              ] as [string, string][]).map(([k, v]) => (
                <div key={k} className="contents">
                  <dt className="text-muted-foreground">{k}</dt>
                  <dd className="break-all">{v}</dd>
                </div>
              ))}
            </dl>
          )}
          <div className="flex gap-2 px-4 py-3">
            <Button variant="secondary" size="sm" onClick={async () => {
              const d = await api.diagnostics();
              await navigator.clipboard.writeText(JSON.stringify(d, null, 2));
              toast.success("Diagnostics copied");
            }}>Copy diagnostics</Button>
            <Button variant="ghost" size="sm" onClick={() => api.quit()}>Quit NumDeck</Button>
          </div>
        </Section>
      </div>

      <Dialog open={confirmReset} onOpenChange={setConfirmReset}>
        <DialogContent title="Reset settings?" description="Keyboard, overlay and general preferences return to their defaults. Your profiles and key assignments are kept.">
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={() => setConfirmReset(false)}>Cancel</Button>
            <Button variant="destructive" onClick={async () => {
              if ((await call(api.resetSettings(), "Settings reset")) !== undefined) setConfirmReset(false);
            }}>Reset</Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
