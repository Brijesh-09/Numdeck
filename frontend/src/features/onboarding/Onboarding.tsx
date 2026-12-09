import { useEffect, useState } from "react";
import { ArrowLeft, ArrowRight, Check, Keyboard, Lock, LockOpen, Play, ShieldCheck } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { Icon } from "@/lib/icons";
import { KEY_ORDER, cn } from "@/lib/utils";
import { api } from "@/services/api";
import { useApp } from "@/stores/app";
import { displayChord, isMac, isSupported, words } from "@/lib/platform";

const STEPS = ["Welcome", "Keypad", "Num Lock", "Profile", "Try it", "Startup"];
const MAC_STEPS = ["Welcome", "Keypad", "On/off", "Profile", "Try it", "Login"];

/** Keys 1-9 pressed on the numeric keypad (KeyboardEvent.location 3). */
export function keypadDigit(e: Pick<KeyboardEvent, "code" | "location">): string | null {
  const m = /^Numpad([1-9])$/.exec(e.code);
  if (m) return m[1];
  // With Num Lock off the keypad sends navigation codes from the numpad location.
  if (e.location === 3) {
    const nav: Record<string, string> = { End: "1", ArrowDown: "2", PageDown: "3", ArrowLeft: "4", Clear: "5", ArrowRight: "6", Home: "7", ArrowUp: "8", PageUp: "9" };
    return nav[e.code] ?? null;
  }
  return null;
}

