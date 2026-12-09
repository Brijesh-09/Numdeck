import { useState } from "react";
import { Check, Copy, Download, Keyboard, MoreHorizontal, Pencil, Plus, Trash2, Upload } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent } from "@/components/ui/dialog";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Input, Label } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import { Icon } from "@/lib/icons";
import { KEY_ORDER, cn } from "@/lib/utils";
import { api } from "@/services/api";
import { useApp } from "@/stores/app";
import { HotkeyInput } from "@/features/actions/HotkeyInput";
import { displayChord, isMac, words } from "@/lib/platform";
import type { Profile } from "@/types";

function MiniGrid({ profile }: { profile: Profile }) {
  return (
    <div className="grid w-[108px] grid-cols-3 gap-1">
      {KEY_ORDER.map((k) => {
        const a = profile.keys[k];
        return (
          <span key={k} className={cn("flex aspect-square items-center justify-center rounded-md", a ? "bg-muted" : "border border-dashed border-border")}
            style={a ? { color: a.color } : undefined} title={a ? `${k}: ${a.name}` : `${k}: unassigned`}>
            {a && <Icon name={a.icon} className="size-3.5" />}
          </span>
        );
      })}
    </div>
  );
}

type DialogState =
  | { kind: "new" }
  | { kind: "rename"; profile: Profile }
  | { kind: "hotkey"; profile: Profile }
  | { kind: "delete"; profile: Profile }
  | null;

