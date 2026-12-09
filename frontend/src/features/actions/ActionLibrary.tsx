import { useMemo, useState } from "react";
import { useDraggable } from "@dnd-kit/core";
import { Search, ShieldAlert, Wrench } from "lucide-react";
import { Input } from "@/components/ui/input";
import { Icon } from "@/lib/icons";
import { cn } from "@/lib/utils";
import { useApp } from "@/stores/app";
import type { Preset } from "@/types";

export const CATEGORIES = ["All", "Productivity", "AI", "System", "Media", "Developer", "Custom"];

export function filterPresets(presets: Preset[], query: string, category: string): Preset[] {
  const q = query.trim().toLowerCase();
  return presets.filter(
    (p) =>
      (category === "All" || p.category === category) &&
      (!q || p.name.toLowerCase().includes(q) || p.description.toLowerCase().includes(q) || p.category.toLowerCase().includes(q)),
  );
}

function PresetRow({ preset, onPick, draggable }: { preset: Preset; onPick: (p: Preset) => void; draggable: boolean }) {
  const types = useApp((s) => s.types);
  const dangerous = preset.steps.some((s) => types.find((t) => t.type === s.type)?.dangerous);
  const { setNodeRef, listeners, attributes, isDragging } = useDraggable({
    id: `preset:${preset.id}`,
    data: { kind: "preset", preset },
    disabled: !draggable,
  });
  return (
    <button
      ref={setNodeRef}
      {...listeners}
      {...attributes}
      onClick={() => onPick(preset)}
      className={cn(
        "flex w-full items-center gap-3 rounded-xl px-2 py-2 text-left transition-colors hover:bg-muted",
        isDragging && "opacity-40",
      )}
      data-testid={`preset-${preset.id}`}
    >
      <span
        className="flex size-9 shrink-0 items-center justify-center rounded-lg"
        style={{ background: `color-mix(in srgb, ${preset.color} 15%, transparent)`, color: preset.color }}
      >
        <Icon name={preset.icon} className="size-[18px]" />
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex items-center gap-1.5 text-[13px] font-medium">
          {preset.name}
          {preset.steps.length > 1 && <span className="text-[10px] text-muted-foreground">· {preset.steps.length} steps</span>}
          {preset.needsSetup && <Wrench className="size-3 text-muted-foreground" aria-label="needs setup" />}
          {dangerous && <ShieldAlert className="size-3 text-warning" aria-label="runs commands" />}
        </span>
        <span className="block truncate text-xs text-muted-foreground">{preset.description}</span>
      </span>
    </button>
  );
}

export function ActionLibrary({
  onPick, draggable = true, compact = false,
}: { onPick: (p: Preset) => void; draggable?: boolean; compact?: boolean }) {
  const presets = useApp((s) => s.presets);
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("All");
  const list = useMemo(() => filterPresets(presets, query, category), [presets, query, category]);

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="relative">
        <Search className="pointer-events-none absolute left-2.5 top-2 size-4 text-muted-foreground" />
        <Input
          autoFocus={compact}
          placeholder="Search actions…"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          className="pl-8"
          aria-label="Search actions"
        />
      </div>
      <div className="mt-2 flex flex-wrap gap-1">
        {CATEGORIES.map((c) => (
          <button
            key={c}
            onClick={() => setCategory(c)}
            className={cn(
              "rounded-full px-2.5 py-1 text-xs transition-colors",
              category === c ? "bg-primary/15 text-primary" : "text-muted-foreground hover:bg-muted hover:text-foreground",
            )}
          >
            {c}
          </button>
        ))}
      </div>
      <div className={cn("mt-2 min-h-0 flex-1 overflow-y-auto pr-1", compact && "max-h-80")}>
        {list.length === 0 && <p className="px-2 py-6 text-center text-xs text-muted-foreground">No actions match “{query}”.</p>}
        {list.map((p) => (
          <PresetRow key={p.id} preset={p} onPick={onPick} draggable={draggable} />
        ))}
      </div>
    </div>
  );
}
