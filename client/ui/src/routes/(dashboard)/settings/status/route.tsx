import { createFileRoute } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { ClockIcon, CpuIcon, MemoryStickIcon } from "lucide-react";

import { Skeleton } from "@/components/ui/skeleton";
import QueryErrorState from "@/components/query-error-state";
import StatusChart from "@/components/status-chart";
import StatusStatCard from "@/components/status-stat-card";
import { formatBytes } from "@/lib/format";
import { SystemStatusService } from "@/services/status";

export const Route = createFileRoute("/(dashboard)/settings/status")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Status",
  },
});

function formatUptime(seconds: number) {
  const days = Math.floor(seconds / 86_400);
  const hours = Math.floor((seconds % 86_400) / 3_600);
  const minutes = Math.floor((seconds % 3_600) / 60);
  if (days > 0) {
    return `${days}d ${hours}h`;
  }
  if (hours > 0) {
    return `${hours}h ${minutes}m`;
  }
  return `${minutes}m`;
}

function RouteComponent() {
  const {
    data: status,
    isLoading,
    isFetching,
    error,
    refetch,
  } = useQuery({
    queryKey: ["system-status"],
    queryFn: () => SystemStatusService.getStatus(),
    refetchInterval: 2000,
  });

  return (
    <div className="flex w-full flex-col items-center px-4 py-6 sm:px-6">
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <div className="flex flex-col gap-1">
          <h3 className="text-lg font-semibold tracking-tight">Status</h3>
          <p className="text-xs text-muted-foreground">
            Live CPU and memory usage of the Nagare process.
          </p>
        </div>

        {error ? (
          <QueryErrorState
            title="Failed to load status"
            error={error}
            isRetrying={isFetching}
            onRetry={() => void refetch()}
          />
        ) : isLoading || !status ? (
          <>
            <div className="grid grid-cols-2 gap-3 lg:grid-cols-3">
              {Array.from({ length: 3 }).map((_, index) => (
                <Skeleton key={index} className="h-24 rounded-xl" />
              ))}
            </div>
            <Skeleton className="h-64 rounded-xl" />
          </>
        ) : (
          <>
            <div className="grid grid-cols-2 gap-3 lg:grid-cols-3">
              <StatusStatCard
                label="CPU"
                value={`${status.cpu_percent.toFixed(1)}%`}
                icon={CpuIcon}
              />
              <StatusStatCard
                label="Memory"
                value={formatBytes(status.memory_rss_bytes)}
                sub="Resident set size"
                icon={MemoryStickIcon}
              />
              <StatusStatCard
                label="Uptime"
                value={formatUptime(status.uptime_seconds)}
                icon={ClockIcon}
              />
            </div>

            <StatusChart samples={status.samples} />
          </>
        )}
      </div>
    </div>
  );
}
