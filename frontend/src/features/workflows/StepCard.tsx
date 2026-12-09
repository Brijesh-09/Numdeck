import { useState } from "react";
import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import {
  CheckCircle2, ChevronDown, CircleDashed, Copy, GripVertical, Loader2, MinusCircle, Play, Rocket, ShieldAlert, Trash2, XCircle,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Icon } from "@/lib/icons";
import { cn } from "@/lib/utils";
import { useApp } from "@/stores/app";
import { api } from "@/services/api";
import { ConfigForm } from "@/features/actions/ConfigForm";
import type { ActionInstance, ActionResult, StepStatus } from "@/types";

export function StatusIcon({ status }: { status?: StepStatus }) {
  switch (status) {
    case "running":
      return <Loader2 className="size-4 animate-spin text-primary" aria-label="running" />;
    case "completed":
      return <CheckCircle2 className="size-4 text-success" aria-label="completed" />;
    case "launched":
      return <Rocket className="size-4 text-success" aria-label="launched" />;
    case "failed":
      return <XCircle className="size-4 text-destructive" aria-label="failed" />;
    case "cancelled":
    case "skipped":
      return <MinusCircle className="size-4 text-muted-foreground" aria-label={status} />;
    default:
      return <CircleDashed className="size-4 text-muted-foreground/50" aria-label="pending" />;
  }
}

export function StepCard({
  step, index, sortId, status, result, onChange, onRemove, onDuplicate,
}: {
  step: ActionInstance;
  index: number;
  sortId: string;
  status?: StepStatus;
  result?: ActionResult;
  onChange: (s: ActionInstance) => void;
  onRemove: () => void;
  onDuplicate: () => void;
}) {
  const meta = useApp((s) => s.typeMeta(step.type));
  const [open, setOpen] = useState(false);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<ActionResult | null>(null);
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: sortId });
  // A local step test takes precedence over the last workflow run.
  const shown: ActionResult | null = testing
    ? { status: "running", message: "", durationMs: 0 }
    : testResult ?? (status ? { status, message: result?.message ?? "", output: result?.output, durationMs: 0 } : null);

  return (
    <div
      ref={setNodeRef}
      style={{ transform: CSS.Transform.toString(transform), transition }}
      className={cn("rounded-xl border border-border bg-card", isDragging && "z-10 shadow-xl opacity-90")}
      data-testid={`step-${index}`}
    >
      <div className="flex items-center gap-2 px-2 py-2">
        <button {...attributes} {...listeners} className="cursor-grab rounded p-1 text-muted-foreground hover:bg-muted" aria-label={`Reorder step ${index + 1}`}>
          <GripVertical className="size-4" />
        </button>
        <span className="w-4 text-center font-mono text-xs text-muted-foreground">{index + 1}</span>
        <span className="flex size-7 items-center justify-center rounded-md bg-muted text-muted-foreground">
          <Icon name={meta?.icon ?? "Zap"} className="size-4" />
        </span>
        <button className="min-w-0 flex-1 text-left" onClick={() => setOpen((o) => !o)}>
          <span className="block truncate text-[13px] font-medium">{step.name || meta?.name || step.type}</span>
          <span className="block truncate text-[11px] text-muted-foreground">
            {meta?.name ?? `Unknown action “${step.type}”`}
            {shown?.message ? ` · ${shown.message}` : ""}
          </span>
        </button>
        {meta?.dangerous && (
          <Badge tone="warning" title="Runs a command or script on your PC"><ShieldAlert />Command</Badge>
        )}
        {step.needsReview && <Badge tone="danger">Needs review</Badge>}
        <StatusIcon status={shown?.status} />
        <Button variant="subtle" size="icon-sm" aria-label="Test step" title="Test this step"
          disabled={testing}
          onClick={async () => {
            setTesting(true);
            try {
              setTestResult((await useApp.getState().call(api.testStep(step))) ?? null);
            } finally {
              setTesting(false);
            }
          }}>
          <Play />
        </Button>
        <Button variant="subtle" size="icon-sm" aria-label="Duplicate step" title="Duplicate step" onClick={onDuplicate}><Copy /></Button>
        <Button variant="subtle" size="icon-sm" aria-label="Remove step" title="Remove step" onClick={onRemove}><Trash2 /></Button>
        <Button variant="subtle" size="icon-sm" aria-label={open ? "Collapse" : "Configure"} onClick={() => setOpen((o) => !o)}>
          <ChevronDown className={cn("transition-transform", open && "rotate-180")} />
        </Button>
      </div>
      {open && meta && (
        <div className="grid gap-3 border-t border-border px-3 pb-3 pt-3 animate-in">
          <div className="grid gap-1.5">
            <label className="text-xs font-medium text-muted-foreground" htmlFor={`name-${sortId}`}>Step name</label>
            <Input id={`name-${sortId}`} value={step.name} placeholder={meta.name} onChange={(e) => onChange({ ...step, name: e.target.value })} />
          </div>
          <p className="text-[12px] text-muted-foreground">{meta.description}</p>
          <ConfigForm meta={meta} config={step.config} onChange={(config) => onChange({ ...step, config })} />
          {shown?.output && (
            <pre className="max-h-40 overflow-auto whitespace-pre-wrap rounded-lg bg-muted p-2 font-mono text-[11px] text-muted-foreground">{shown.output}</pre>
          )}
        </div>
      )}
    </div>
  );
}
