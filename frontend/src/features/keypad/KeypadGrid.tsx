import { KEY_ORDER } from "@/lib/utils";
import { useApp } from "@/stores/app";
import { KeyTile } from "./KeyTile";
import type { Profile } from "@/types";

export function KeypadGrid({ profile, onSelect }: { profile: Profile; onSelect: (key: string) => void }) {
  const selectedKey = useApp((s) => s.selectedKey);
  const flash = useApp((s) => s.flash);
  const running = useApp((s) => s.state?.running ?? {});
  const active = useApp((s) => s.state?.shortcutActive ?? false);

  return (
    <div className="mx-auto grid w-full max-w-[440px] grid-cols-3 gap-3" role="grid" aria-label="Numeric keypad">
      {KEY_ORDER.map((k) => (
        <KeyTile
          key={k}
          keyName={k}
          assignment={profile.keys[k]}
          selected={selectedKey === k}
          running={Boolean(running[`key:${profile.id}:${k}`])}
          flash={flash[k]}
          dimmed={!active && Boolean(profile.keys[k])}
          onSelect={() => onSelect(k)}
        />
      ))}
    </div>
  );
}
