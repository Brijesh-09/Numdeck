import { create } from "zustand";
import { toast } from "sonner";
import { api, events } from "@/services/api";
import { errorMessage } from "@/lib/utils";
import type { ActionMeta, AppState, KeyAssignment, Preset, Profile, RunEvent, Template } from "@/types";

export type Page = "keypad" | "profiles" | "settings";

/** Editor draft: the key being edited and its unsaved assignment. */
export interface Draft {
  key: string;
  assignment: KeyAssignment;
  isNew: boolean;
}

interface Store {
  ready: boolean;
  state: AppState | null;
  types: ActionMeta[];
  presets: Preset[];
  templates: Template[];
  page: Page;
  selectedKey: string | null;
  draft: Draft | null;
  runs: Record<string, RunEvent>;
  /** Last run event per source, e.g. "key:<profile>:<n>" or "test:draft". */
  lastBySource: Record<string, RunEvent>;
  flash: Record<string, { at: number; ok: boolean }>;

  init: () => Promise<() => void>;
  setPage: (p: Page) => void;
  select: (key: string | null) => void;
  setDraft: (d: Draft | null) => void;
  updateDraft: (fn: (a: KeyAssignment) => KeyAssignment) => void;
  activeProfile: () => Profile | undefined;
  typeMeta: (t: string) => ActionMeta | undefined;
  /** Runs a backend call, toasting errors. Returns undefined on failure. */
  call: <T>(p: Promise<T>, success?: string) => Promise<T | undefined>;
}

export function emptyAssignment(): KeyAssignment {
  return { name: "", icon: "Zap", color: "#8b5cf6", steps: [], continueOnError: false, timeoutSec: 0 };
}

export const useApp = create<Store>((set, get) => ({
  ready: false,
  state: null,
  types: [],
  presets: [],
  templates: [],
  page: "keypad",
  selectedKey: null,
  draft: null,
  runs: {},
  lastBySource: {},
  flash: {},

  init: async () => {
    const [state, types, presets, templates] = await Promise.all([
      api.getState(), api.actionTypes(), api.presets(), api.templates(),
    ]);
    set({ state, types, presets, templates, ready: true });
    const offs = [
      events.onState((s) => set({ state: s })),
      events.onRun((e) => {
        set((st) => {
          const runs = { ...st.runs };
          if (e.runId) runs[e.runId] = e;
          // keep the map small
          const ids = Object.keys(runs);
          if (ids.length > 30) delete runs[ids[0]];
          const flash = { ...st.flash };
          if (e.kind === "finished" && e.key && e.source.startsWith("key:")) {
            flash[e.key] = { at: Date.now(), ok: e.status === "completed" };
          }
          return { runs, lastBySource: { ...st.lastBySource, [e.source]: e }, flash };
        });
        if (e.kind === "rejected") toast.message(`${e.name || "Action"} is already running`);
        if (e.kind === "finished" && e.source.startsWith("key:")) {
          if (e.status === "failed") toast.error(`${e.name} failed`, { description: e.message });
          else if (e.status === "partial") toast.warning(`${e.name}: some steps failed`);
        }
      }),
      events.onKey((k) => set((st) => ({ flash: { ...st.flash, [k.key]: { at: Date.now(), ok: true } } }))),
      events.onNavigate((p) => set({ page: p as Page })),
    ];
    return () => offs.forEach((off) => off());
  },

  setPage: (page) => set({ page }),
  select: (key) => set({ selectedKey: key }),
  setDraft: (draft) => set({ draft, selectedKey: draft?.key ?? get().selectedKey }),
  updateDraft: (fn) => {
    const d = get().draft;
    if (d) set({ draft: { ...d, assignment: fn(d.assignment) } });
  },
  activeProfile: () => {
    const c = get().state?.config;
    return c?.profiles.find((p) => p.id === c.activeProfileId) ?? c?.profiles[0];
  },
  typeMeta: (t) => get().types.find((m) => m.type === t),
  call: async (p, success) => {
    try {
      const r = await p;
      if (success) toast.success(success);
      return r;
    } catch (e) {
      toast.error(errorMessage(e));
      return undefined;
    }
  },
}));

/** Builds a key assignment from a library preset (with fresh step IDs). */
export function assignmentFromPreset(p: Preset): KeyAssignment {
  return {
    name: p.name,
    icon: p.icon,
    color: p.color,
    continueOnError: false,
    timeoutSec: 0,
    steps: p.steps.map((s) => ({ ...s, id: "", config: { ...s.config } })),
  };
}
