import { useEffect } from "react";
import { AlertTriangle, X } from "lucide-react";
import { Toaster } from "sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { Sidebar } from "@/components/Sidebar";
import { useTheme } from "@/hooks/useTheme";
import { api } from "@/services/api";
import { useApp } from "@/stores/app";
import { KeypadPage } from "@/pages/KeypadPage";
import { ProfilesPage } from "@/features/profiles/ProfilesPage";
import { SettingsPage } from "@/features/settings/SettingsPage";
import { isSupported } from "@/lib/platform";
import { Onboarding } from "@/features/onboarding/Onboarding";

function Banner({ tone, children, onClose }: { tone: "warning" | "danger"; children: React.ReactNode; onClose?: () => void }) {
  return (
    <div className={tone === "danger" ? "flex items-center gap-2 border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-[12px]" : "flex items-center gap-2 border-b border-warning/30 bg-warning/10 px-4 py-2 text-[12px]"} role="alert">
      <AlertTriangle className={tone === "danger" ? "size-4 text-destructive" : "size-4 text-warning"} />
      <span className="flex-1">{children}</span>
      {onClose && <button onClick={onClose} aria-label="Dismiss" className="rounded p-0.5 hover:bg-muted"><X className="size-3.5" /></button>}
    </div>
  );
}

export default function App() {
  const ready = useApp((s) => s.ready);
  const state = useApp((s) => s.state);
  const page = useApp((s) => s.page);
  useTheme(state?.config.settings.theme);

  useEffect(() => {
    let off: (() => void) | undefined;
    useApp.getState().init().then((o) => (off = o)).catch((e) => console.error("init failed", e));
    return () => off?.();
  }, []);

  // Escape closes the key editor.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !document.querySelector("[role=dialog]")) useApp.getState().setDraft(null);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  if (!ready || !state) {
    return <div className="flex h-full items-center justify-center text-[13px] text-muted-foreground">Starting NumDeck…</div>;
  }

  const dark = document.documentElement.classList.contains("dark");
  return (
    <TooltipProvider>
      <div className="flex h-full">
        <Sidebar />
        <main className="flex min-w-0 flex-1 flex-col">
          {!isSupported(state.platform) && (
            <Banner tone="warning">
              Development preview on {state.platform}: keyboard interception, tray, overlay and system actions work on Windows and macOS.
            </Banner>
          )}
          {state.needsPermission && (
            <Banner tone="warning">
              <span>
                Allow NumDeck under <b>System Settings → Privacy &amp; Security → Accessibility</b> (called “Device Control and Data Access” on newer macOS) so the keypad and keyboard actions work.
                Hotkeys, the menu bar and opening apps already work.
              </span>
              <button className="ml-3 shrink-0 rounded-md bg-foreground/10 px-2 py-0.5 font-medium hover:bg-foreground/15" onClick={() => api.requestAccessibility()}>
                Open System Settings
              </button>
            </Banner>
          )}
          {isSupported(state.platform) && state.nativeError && <Banner tone="danger">{state.nativeError}</Banner>}
          {state.loadWarning && <Banner tone="warning" onClose={() => api.dismissWarning()}>{state.loadWarning}</Banner>}
          <div className="min-h-0 flex-1">
            {page === "keypad" && <KeypadPage />}
            {page === "profiles" && <ProfilesPage />}
            {page === "settings" && <SettingsPage />}
          </div>
        </main>
      </div>
      {!state.config.onboarded && <Onboarding />}
      <Toaster theme={dark ? "dark" : "light"} position="bottom-right" toastOptions={{ className: "!rounded-xl !text-[13px]" }} />
    </TooltipProvider>
  );
}
