import { useDraggable, useDroppable } from "@dnd-kit/core";
import { Loader2, Plus, ShieldAlert, Workflow } from "lucide-react";
import { Icon } from "@/lib/icons";
import { cn } from "@/lib/utils";
import type { KeyAssignment } from "@/types";

export interface KeyTileProps {
  keyName: string;
  assignment?: KeyAssignment;
  selected: boolean;
  running: boolean;
  flash?: { at: number; ok: boolean };
  dimmed?: boolean;
  onSelect: () => void;
}

export function KeyTile({ keyName, assignment, selected, running, flash, dimmed, onSelect }: KeyTileProps) {
  const drag = useDraggable({ id: `key:${keyName}`, disabled: !assignment, data: { kind: "key", key: keyName } });
  const drop = useDroppable({ id: `drop:${keyName}`, data: { key: keyName } });
  const color = assignment?.color || "#8b5cf6";
  const steps = assignment?.steps.length ?? 0;
  const review = assignment?.steps.some((s) => s.needsReview);

  return (
    <button
      ref={(el) => {
        drag.setNodeRef(el);
        drop.setNodeRef(el);
      }}
      {...drag.listeners}
      {...drag.attributes}
      onClick={onSelect}
      aria-label={`Key ${keyName}${assignment ? `: ${assignment.name}` : ", unassigned"}`}
      aria-pressed={selected}
      data-testid={`key-${keyName}`}
      className={cn(
        "group relative flex aspect-square w-full flex-col items-center justify-center gap-2 rounded-2xl border text-center transition-all duration-150",
        assignment
          ? "border-border bg-key hover:-translate-y-px hover:border-[color-mix(in_srgb,var(--accent)_45%,var(--border))]"
          : "border-dashed border-border bg-transparent text-muted-foreground hover:border-muted-foreground/50 hover:bg-muted/40",
        selected && "outline-2 outline-solid outline-offset-2 outline-ring",
        drop.isOver && "outline-2 outline-solid outline-offset-2 outline-primary scale-[1.02]",
        drag.isDragging && "opacity-40",
        dimmed && "opacity-60",
      )}
      style={{ "--accent": color, boxShadow: assignment ? "var(--key-shadow)" : undefined } as React.CSSProperties}
    >
      {flash && (
        <span
          key={flash.at}
          className="pointer-events-none absolute inset-0 rounded-2xl animate-flash"
          style={{ "--flash": flash.ok ? color : "var(--destructive)" } as React.CSSProperties}
        />
      )}
      <span className="absolute left-3 top-2.5 font-mono text-xs text-muted-foreground">{keyName}</span>
      {assignment && steps > 1 && (
        <span className="absolute right-2.5 top-2 inline-flex items-center gap-1 rounded-full bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground">
          <Workflow className="size-3" />
          {steps}
        </span>
      )}
      {review && (
        <span className="absolute bottom-2 right-2.5 text-warning" title="Imported command needs review">
          <ShieldAlert className="size-4" />
        </span>
      )}
      {running && <Loader2 className="absolute right-2.5 top-2.5 size-3.5 animate-spin text-primary" />}

      {assignment ? (
        <>
          <span
            className="flex size-12 items-center justify-center rounded-xl"
            style={{ background: `color-mix(in srgb, ${color} 16%, transparent)`, color }}
          >
            <Icon name={assignment.icon} className="size-6" />
          </span>
          <span className="line-clamp-2 max-w-[88%] text-[13px] font-medium leading-tight">{assignment.name}</span>
        </>
      ) : (
        <>
          <Plus className="size-5 opacity-60" />
          <span className="text-xs">Assign</span>
        </>
      )}
    </button>
  );
}
