import { getAuthToken } from "@/lib/auth";
import { post } from "@/lib/axios";
import { Navigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

export function RequireAuth({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<
    "pending" | "authenticated" | "rejected"
  >("pending");

  useEffect(() => {
    let cancelled = false;

    const check = async () => {
      const wait = window.__nagareUIBindings?.waitForGateway;
      if (wait) {
        try {
          await wait();
        } catch {}
      }
      if (cancelled) return;

      const token = await getAuthToken();
      if (!token) {
        setStatus("rejected");
        return;
      }

      try {
        const { VerifyAuthEndpoint } = await import("@nagare-app/dtos");
        const resp = await post<{ token: string }, { valid: boolean }>(
          VerifyAuthEndpoint,
          { token },
        );
        if (cancelled) return;
        setStatus(resp.data.valid ? "authenticated" : "rejected");
      } catch {
        if (cancelled) return;
        setStatus("authenticated");
      }
    };

    check();

    return () => {
      cancelled = true;
    };
  }, []);

  if (status === "pending") {
    return (
      <div className="flex min-h-svh items-center justify-center">
        <div className="flex flex-col items-center gap-3 text-muted-foreground">
          <div className="h-4 w-4 animate-spin rounded-full border-2 border-emerald-500/25 border-t-emerald-500" />
          <p className="text-sm">Waiting for Nagare Gateway...</p>
        </div>
      </div>
    );
  }

  if (status === "rejected") {
    return <Navigate to="/auth" />;
  }

  return <>{children}</>;
}
