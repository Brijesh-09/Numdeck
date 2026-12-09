import { Check, ChevronsUpDown, Grid3x3, Layers, Lock, LockOpen, Settings, Timer } from "lucide-react";
import { Switch } from "@/components/ui/switch";
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Tooltip } from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";
import { api } from "@/services/api";
import { useApp, type Page } from "@/stores/app";
import { displayChord, isMac, usePlatform } from "@/lib/platform";
import { useNow } from "@/hooks/useNow";

const NAV: { id: Page; label: string; icon: typeof Grid3x3 }[] = [
  { id: "keypad", label: "Keypad", icon: Grid3x3 },
  { id: "profiles", label: "Profiles", icon: Layers },
  { id: "settings", label: "Settings", icon: Settings },
];

export function ProfileSwitcher() {
  const config = useApp((s) => s.state!.config);
  const call = useApp((s) => s.call);
  const os = usePlatform();
  const active = config.profiles.find((p) => p.id === config.activeProfileId) ?? config.profiles[0];
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <button className="flex w-full items-center gap-2 rounded-xl border border-border bg-card px-3 py-2 text-left hover:bg-card-hover" aria-label="Switch profile">
          <span className="min-w-0 flex-1">
            <span className="block text-[11px] text-muted-foreground">Active profile</span>
            <span className="block truncate text-[13px] font-medium">{active?.name}</span>
          </span>
          <ChevronsUpDown className="size-4 text-muted-foreground" />
        </button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-56">
        <DropdownMenuLabel>Profiles</DropdownMenuLabel>
        {config.profiles.map((p) => (
          <DropdownMenuItem key={p.id} onSelect={() => { useApp.getState().setDraft(null); call(api.setActiveProfile(p.id)); }}>
            <Check className={cn(p.id === config.activeProfileId ? "opacity-100" : "opacity-0")} />
            <span className="flex-1 truncate">{p.name}</span>
            {p.hotkey && <span className="font-mono text-[10px] text-muted-foreground">{displayChord(p.hotkey, os)}</span>}
          </DropdownMenuItem>
        ))}
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={() => useApp.getState().setPage("profiles")}><Layers />Manage profiles…</DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function Sidebar() {
  const page = useApp((s) => s.page);
  const setPage = useApp((s) => s.setPage);
  const state = useApp((s) => s.state!);
  const call = useApp((s) => s.call);
  const now = useNow(state.bypassUntil > 0 ? 1000 : 0);
  const kb = state.config.settings.keyboard;
  const bypassLeft = state.bypassUntil > now ? Math.ceil((state.bypassUntil - now) / 1000) : 0;
  const mac = isMac(state.platform);
  const numlockMode = kb.activationMode === "numlock";

  return (
    <nav className="flex w-[232px] shrink-0 flex-col border-r border-border bg-panel px-3 py-4">
      <div className="mb-5 flex items-center gap-2.5 px-2">
        <div className="grid size-7 grid-cols-3 gap-[2px] rounded-lg bg-primary p-[5px]" aria-hidden>
          {Array.from({ length: 9 }).map((_, i) => (
            <span key={i} className={cn("rounded-[2px] bg-white", i === 4 ? "opacity-100" : "opacity-60")} />
          ))}
        </div>
        <span className="font-display text-[15px] font-semibold tracking-tight">NumDeck</span>
      </div>

      <ProfileSwitcher />

      <div className="mt-4 space-y-0.5">
        {NAV.map((n) => (
          <button
            key={n.id}
            onClick={() => setPage(n.id)}
            className={cn(
              "flex w-full items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-[13px] transition-colors",
              page === n.id ? "bg-muted font-medium text-foreground" : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
            )}
            aria-current={page === n.id ? "page" : undefined}
          >
            <n.icon className="size-4" />
            {n.label}
          </button>
        ))}
      </div>

      <div className="mt-auto space-y-2">
        <div className="rounded-xl border border-border bg-card p-3">
          <div className="flex items-center justify-between">
            <label htmlFor="shortcut-mode" className="text-[13px] font-medium">Shortcut mode</label>
            <Switch id="shortcut-mode" checked={state.config.shortcutsEnabled}
              onCheckedChange={(v) => call(api.setShortcutsEnabled(v))} />
          </div>
          <div className="mt-2.5 flex items-center gap-2 text-[12px]" aria-live="polite">
            <span className={cn("size-2 rounded-full", state.shortcutActive ? "bg-success shadow-[0_0_8px_var(--success)]" : "bg-muted-foreground/40")} />
            <span className="text-muted-foreground">
              {state.needsPermission ? "Needs Accessibility permission"
                : state.shortcutActive ? "Active: keypad runs actions"
                : !state.config.shortcutsEnabled ? "Off: keypad types numbers"
                : bypassLeft > 0 ? `Bypassed for ${bypassLeft}s`
                : numlockMode && !state.numLock ? (mac ? "Paused: press Clear to resume" : "Waiting for Num Lock")
                : "Inactive"}
            </span>
          </div>
          {numlockMode && (
            <div className="mt-2 flex items-center gap-2 text-[12px] text-muted-foreground">
              {state.numLock ? <Lock className="size-3.5 text-success" /> : <LockOpen className="size-3.5" />}
              {mac ? <>Keypad {state.numLock ? "on" : "paused"} (Clear toggles)</> : <>Num Lock {state.numLock ? "on" : "off"}</>}
            </div>
          )}
          <Tooltip content={`Let the keypad type numbers for ${kb.bypassSeconds}s (${displayChord(kb.bypassHotkey, state.platform) || "no shortcut"})`}>
            <button
              onClick={() => api.toggleBypass()}
              disabled={!state.config.shortcutsEnabled}
              className={cn(
                "mt-2.5 flex w-full items-center justify-center gap-1.5 rounded-lg border border-border py-1 text-[12px] transition-colors hover:bg-muted disabled:opacity-40",
                bypassLeft > 0 && "border-warning/40 bg-warning/10 text-warning",
              )}
            >
              <Timer className="size-3.5" />
              {bypassLeft > 0 ? `End bypass (${bypassLeft}s)` : "Type numbers temporarily"}
            </button>
          </Tooltip>
        </div>
        <p className="px-2 text-[11px] text-muted-foreground/70">
          Emergency off: <span className="font-mono">{displayChord(kb.emergencyHotkey, state.platform) || "not set"}</span>
        </p>
      </div>
    </nav>
  );
}
