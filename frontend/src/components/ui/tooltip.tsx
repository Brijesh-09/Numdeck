import { Tooltip as T } from "radix-ui";

export const TooltipProvider = T.Provider;

export function Tooltip({ content, children, side = "top" }: { content: React.ReactNode; children: React.ReactNode; side?: "top" | "bottom" | "left" | "right" }) {
  return (
    <T.Root delayDuration={350}>
      <T.Trigger asChild>{children}</T.Trigger>
      <T.Portal>
        <T.Content side={side} sideOffset={6}
          className="z-50 max-w-64 rounded-md border border-border bg-panel px-2 py-1 text-xs text-foreground shadow-lg animate-in">
          {content}
        </T.Content>
      </T.Portal>
    </T.Root>
  );
}
