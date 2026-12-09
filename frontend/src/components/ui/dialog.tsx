import { Dialog as D } from "radix-ui";
import { X } from "lucide-react";
import { cn } from "@/lib/utils";

export const Dialog = D.Root;
export const DialogTrigger = D.Trigger;
export const DialogClose = D.Close;

export function DialogContent({
  className, children, title, description, hideClose, ...props
}: React.ComponentProps<typeof D.Content> & { title: string; description?: string; hideClose?: boolean }) {
  return (
    <D.Portal>
      <D.Overlay className="fixed inset-0 z-40 bg-black/50 backdrop-blur-[2px] animate-in" />
      <D.Content
        className={cn(
          "fixed left-1/2 top-1/2 z-50 w-[min(520px,calc(100vw-48px))] max-h-[calc(100vh-64px)] -translate-x-1/2 -translate-y-1/2 overflow-auto rounded-2xl border border-border bg-panel p-5 shadow-2xl animate-in focus:outline-none",
          className,
        )}
        {...props}
      >
        <D.Title className="font-display text-base font-semibold">{title}</D.Title>
        {description ? (
          <D.Description className="mt-1 text-[13px] text-muted-foreground">{description}</D.Description>
        ) : (
          <D.Description className="sr-only">{title}</D.Description>
        )}
        <div className="mt-4">{children}</div>
        {!hideClose && (
          <D.Close className="absolute right-3 top-3 rounded-md p-1 text-muted-foreground hover:bg-muted hover:text-foreground" aria-label="Close">
            <X className="size-4" />
          </D.Close>
        )}
      </D.Content>
    </D.Portal>
  );
}
