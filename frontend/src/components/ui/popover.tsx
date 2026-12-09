import { Popover as P } from "radix-ui";
import { cn } from "@/lib/utils";

export const Popover = P.Root;
export const PopoverTrigger = P.Trigger;
export const PopoverClose = P.Close;

export function PopoverContent({ className, ...props }: React.ComponentProps<typeof P.Content>) {
  return (
    <P.Portal>
      <P.Content sideOffset={6} align="start"
        className={cn("z-50 rounded-xl border border-border bg-panel p-2 shadow-2xl animate-in focus:outline-none", className)}
        {...props} />
    </P.Portal>
  );
}
