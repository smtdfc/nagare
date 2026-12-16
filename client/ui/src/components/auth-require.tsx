import { AuthService } from "@/services/auth";
import { Navigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

export function RequireAuth({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<string>("pending");

  useEffect(() => {
    const fetchData = async () => {
      const isAuthenticated = await AuthService.isAuthenticated();
      if (isAuthenticated) setStatus("authenticated");
      else setStatus("unknown");
    };

    fetchData();
  }, []);

  if (status === "pending") {
    return (
      <div className="flex min-h-svh items-center justify-center">
        <p className="text-sm text-muted-foreground">Loading...</p>
      </div>
    );
  }

  if (!(status === "authenticated")) {
    return <Navigate to="/auth" />;
  }

  return <>{children}</>;
}
