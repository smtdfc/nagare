import { createFileRoute } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import {
  ClockIcon,
  CpuIcon,
  MemoryStickIcon,
  OctagonXIcon,
  RotateCwIcon,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import StatusChart from "@/components/status-chart";
import StatusStatCard from "@/components/status-stat-card";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { SystemStatusService } from "@/services/status";

export const Route = createFileRoute("/(dashboard)/settings/status")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Status",
  },
});

function formatBytes(bytes: number) {
  const gb = bytes / 1_000_000_000;
  if (gb >= 1) {
    return `${gb.toFixed(1)} GB`;
  }
  return `${(bytes / 1_000_000).toFixed(0)} MB`;
}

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
            Live CPU and memory usage of the Nagare core process.
          </p>
        </div>

        {error ? (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm font-medium">Failed to load status</p>
            <p className="max-w-md text-xs text-muted-foreground">
              {getErrorMessage(error)}
            </p>
            <Button
              size="sm"
              variant="outline"
              disabled={isFetching}
              onClick={() => void refetch()}
            >
              <RotateCwIcon className={cn(isFetching && "animate-spin")} />
              Retry
            </Button>
          </div>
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
