import { useEffect, useState } from "react";
import { Slider as S } from "radix-ui";
import { cn } from "@/lib/utils";

type Props = React.ComponentProps<typeof S.Root> & {
  ariaLabel?: string;
  /** Called while dragging, with the value the thumb shows. */
  onDraft?: (value: number[]) => void;
};

/**
 * A slider that follows the pointer while dragging even when `value` only
 * changes on commit: it keeps a local draft that is reset whenever `value`
 * changes from outside.
 */
export function Slider({ className, ariaLabel, value, onValueChange, onValueCommit, onDraft, ...props }: Props) {
  const [draft, setDraft] = useState(value);
  const key = value?.join(",");
  useEffect(() => setDraft(value), [key]); // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <S.Root
      className={cn("relative flex h-5 w-full touch-none select-none items-center", className)}
      value={draft}
      onValueChange={(v) => {
        setDraft(v);
        onDraft?.(v);
        onValueChange?.(v);
      }}
      onValueCommit={(v) => {
        setDraft(v);
        onValueCommit?.(v);
      }}
      {...props}
    >
      <S.Track className="relative h-1.5 grow overflow-hidden rounded-full bg-input">
        <S.Range className="absolute h-full bg-primary" />
      </S.Track>
      <S.Thumb className="block size-4 rounded-full border-2 border-primary bg-white shadow focus:outline-none focus:ring-2 focus:ring-ring/50" aria-label={ariaLabel ?? "value"} />
    </S.Root>
  );
}
