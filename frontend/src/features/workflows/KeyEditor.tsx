import { useEffect, useMemo, useState } from "react";
import { DndContext, PointerSensor, KeyboardSensor, closestCenter, useSensor, useSensors, type DragEndEvent } from "@dnd-kit/core";
import { SortableContext, arrayMove, sortableKeyboardCoordinates, verticalListSortingStrategy } from "@dnd-kit/sortable";
import { AlertTriangle, Copy, MoreHorizontal, Play, Plus, ShieldCheck, Square, Trash2, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input, Label } from "@/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Switch } from "@/components/ui/switch";
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuSub,
  DropdownMenuSubContent, DropdownMenuSubTrigger, DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { ICON_NAMES, Icon } from "@/lib/icons";
import { ACCENTS, KEY_ORDER, cn, uid } from "@/lib/utils";
import { api } from "@/services/api";
import { useApp } from "@/stores/app";
import { ActionLibrary } from "@/features/actions/ActionLibrary";
import { defaultConfig } from "@/features/actions/ConfigForm";
import { usePlatform } from "@/lib/platform";
import type { ActionInstance, KeyAssignment, Preset } from "@/types";
import { StatusIcon, StepCard } from "./StepCard";

function IconPicker({ value, color, onChange }: { value: string; color: string; onChange: (v: string) => void }) {
  const [q, setQ] = useState("");
  const names = ICON_NAMES.filter((n) => n.toLowerCase().includes(q.toLowerCase()));
  return (
    <Popover>
      <PopoverTrigger asChild>
        <button
          className="flex size-11 shrink-0 items-center justify-center rounded-xl border border-border transition-colors hover:border-ring"
          style={{ background: `color-mix(in srgb, ${color} 16%, transparent)`, color }}
          aria-label="Choose icon"
        >
          <Icon name={value} className="size-5" />
        </button>
      </PopoverTrigger>
      <PopoverContent className="w-72">
        <Input autoFocus placeholder="Search icons" value={q} onChange={(e) => setQ(e.target.value)} />
        <div className="mt-2 grid max-h-56 grid-cols-8 gap-1 overflow-y-auto">
          {names.map((n) => (
            <button key={n} title={n} onClick={() => onChange(n)}
              className={cn("flex size-7 items-center justify-center rounded-md hover:bg-muted", n === value && "bg-primary/15 text-primary")}>
              <Icon name={n} className="size-4" />
            </button>
          ))}
        </div>
      </PopoverContent>
    </Popover>
  );
}

function AddStep({ onAdd }: { onAdd: (steps: ActionInstance[]) => void }) {
  const [open, setOpen] = useState(false);
  const types = useApp((s) => s.types);
  const os = usePlatform();
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button variant="secondary" className="w-full border-dashed"><Plus />Add action</Button>
      </PopoverTrigger>
      <PopoverContent className="flex h-[420px] w-[380px] flex-col" align="center">
        <ActionLibrary
          compact
          draggable={false}
          onPick={(p: Preset) => {
            onAdd(p.steps.map((s) => ({ ...s, id: uid(), config: { ...s.config } })));
            setOpen(false);
          }}
        />
        <div className="mt-2 border-t border-border pt-2">
          <p className="px-1 pb-1 text-[11px] uppercase tracking-wide text-muted-foreground">Blank action types</p>
          <div className="flex flex-wrap gap-1">
            {types.map((t) => (
              <button key={t.type} className="rounded-md bg-muted px-2 py-1 text-xs hover:bg-card-hover"
                onClick={() => {
                  onAdd([{ id: uid(), type: t.type, name: t.name, config: defaultConfig(t, os) }]);
                  setOpen(false);
                }}>
                {t.name}
              </button>
            ))}
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}

