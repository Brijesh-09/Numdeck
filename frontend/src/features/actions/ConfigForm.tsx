import { useEffect, useMemo, useState } from "react";
import { AppWindow, FolderOpen, Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input, Label, Textarea } from "@/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Select } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { api } from "@/services/api";
import type { ActionMeta, Field, InstalledApp } from "@/types";
import { HotkeyInput } from "./HotkeyInput";
import { forOS, usePlatform, words } from "@/lib/platform";

/** Default config for a new step of the given action type on os. */
export function defaultConfig(meta: ActionMeta, os = "windows"): Record<string, unknown> {
  const cfg: Record<string, unknown> = {};
  for (const f of forOS(meta.fields, os)) {
    const opts = forOS(f.options, os);
    if (f.default !== undefined && f.default !== null && (f.type !== "select" || opts.some((o) => o.value === f.default))) cfg[f.key] = f.default;
    else if (f.type === "select" && opts.length) cfg[f.key] = opts[0].value;
  }
  return cfg;
}

let appsCache: Promise<InstalledApp[]> | null = null;
function loadApps() {
  appsCache ??= api.listApps().then((a) => a ?? []).catch(() => []);
  return appsCache;
}

function AppPicker({ onPick }: { onPick: (path: string) => void }) {
  const [apps, setApps] = useState<InstalledApp[] | null>(null);
  const [q, setQ] = useState("");
  const [open, setOpen] = useState(false);
  const appSource = words(usePlatform()).appSource;
  useEffect(() => {
    if (open && !apps) loadApps().then(setApps);
  }, [open, apps]);
  const list = useMemo(
    () => (apps ?? []).filter((a) => a.name.toLowerCase().includes(q.toLowerCase())).slice(0, 200),
    [apps, q],
  );
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button type="button" variant="secondary" size="icon" aria-label="Choose installed app" title="Installed apps">
          <AppWindow />
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-80" align="end">
        <div className="relative">
          <Search className="pointer-events-none absolute left-2.5 top-2 size-4 text-muted-foreground" />
          <Input autoFocus value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search installed apps" className="pl-8" />
        </div>
        <div className="mt-2 max-h-72 overflow-y-auto">
          {apps === null && <p className="p-3 text-xs text-muted-foreground">Loading…</p>}
          {apps?.length === 0 && <p className="p-3 text-xs text-muted-foreground">No apps found in the {appSource}.</p>}
          {list.map((a) => (
            <button
              key={a.path}
              className="block w-full truncate rounded-md px-2 py-1.5 text-left text-[13px] hover:bg-muted"
              onClick={() => {
                onPick(a.path);
                setOpen(false);
              }}
            >
              {a.name}
            </button>
          ))}
        </div>
      </PopoverContent>
    </Popover>
  );
}

function FieldControl({ field, value, onChange }: { field: Field; value: unknown; onChange: (v: unknown) => void }) {
  const os = usePlatform();
  const str = value === undefined || value === null ? "" : String(value);
  const id = `f-${field.key}`;
  switch (field.type) {
    case "textarea":
      return <Textarea id={id} value={str} placeholder={field.placeholder} onChange={(e) => onChange(e.target.value)} rows={4} />;
    case "number":
      return (
        <Input id={id} type="number" value={str} min={field.min} max={field.max} placeholder={field.placeholder}
          onChange={(e) => onChange(e.target.value === "" ? undefined : Number(e.target.value))} />
      );
    case "bool":
      return <Switch id={id} checked={Boolean(value)} onCheckedChange={(v) => onChange(v)} />;
    case "select":
      {
        // A value from another OS (a profile imported from Windows on a Mac)
        // stays visible so the user can see what to change.
        const opts = forOS(field.options, os);
        const current = (field.options ?? []).find((o) => o.value === str);
        if (current && !opts.includes(current)) opts.unshift({ ...current, label: `${current.label} (not available here)` });
        return <Select ariaLabel={field.label} value={str} onValueChange={onChange} options={opts} />;
      }
    case "hotkey":
      return <HotkeyInput id={id} value={str} onChange={onChange} placeholder={field.placeholder} />;
    case "file":
    case "folder":
    case "app":
      return (
        <div className="flex gap-1.5">
          <Input id={id} value={str} placeholder={field.placeholder} onChange={(e) => onChange(e.target.value)} className="font-mono text-xs" />
          {field.type === "app" && <AppPicker onPick={onChange} />}
          <Button type="button" variant="secondary" size="icon" aria-label="Browse" title="Browse"
            onClick={async () => {
              const p = field.type === "folder" ? await api.browseFolder(field.label) : await api.browseFile(field.label);
              if (p) onChange(p);
            }}>
            <FolderOpen />
          </Button>
        </div>
      );
    default:
      return <Input id={id} value={str} placeholder={field.placeholder} onChange={(e) => onChange(e.target.value)} />;
  }
}

/** Renders a configuration form from action metadata. */
export function ConfigForm({
  meta, config, onChange,
}: { meta: ActionMeta; config: Record<string, unknown>; onChange: (c: Record<string, unknown>) => void }) {
  const os = usePlatform();
  return (
    <div className="grid gap-3">
      {forOS(meta.fields, os).map((f) => (
        <div key={f.key} className={f.type === "bool" ? "flex items-center justify-between gap-3" : "grid gap-1.5"}>
          <div>
            <Label htmlFor={`f-${f.key}`}>
              {f.label}
              {f.required && <span className="text-destructive"> *</span>}
            </Label>
            {f.help && f.type === "bool" && <p className="mt-0.5 text-[11px] text-muted-foreground/80">{f.help}</p>}
          </div>
          <FieldControl
            field={f}
            value={config[f.key]}
            onChange={(v) => {
              const next = { ...config };
              if (v === undefined) delete next[f.key];
              else next[f.key] = v;
              onChange(next);
            }}
          />
          {f.help && f.type !== "bool" && <p className="text-[11px] text-muted-foreground/80">{f.help}</p>}
        </div>
      ))}
    </div>
  );
}