export function Onboarding() {
  const state = useApp((s) => s.state!);
  const call = useApp((s) => s.call);
  const runs = useApp((s) => s.lastBySource);
  const [step, setStep] = useState(0);
  const [pressed, setPressed] = useState<Set<string>>(new Set());
  const [noKeypad, setNoKeypad] = useState(false);
  const mac = isMac(state.platform);
  const native = isSupported(state.platform);
  const w = words(state.platform);
  const os = state.platform;
  const steps = mac ? MAC_STEPS : STEPS;
  const [startup, setStartup] = useState(native);
  const config = state.config;
  const active = config.profiles.find((p) => p.id === config.activeProfileId) ?? config.profiles[0];
  const firstKey = KEY_ORDER.find((k) => active.keys[k]);

  // While testing the keypad, bypass interception so presses reach this window.
  useEffect(() => {
    if (step !== 1) return;
    api.setBypass(300).catch(() => {});
    const onKey = (e: KeyboardEvent) => {
      const d = keypadDigit(e);
      if (d) {
        e.preventDefault();
        setPressed((p) => new Set(p).add(d));
      }
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      api.setBypass(0).catch(() => {});
    };
  }, [step]);

  const finish = async () => {
    if ((await call(api.completeOnboarding(active.id, startup && native))) !== undefined) {
      useApp.getState().setPage("keypad");
    }
  };

  const lastRun = firstKey ? runs[`key:${active.id}:${firstKey}`] : undefined;

  return (
    <div className="fixed inset-0 z-30 flex items-center justify-center bg-background/95 backdrop-blur-sm">
      <div className="w-[min(640px,calc(100vw-48px))] rounded-3xl border border-border bg-panel p-8 shadow-2xl animate-in">
        <div className="mb-6 flex items-center gap-1.5" aria-label={`Step ${step + 1} of ${steps.length}`}>
          {steps.map((s, i) => (
            <span key={s} className={cn("h-1 flex-1 rounded-full transition-colors", i <= step ? "bg-primary" : "bg-muted")} />
          ))}
        </div>

        {step === 0 && (
          <div>
            <div className="mb-5 grid size-14 grid-cols-3 gap-1 rounded-2xl bg-primary p-2.5">
              {Array.from({ length: 9 }).map((_, i) => <span key={i} className="rounded-[3px] bg-white/80" />)}
            </div>
            <h1 className="font-display text-2xl font-semibold tracking-tight">Your keypad, now a command deck</h1>
            <p className="mt-2 text-[14px] text-muted-foreground">
              NumDeck turns keypad keys 1–9 into shortcuts: apps, websites, {w.system} controls, media keys, AI tools and
              multi-step workflows. No extra hardware, no account, and everything stays on this {mac ? "Mac" : "PC"}.
            </p>
          </div>
        )}

        {step === 1 && (
          <div>
            <h1 className="font-display text-xl font-semibold">Press a few keypad keys</h1>
            <p className="mt-1 text-[13px] text-muted-foreground">Shortcuts are paused while you test, so nothing will run.</p>
            <div className="mx-auto mt-5 grid w-56 grid-cols-3 gap-2">
              {KEY_ORDER.map((k) => (
                <span key={k} className={cn("flex aspect-square items-center justify-center rounded-xl border font-mono text-lg transition-all",
                  pressed.has(k) ? "border-success bg-success/15 text-success scale-105" : "border-border bg-card text-muted-foreground")}>
                  {k}
                </span>
              ))}
            </div>
            <p className="mt-4 text-center text-[13px]" aria-live="polite">
              {pressed.size > 0 ? <span className="text-success">Keypad detected. {pressed.size} of 9 keys seen.</span> : "Waiting for keypad input…"}
            </p>
            {!noKeypad ? (
              <button className="mx-auto mt-3 block text-xs text-muted-foreground underline underline-offset-2" onClick={() => setNoKeypad(true)}>
                I don’t have a numeric keypad
              </button>
            ) : (
              <div className="mt-4 rounded-xl border border-border bg-card p-3 text-[12px] text-muted-foreground">
                {mac
                  ? "NumDeck listens to a numeric keypad, like the one on Apple's full-size Magic Keyboard or any USB keypad."
                  : "NumDeck listens to the physical keypad. Laptops often have one built into the letter keys (Fn or NumLk); USB keypads cost very little."} You can also trigger keys with a modifier plus the number row:
                <Button size="sm" variant="secondary" className="mt-2" onClick={async () => {
                  const s = structuredClone(config.settings);
                  s.keyboard.altTrigger = "Ctrl+Alt";
                  await call(api.updateSettings(s), `${displayChord("Ctrl+Alt+1", os).replace(/\+?1$/, "")} + 1…9 enabled`);
                }}>
                  <Keyboard />Use {mac ? "⌃⌥" : "Ctrl+Alt"} + 1…9
                </Button>
              </div>
            )}
          </div>
        )}

        {step === 2 && (
          <div>
            <h1 className="font-display text-xl font-semibold">{mac ? "The Clear key is your on/off switch" : "Num Lock is your on/off switch"}</h1>
            {mac && (
              <p className="mt-1 text-[13px] text-muted-foreground">
                Macs have no Num Lock light, so NumDeck uses the keypad’s Clear key (labelled Num Lock on PC keypads) to pause and resume.
              </p>
            )}
            <div className="mt-4 grid grid-cols-2 gap-3">
              <div className={cn("rounded-2xl border p-4", state.numLock ? "border-success/50 bg-success/5" : "border-border")}>
                <Lock className="size-5 text-success" />
                <p className="mt-2 text-[13px] font-medium">{mac ? "On" : "Num Lock on"}</p>
                <p className="text-[12px] text-muted-foreground">Keys 1–9 run your actions. Other apps don’t receive those key presses.</p>
              </div>
              <div className={cn("rounded-2xl border p-4", !state.numLock ? "border-primary/50 bg-primary/5" : "border-border")}>
                <LockOpen className="size-5" />
                <p className="mt-2 text-[13px] font-medium">{mac ? "Paused" : "Num Lock off"}</p>
                <p className="text-[12px] text-muted-foreground">The keypad works exactly as normal.</p>
              </div>
            </div>
            <p className="mt-4 text-[12px] text-muted-foreground">
              Right now {mac ? "NumDeck is" : "Num Lock is"} <b className="text-foreground">{state.numLock ? "on" : mac ? "paused" : "off"}</b>. Unassigned keys, 0, and
              {mac ? " ⌃/⌥/⇧/⌘+keypad" : " Ctrl/Alt/Shift+keypad"} always behave normally. Emergency off: <span className="font-mono">{displayChord(config.settings.keyboard.emergencyHotkey, os)}</span>.
            </p>
            {mac && (
              <div className={cn("mt-4 flex items-start gap-3 rounded-2xl border p-4", state.needsPermission ? "border-warning/60 bg-warning/5" : "border-success/50 bg-success/5")}>
                <ShieldCheck className={cn("mt-0.5 size-5 shrink-0", state.needsPermission ? "text-warning" : "text-success")} />
                <div className="flex-1 text-[12px] text-muted-foreground">
                  <p className="text-[13px] font-medium text-foreground">
                    {state.needsPermission ? "Allow Accessibility access" : "Accessibility access granted"}
                  </p>
                  {state.needsPermission
                    ? "macOS only lets NumDeck read the keypad after you switch it on in System Settings › Privacy & Security › Accessibility (called “Device Control and Data Access” on newer macOS). NumDeck notices the change within a few seconds."
                    : "NumDeck can read the keypad."}
                  {state.needsPermission && (
                    <Button size="sm" variant="secondary" className="mt-2" onClick={() => call(api.requestAccessibility())}>Open System Settings</Button>
                  )}
                </div>
              </div>
            )}
          </div>
        )}

        {step === 3 && (
          <div>
            <h1 className="font-display text-xl font-semibold">Pick a starting profile</h1>
            <p className="mt-1 text-[13px] text-muted-foreground">You can edit every key, and switch profiles any time.</p>
            <div className="mt-4 grid grid-cols-2 gap-2">
              {config.profiles.map((p) => (
                <button key={p.id} onClick={() => call(api.setActiveProfile(p.id))}
                  className={cn("flex items-center gap-3 rounded-2xl border p-3 text-left transition-colors hover:bg-card-hover",
                    p.id === active.id ? "border-primary bg-primary/5" : "border-border bg-card")}>
                  <div className="grid w-12 grid-cols-3 gap-0.5">
                    {KEY_ORDER.map((k) => <span key={k} className="flex aspect-square items-center justify-center rounded-[3px] bg-muted" style={{ color: p.keys[k]?.color }}>
                      {p.keys[k] && <Icon name={p.keys[k]!.icon} className="size-2.5" />}
                    </span>)}
                  </div>
                  <span className="text-[13px] font-medium">{p.name}</span>
                  {p.id === active.id && <Check className="ml-auto size-4 text-primary" />}
                </button>
              ))}
            </div>
          </div>
        )}

        {step === 4 && (
          <div>
            <h1 className="font-display text-xl font-semibold">Try your first shortcut</h1>
            <p className="mt-1 text-[13px] text-muted-foreground">
              {firstKey ? <>{mac ? "With NumDeck on, press" : "Turn Num Lock on and press"} keypad <b className="text-foreground">{firstKey}</b>, or test it here.</> : "This profile has no keys yet."}
            </p>
            {firstKey && (
              <div className="mt-5 flex items-center gap-4 rounded-2xl border border-border bg-card p-4">
                <span className="flex size-12 items-center justify-center rounded-xl" style={{ background: `color-mix(in srgb, ${active.keys[firstKey]!.color} 16%, transparent)`, color: active.keys[firstKey]!.color }}>
                  <Icon name={active.keys[firstKey]!.icon} className="size-6" />
                </span>
                <div className="flex-1">
                  <p className="text-[14px] font-medium">Key {firstKey} · {active.keys[firstKey]!.name}</p>
                  <p className="text-[12px] text-muted-foreground" aria-live="polite">
                    {lastRun ? (lastRun.kind === "finished" ? `Result: ${lastRun.status}${lastRun.message ? ` — ${lastRun.message}` : ""}` : "Running…") : "Not run yet"}
                  </p>
                </div>
                <Button onClick={() => call(api.testKey(active.id, firstKey))}><Play />Test</Button>
              </div>
            )}
          </div>
        )}

        {step === 5 && (
          <div>
            <h1 className="font-display text-xl font-semibold">{mac ? "Open at login?" : "Start with Windows?"}</h1>
            <p className="mt-1 text-[13px] text-muted-foreground">NumDeck runs quietly in the {w.tray} so your keys always work.</p>
            <div className="mt-5 flex items-center justify-between rounded-2xl border border-border bg-card p-4">
              <label htmlFor="ob-startup" className="text-[13px] font-medium">{mac ? "Open NumDeck when I log in" : "Launch NumDeck when I sign in"}</label>
              <Switch id="ob-startup" checked={startup} disabled={!native} onCheckedChange={setStartup} />
            </div>
            <p className="mt-3 text-[12px] text-muted-foreground">
              {mac
                ? "Closing the window keeps NumDeck in the menu bar. Click the grid icon in the menu bar to switch profiles or quit."
                : "Closing the window keeps NumDeck in the tray. Right-click the tray icon to switch profiles or quit."}
            </p>
          </div>
        )}

        <div className="mt-8 flex items-center justify-between">
          <Button variant="ghost" onClick={() => setStep((s) => s - 1)} disabled={step === 0}><ArrowLeft />Back</Button>
          <div className="flex items-center gap-2">
            {step < steps.length - 1 && <Button variant="subtle" onClick={finish}>Skip setup</Button>}
            {step < steps.length - 1 ? (
              <Button onClick={() => setStep((s) => s + 1)}>Continue<ArrowRight /></Button>
            ) : (
              <Button onClick={finish}>Finish<Check /></Button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