export function KeyEditor() {
  const draft = useApp((s) => s.draft)!;
  const profile = useApp((s) => s.activeProfile())!;
  const runs = useApp((s) => s.runs);
  const call = useApp((s) => s.call);
  const updateDraft = useApp((s) => s.updateDraft);
  const setDraft = useApp((s) => s.setDraft);
  const [error, setError] = useState("");
  const [runId, setRunId] = useState<string | null>(null);
  const a = draft.assignment;
  const run = runId ? runs[runId] : undefined;
  const running = run && run.kind !== "finished";
  const saved = profile.keys[draft.key];
  const needsReview = saved?.steps.some((s) => s.needsReview);
  const dirty = useMemo(() => JSON.stringify(saved ?? null) !== JSON.stringify(draft.isNew ? null : a), [saved, a, draft.isNew]);

  // Stable sortable IDs (steps may have empty IDs before first save).
  const ids = useMemo(() => a.steps.map((s, i) => s.id || `new-${i}`), [a.steps]);
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 4 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  );

  useEffect(() => {
    if (a.steps.length === 0) {
      setError("");
      return;
    }
    const t = setTimeout(() => api.validateAssignment(a).then(setError).catch(() => {}), 250);
    return () => clearTimeout(t);
  }, [a]);

  const set = (patch: Partial<KeyAssignment>) => updateDraft((x) => ({ ...x, ...patch }));
  const setSteps = (steps: ActionInstance[]) => set({ steps });
  const onDragEnd = (e: DragEndEvent) => {
    if (!e.over || e.active.id === e.over.id) return;
    setSteps(arrayMove(a.steps, ids.indexOf(String(e.active.id)), ids.indexOf(String(e.over.id))));
  };

  const save = async () => {
    const ok = await call(api.assignKey(profile.id, draft.key, a), `Saved key ${draft.key}`);
    if (ok !== undefined) setDraft(null);
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <span className="flex size-7 items-center justify-center rounded-lg bg-muted font-mono text-sm">{draft.key}</span>
          <h2 className="font-display text-[15px] font-semibold">{draft.isNew ? "New assignment" : "Edit key"}</h2>
          {dirty && <span className="text-[11px] text-muted-foreground">· unsaved</span>}
        </div>
        <div className="flex items-center gap-1">
          {!draft.isNew && (
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="subtle" size="icon-sm" aria-label="More key actions"><MoreHorizontal /></Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent>
                <DropdownMenuSub>
                  <DropdownMenuSubTrigger><Copy />Duplicate to key</DropdownMenuSubTrigger>
                  <DropdownMenuSubContent>
                    {KEY_ORDER.filter((k) => k !== draft.key).map((k) => (
                      <DropdownMenuItem key={k} onSelect={() => call(api.copyKey(profile.id, draft.key, k), `Copied to key ${k}`)}>
                        Key {k} {profile.keys[k] ? `· replaces ${profile.keys[k]!.name}` : ""}
                      </DropdownMenuItem>
                    ))}
                  </DropdownMenuSubContent>
                </DropdownMenuSub>
                <DropdownMenuSeparator />
                <DropdownMenuItem destructive onSelect={async () => {
                  if ((await call(api.clearKey(profile.id, draft.key), `Key ${draft.key} cleared`)) !== undefined) setDraft(null);
                }}>
                  <Trash2 />Remove assignment
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          )}
          <Button variant="subtle" size="icon-sm" aria-label="Close editor" onClick={() => setDraft(null)}><X /></Button>
        </div>
      </div>

      <div className="mt-4 flex items-center gap-3">
        <IconPicker value={a.icon} color={a.color} onChange={(icon) => set({ icon })} />
        <div className="grid flex-1 gap-1.5">
          <Input aria-label="Name" value={a.name} maxLength={64} placeholder="Name shown on the key" onChange={(e) => set({ name: e.target.value })} />
          <div className="flex gap-1">
            {ACCENTS.map((c) => (
              <button key={c} aria-label={`Colour ${c}`} onClick={() => set({ color: c })}
                className={cn("size-5 rounded-full border-2 transition-transform hover:scale-110", a.color === c ? "border-foreground" : "border-transparent")}
                style={{ background: c }} />
            ))}
            <input type="color" aria-label="Custom colour" value={a.color} onChange={(e) => set({ color: e.target.value })}
              className="size-5 cursor-pointer rounded-full border-0 bg-transparent p-0" />
          </div>
        </div>
      </div>

      {needsReview && (
        <div className="mt-3 flex items-start gap-2 rounded-xl border border-warning/40 bg-warning/10 p-3 text-[12px]">
          <AlertTriangle className="mt-0.5 size-4 shrink-0 text-warning" />
          <div className="flex-1">
            <p className="font-medium">Imported command needs your review</p>
            <p className="text-muted-foreground">This key came from an imported file and runs a command or script. Check every step below before approving; it will not run until you do.</p>
          </div>
          <Button size="sm" variant="secondary" onClick={async () => {
            if ((await call(api.approveKey(profile.id, draft.key), "Approved")) !== undefined) {
              updateDraft((x) => ({ ...x, steps: x.steps.map((s) => ({ ...s, needsReview: false })) }));
            }
          }}>
            <ShieldCheck />Approve
          </Button>
        </div>
      )}

      <div className="mt-4 flex items-center justify-between">
        <Label>{a.steps.length > 1 ? `Workflow · ${a.steps.length} steps` : "Action"}</Label>
        {run && (
          <span className="flex items-center gap-1.5 text-xs text-muted-foreground" aria-live="polite">
            <StatusIcon status={run.status === "running" ? "running" : run.status === "completed" ? "completed" : run.status === "partial" ? "failed" : (run.status as never)} />
            {run.status === "running" ? `Running step ${run.current + 1} of ${run.steps.length}` : run.message || run.status}
          </span>
        )}
      </div>

      <div className="mt-2 min-h-0 flex-1 space-y-2 overflow-y-auto pb-2 pr-1">
        {a.steps.length === 0 && (
          <p className="rounded-xl border border-dashed border-border p-6 text-center text-[13px] text-muted-foreground">
            Add an action. Add several to build a workflow that runs in order.
          </p>
        )}
        <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={onDragEnd}>
          <SortableContext items={ids} strategy={verticalListSortingStrategy}>
            {a.steps.map((s, i) => (
              <StepCard
                key={ids[i]}
                sortId={ids[i]}
                step={s}
                index={i}
                status={run?.steps[i]?.status}
                result={run?.steps[i]?.result}
                onChange={(ns) => setSteps(a.steps.map((x, j) => (j === i ? ns : x)))}
                onRemove={() => setSteps(a.steps.filter((_, j) => j !== i))}
                onDuplicate={() => setSteps([...a.steps.slice(0, i + 1), { ...s, id: uid(), config: { ...s.config } }, ...a.steps.slice(i + 1)])}
              />
            ))}
          </SortableContext>
        </DndContext>
        <AddStep
          onAdd={(steps) =>
            updateDraft((x) => {
              const first = x.steps.length === 0;
              const meta = useApp.getState().presets.find((p) => p.steps[0]?.name === steps[0]?.name && p.steps.length === steps.length);
              return {
                ...x,
                steps: [...x.steps, ...steps],
                ...(first && !x.name ? { name: meta?.name ?? steps[0].name, icon: meta?.icon ?? x.icon, color: meta?.color ?? x.color } : {}),
              };
            })
          }
        />
        {a.steps.length > 1 && (
          <div className="grid gap-3 rounded-xl border border-border p-3">
            <div className="flex items-center justify-between gap-3">
              <div>
                <Label htmlFor="coe">Continue if a step fails</Label>
                <p className="text-[11px] text-muted-foreground/80">Off: stop at the first failed step.</p>
              </div>
              <Switch id="coe" checked={a.continueOnError} onCheckedChange={(v) => set({ continueOnError: v })} />
            </div>
            <div className="flex items-center justify-between gap-3">
              <Label htmlFor="tmo">Workflow timeout (seconds, 0 = 10 minutes)</Label>
              <Input id="tmo" type="number" min={0} max={86400} className="w-24" value={a.timeoutSec}
                onChange={(e) => set({ timeoutSec: Math.max(0, Number(e.target.value) || 0) })} />
            </div>
          </div>
        )}
      </div>

      {error && <p className="mb-2 rounded-lg bg-destructive/10 px-3 py-2 text-[12px] text-destructive" role="alert">{error}</p>}
      <div className="flex items-center gap-2 border-t border-border pt-3">
        {running ? (
          <Button variant="destructive" onClick={() => api.cancelRun(runId!)}><Square />Cancel run</Button>
        ) : (
          <Button variant="secondary" disabled={a.steps.length === 0 || Boolean(error)}
            title="Runs the steps now. Keyboard actions go to the focused window, which is NumDeck while you test from here."
            onClick={async () => {
              const id = await call(api.testAssignment(a));
              if (id) setRunId(id);
            }}>
            <Play />Test
          </Button>
        )}
        <div className="flex-1" />
        <Button variant="ghost" onClick={() => setDraft(null)}>Cancel</Button>
        <Button onClick={save} disabled={a.steps.length === 0 || Boolean(error)}>Save</Button>
      </div>
    </div>
  );
}
