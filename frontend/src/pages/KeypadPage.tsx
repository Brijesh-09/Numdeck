import { useState } from "react";
import { DndContext, DragOverlay, PointerSensor, useSensor, useSensors, type DragEndEvent, type DragStartEvent } from "@dnd-kit/core";
import { Eye, Hand, Info, Keyboard } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Icon } from "@/lib/icons";
import { api } from "@/services/api";
import { displayChord, isMac, isSupported } from "@/lib/platform";
import { assignmentFromPreset, emptyAssignment, useApp } from "@/stores/app";
import { KeypadGrid } from "@/features/keypad/KeypadGrid";
import { ActionLibrary } from "@/features/actions/ActionLibrary";
import { KeyEditor } from "@/features/workflows/KeyEditor";
import type { Preset } from "@/types";

export function KeypadPage() {
  const profile = useApp((s) => s.activeProfile());
  const state = useApp((s) => s.state)!;
  const draft = useApp((s) => s.draft);
  const selectedKey = useApp((s) => s.selectedKey);
  const { select, setDraft, call } = useApp.getState();
  const [dragging, setDragging] = useState<{ icon: string; name: string; color: string } | null>(null);
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 6 } }));

  if (!profile) return null;

  const openKey = (k: string) => {
    const a = profile.keys[k];
    if (a) setDraft({ key: k, isNew: false, assignment: structuredClone(a) });
    else {
      setDraft(null);
      select(k);
    }
  };

  const pickPreset = (p: Preset) => {
    const key = draft?.key ?? selectedKey;
    if (!key) {
      // No key chosen: put it on the first free key, else ask.
      const free = ["7", "8", "9", "4", "5", "6", "1", "2", "3"].find((k) => !profile.keys[k]);
      if (!free) {
        useApp.getState().call(Promise.reject("Select a key first, or drag the action onto a key."));
        return;
      }
      setDraft({ key: free, isNew: true, assignment: assignmentFromPreset(p) });
      return;
    }
    setDraft({ key, isNew: !profile.keys[key], assignment: assignmentFromPreset(p) });
  };

  const onDragStart = (e: DragStartEvent) => {
    const d = e.active.data.current as { kind: string; preset?: Preset; key?: string };
    if (d.kind === "preset" && d.preset) setDragging({ icon: d.preset.icon, name: d.preset.name, color: d.preset.color });
    if (d.kind === "key" && d.key) {
      const a = profile.keys[d.key]!;
      setDragging({ icon: a.icon, name: a.name, color: a.color });
    }
  };

  const onDragEnd = async (e: DragEndEvent) => {
    setDragging(null);
    const target = (e.over?.data.current as { key?: string } | undefined)?.key;
    const d = e.active.data.current as { kind: string; preset?: Preset; key?: string };
    if (!target) return;
    if (d.kind === "key" && d.key && d.key !== target) {
      await call(api.swapKeys(profile.id, d.key, target));
      setDraft(null);
    }
    if (d.kind === "preset" && d.preset) {
      const a = assignmentFromPreset(d.preset);
      if (d.preset.needsSetup) {
        setDraft({ key: target, isNew: !profile.keys[target], assignment: a });
      } else {
        await call(api.assignKey(profile.id, target, a), `${d.preset.name} → key ${target}`);
      }
    }
  };

  const editingNew = !draft && selectedKey && !profile.keys[selectedKey];

  return (
    <DndContext sensors={sensors} onDragStart={onDragStart} onDragEnd={onDragEnd} onDragCancel={() => setDragging(null)}>
      <div className="grid h-full min-h-0 grid-cols-[minmax(0,1fr)_420px]">
        <section className="flex min-h-0 flex-col overflow-y-auto px-10 py-8">
          <div className="mx-auto w-full max-w-[440px]">
            <div className="mb-5 flex items-end justify-between">
              <div>
                <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">Profile</p>
                <h1 className="font-display text-2xl font-semibold tracking-tight">{profile.name}</h1>
              </div>
              <Button variant="secondary" size="sm" onClick={() => api.toggleOverlay()} disabled={!isSupported(state.platform) || !state.config.settings.overlay.enabled}>
                <Eye />Open deck
              </Button>
            </div>
            <KeypadGrid profile={profile} onSelect={openKey} />
            <div className="mt-6 grid gap-2 text-[12px] text-muted-foreground">
              <p className="flex items-center gap-2"><Keyboard className="size-3.5" />
                {state.config.settings.keyboard.activationMode === "numlock"
                  ? (isMac(state.platform)
                    ? "Shortcuts work while NumDeck is on. Press the keypad's Clear key to pause and type numbers."
                    : "Shortcuts work while Num Lock is on. Turn Num Lock off to type numbers.")
                  : `Shortcuts work while shortcut mode is on (${displayChord(state.config.settings.keyboard.toggleHotkey, state.platform) || "toggle in the sidebar"}).`}
              </p>
              <p className="flex items-center gap-2"><Hand className="size-3.5" />Drag a key onto another to swap. Drag actions from the library onto a key.</p>
              <p className="flex items-center gap-2"><Info className="size-3.5" />Unassigned keys keep their normal keypad behaviour.</p>
            </div>
          </div>
        </section>
        <aside className="flex min-h-0 flex-col border-l border-border bg-panel px-5 py-5">
          {draft ? (
            <KeyEditor key={draft.key + (draft.isNew ? "n" : "e")} />
          ) : (
            <>
              <div className="mb-3">
                <h2 className="font-display text-[15px] font-semibold">
                  {editingNew ? `Choose an action for key ${selectedKey}` : "Action library"}
                </h2>
                <p className="text-xs text-muted-foreground">
                  {editingNew ? "Pick a preset, or add blank actions after picking one." : "Click to assign to the selected key, or drag onto any key."}
                </p>
              </div>
              {editingNew && (
                <Button variant="secondary" size="sm" className="mb-3 self-start"
                  onClick={() => setDraft({ key: selectedKey!, isNew: true, assignment: emptyAssignment() })}>
                  Start from scratch
                </Button>
              )}
              <ActionLibrary onPick={pickPreset} />
            </>
          )}
        </aside>
      </div>
      <DragOverlay dropAnimation={null}>
        {dragging && (
          <div className="flex items-center gap-2 rounded-xl border border-border bg-panel px-3 py-2 shadow-2xl">
            <Icon name={dragging.icon} className="size-4" style={{ color: dragging.color }} />
            <span className="text-[13px] font-medium">{dragging.name}</span>
          </div>
        )}
      </DragOverlay>
    </DndContext>
  );
}
