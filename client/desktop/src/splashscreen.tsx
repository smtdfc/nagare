import { StrictMode, useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";
import Logo from "@/components/logo";
import "./styles.css";
document.addEventListener("contextmenu", (event) => {
  event.preventDefault();
});

type CoreStatus =
  | { state: "checking" }
  | { state: "starting" }
  | { state: "waiting" }
  | { state: "ready" }
  | { state: "error"; message: string };

const STATUS_LABELS: Record<Exclude<CoreStatus["state"], "error">, string> = {
  checking: "Checking...",
  starting: "Starting...",
  waiting: "Waiting...",
  ready: "Ready",
};

function SplashScreen() {
  const [status, setStatus] = useState<CoreStatus>({ state: "checking" });

  useEffect(() => {
    let active = true;

    invoke<CoreStatus>("get_preload_status")
      .then((initial) => {
        if (active) {
          setStatus(initial);
        }
      })
      .catch(() => {});

    const unlistenPromise = listen<CoreStatus>("spawn-core-status", (event) => {
      if (active) {
        setStatus(event.payload);
      }
    });

    return () => {
      active = false;
      unlistenPromise.then((unlisten) => unlisten());
    };
  }, []);

  const handleRetry = () => {
    setStatus({ state: "starting" });
    void invoke("retry_preload");
  };

  const handleQuit = () => {
    void invoke("quit_app");
  };

  const isError = status.state === "error";

  return (
    <div
      data-tauri-drag-region
      className="flex h-screen w-screen flex-col justify-between border border-border bg-background p-5 select-none"
    >
      <div data-tauri-drag-region className="flex items-center justify-between">
        <div className="pointer-events-none">
          <Logo />
        </div>
        <span className="pointer-events-none text-[11px] font-medium tracking-wider text-muted-foreground uppercase">
          Desktop
        </span>
      </div>

      {isError ? (
        <div className="flex flex-col gap-3">
          <div className="flex items-start gap-2.5">
            <svg
              className="mt-0.5 h-4 w-4 shrink-0 text-destructive"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <circle cx="12" cy="12" r="10" />
              <line x1="12" y1="8" x2="12" y2="12" />
              <line x1="12" y1="16" x2="12.01" y2="16" />
            </svg>
            <div className="min-w-0">
              <p className="text-sm font-medium text-foreground">
                Unable to start Nagare
              </p>
              <p
                className="mt-0.5 line-clamp-2 text-xs text-muted-foreground"
                title={status.message}
              >
                {status.message}
              </p>
            </div>
          </div>
          <div className="flex items-center justify-end gap-2">
            <button
              type="button"
              onClick={handleQuit}
              className="inline-flex h-7 items-center rounded-md border border-border bg-transparent px-3 text-xs font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground"
            >
              Quit
            </button>
            <button
              type="button"
              onClick={handleRetry}
              className="inline-flex h-7 items-center rounded-md bg-primary px-3 text-xs font-medium text-primary-foreground transition-colors hover:bg-primary/90"
            >
              Retry
            </button>
          </div>
        </div>
      ) : (
        <div data-tauri-drag-region className="flex flex-col gap-3">
          <div className="pointer-events-none flex items-center gap-3">
            <span className="inline-flex h-4 w-4 shrink-0 animate-spin rounded-full border-2 border-emerald-500/25 border-t-emerald-500" />
            <div className="min-w-0">
              <p className="text-sm font-medium text-foreground">
                {STATUS_LABELS[status.state]}
              </p>
              <p className="text-xs text-muted-foreground">
                Initializing local Nagare Core service...
              </p>
            </div>
          </div>
          <div className="h-1 w-full overflow-hidden rounded-full bg-muted">
            <div className="h-full w-1/2 animate-pulse rounded-full bg-linear-to-r from-[#16A34A] to-[#07C983]" />
          </div>
        </div>
      )}
    </div>
  );
}

createRoot(document.getElementById("root") as HTMLElement).render(
  <StrictMode>
    <SplashScreen />
  </StrictMode>,
);