export function ProfilesPage() {
  const config = useApp((s) => s.state!.config);
  const hotkeyErrors = useApp((s) => s.state!.hotkeyErrors);
  const platform = useApp((s) => s.state!.platform);
  const templates = useApp((s) => s.templates);
  const call = useApp((s) => s.call);
  const [dialog, setDialog] = useState<DialogState>(null);
  const [name, setName] = useState("");
  const [template, setTemplate] = useState("");
  const [hotkey, setHotkey] = useState("");

  const doImport = async () => {
    const r = await call(api.importProfiles());
    if (!r || (!r.imported?.length && !r.errors?.length)) return;
    if (r.imported?.length) toast.success(`Imported ${r.imported.join(", ")}`, {
      description: r.needsReview ? `${r.needsReview} command/script step(s) are disabled until you review and approve them.` : undefined,
    });
    if (r.errors?.length) toast.warning("Some profiles were skipped", { description: r.errors.join("\n") });
  };

  return (
    <div className="h-full overflow-y-auto px-10 py-8">
      <div className="mx-auto max-w-4xl">
        <div className="mb-6 flex items-end justify-between">
          <div>
            <h1 className="font-display text-2xl font-semibold tracking-tight">Profiles</h1>
            <p className="text-[13px] text-muted-foreground">Each profile has its own nine keys. Switch instantly from here, the sidebar, the {words(platform).tray} or a shortcut.</p>
          </div>
          <div className="flex gap-2">
            <Button variant="secondary" onClick={doImport}><Upload />Import</Button>
            <Button variant="secondary" onClick={async () => {
              const p = await call(api.exportProfiles([]));
              if (p) toast.success("Exported all profiles", { description: p });
            }}><Download />Export all</Button>
            <Button onClick={() => { setName(""); setTemplate(""); setDialog({ kind: "new" }); }}><Plus />New profile</Button>
          </div>
        </div>

        <div className="grid grid-cols-[repeat(auto-fill,minmax(260px,1fr))] gap-3">
          {config.profiles.map((p) => {
            const active = p.id === config.activeProfileId;
            const count = Object.values(p.keys).filter(Boolean).length;
            const err = hotkeyErrors[`profile:${p.id}`];
            return (
              <div key={p.id} className={cn("flex gap-4 rounded-2xl border bg-card p-4 transition-colors", active ? "border-primary/60" : "border-border")} data-testid="profile-card">
                <MiniGrid profile={p} />
                <div className="flex min-w-0 flex-1 flex-col">
                  <div className="flex items-start justify-between gap-2">
                    <div className="min-w-0">
                      <p className="truncate text-[14px] font-semibold">{p.name}</p>
                      <p className="text-xs text-muted-foreground">{count} of 9 keys</p>
                    </div>
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="subtle" size="icon-sm" aria-label={`Actions for ${p.name}`}><MoreHorizontal /></Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent>
                        <DropdownMenuItem onSelect={() => { setName(p.name); setDialog({ kind: "rename", profile: p }); }}><Pencil />Rename</DropdownMenuItem>
                        <DropdownMenuItem onSelect={() => call(api.duplicateProfile(p.id), "Profile duplicated")}><Copy />Duplicate</DropdownMenuItem>
                        <DropdownMenuItem onSelect={() => { setHotkey(p.hotkey); setDialog({ kind: "hotkey", profile: p }); }}><Keyboard />Set shortcut…</DropdownMenuItem>
                        <DropdownMenuItem onSelect={async () => {
                          const path = await call(api.exportProfiles([p.id]));
                          if (path) toast.success(`Exported ${p.name}`, { description: path });
                        }}><Download />Export</DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem destructive disabled={config.profiles.length <= 1} onSelect={() => setDialog({ kind: "delete", profile: p })}><Trash2 />Delete</DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </div>
                  <div className="mt-auto flex items-center gap-2 pt-3">
                    {active ? (
                      <Badge tone="primary"><Check />Active</Badge>
                    ) : (
                      <Button size="sm" variant="secondary" onClick={() => call(api.setActiveProfile(p.id))}>Activate</Button>
                    )}
                    {p.hotkey && <span className={cn("font-mono text-[11px]", err ? "text-destructive" : "text-muted-foreground")} title={err}>{displayChord(p.hotkey, platform)}</span>}
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </div>

      <Dialog open={dialog?.kind === "new"} onOpenChange={(o) => !o && setDialog(null)}>
        <DialogContent title="New profile" description="Start empty or from a template.">
          <div className="grid gap-3">
            <div className="grid gap-1.5">
              <Label htmlFor="np-name">Name</Label>
              <Input id="np-name" autoFocus value={name} onChange={(e) => setName(e.target.value)} placeholder={templates.find((t) => t.id === template)?.name ?? "My profile"} />
            </div>
            <div className="grid gap-1.5">
              <Label>Template</Label>
              <Select value={template || "none"} onValueChange={(v) => setTemplate(v === "none" ? "" : v)}
                options={[{ value: "none", label: "Empty profile" }, ...templates.map((t) => ({ value: t.id, label: `${t.name} — ${t.description}` }))]} />
            </div>
            <div className="mt-2 flex justify-end gap-2">
              <Button variant="ghost" onClick={() => setDialog(null)}>Cancel</Button>
              <Button disabled={!template && !name.trim()} onClick={async () => {
                const id = await call(api.createProfile(name, template), "Profile created");
                if (id) setDialog(null);
              }}>Create</Button>
            </div>
          </div>
        </DialogContent>
      </Dialog>

      <Dialog open={dialog?.kind === "rename"} onOpenChange={(o) => !o && setDialog(null)}>
        <DialogContent title="Rename profile">
          <form className="grid gap-3" onSubmit={async (e) => {
            e.preventDefault();
            if (dialog?.kind !== "rename") return;
            if ((await call(api.renameProfile(dialog.profile.id, name))) !== undefined) setDialog(null);
          }}>
            <Input autoFocus value={name} maxLength={64} onChange={(e) => setName(e.target.value)} aria-label="Profile name" />
            <div className="flex justify-end gap-2">
              <Button type="button" variant="ghost" onClick={() => setDialog(null)}>Cancel</Button>
              <Button type="submit" disabled={!name.trim()}>Rename</Button>
            </div>
          </form>
        </DialogContent>
      </Dialog>

      <Dialog open={dialog?.kind === "hotkey"} onOpenChange={(o) => !o && setDialog(null)}>
        <DialogContent title="Profile shortcut" description="A global shortcut that switches to this profile from anywhere.">
          <div className="grid gap-3">
            <HotkeyInput value={hotkey} onChange={setHotkey} placeholder={isMac(platform) ? "e.g. Cmd+Option+1" : "e.g. Ctrl+Alt+1"} />
            <div className="flex justify-end gap-2">
              <Button variant="ghost" onClick={() => setDialog(null)}>Cancel</Button>
              {dialog?.kind === "hotkey" && dialog.profile.hotkey && (
                <Button variant="secondary" onClick={async () => {
                  if ((await call(api.setProfileHotkey(dialog.profile.id, ""))) !== undefined) setDialog(null);
                }}>Clear</Button>
              )}
              <Button disabled={!hotkey.trim()} onClick={async () => {
                if (dialog?.kind !== "hotkey") return;
                if ((await call(api.setProfileHotkey(dialog.profile.id, hotkey), "Shortcut saved")) !== undefined) setDialog(null);
              }}>Save</Button>
            </div>
          </div>
        </DialogContent>
      </Dialog>

      <Dialog open={dialog?.kind === "delete"} onOpenChange={(o) => !o && setDialog(null)}>
        <DialogContent title="Delete profile?" description={dialog?.kind === "delete" ? `“${dialog.profile.name}” and its key assignments will be removed. Export it first if you may want it back.` : ""}>
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={() => setDialog(null)}>Cancel</Button>
            <Button variant="destructive" onClick={async () => {
              if (dialog?.kind !== "delete") return;
              if ((await call(api.deleteProfile(dialog.profile.id), "Profile deleted")) !== undefined) setDialog(null);
            }}>Delete</Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
