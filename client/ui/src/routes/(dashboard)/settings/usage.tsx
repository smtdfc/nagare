import { useMemo, useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import {
  BrainIcon,
  ChartColumnIcon,
  CoinsIcon,
  DownloadIcon,
  MessagesSquareIcon,
  OctagonXIcon,
  RefreshCwIcon,
  RotateCwIcon,
  UploadIcon,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { SettingsHeader } from "@/components/settings-header";
import { Skeleton } from "@/components/ui/skeleton";
import UsageChart from "@/components/usage-chart";
import UsageHeatmap from "@/components/usage-heatmap";
import UsageFilters, {
  type UsageRangePreset,
} from "@/components/usage-filters";
import UsageStatCard from "@/components/usage-stat-card";
import UsageTable from "@/components/usage-table";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { useUsageSummary } from "@/queries/usage";
import type { UsageSummaryParams } from "@/services/usage";

export const Route = createFileRoute("/(dashboard)/settings/usage")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Token usage",
  },
});

function rangeParams(
  preset: UsageRangePreset,
): Pick<UsageSummaryParams, "from" | "to"> {
  if (preset === "all") {
    return {};
  }

  const days = preset === "7d" ? 7 : preset === "30d" ? 30 : 90;
  const to = new Date();
  const from = new Date(to.getTime() - days * 24 * 60 * 60 * 1000);

  return { from: from.toISOString(), to: to.toISOString() };
}

function RouteComponent() {
  const [preset, setPreset] = useState<UsageRangePreset>("30d");
  const [groupBy, setGroupBy] = useState("day");
  const [kind, setKind] = useState("all");

  const params = useMemo<UsageSummaryParams>(
    () => ({
      ...rangeParams(preset),
      groupBy,
      kind: kind === "all" ? undefined : kind,
    }),
    [preset, groupBy, kind],
  );

  const {
    data: rows = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useUsageSummary(params);

  const dayParams = useMemo<UsageSummaryParams>(
    () => ({
      ...rangeParams(preset),
      groupBy: "day",
      kind: kind === "all" ? undefined : kind,
    }),
    [preset, kind],
  );
  const { data: dayRows = [] } = useUsageSummary(dayParams);

  const heatmapRange = useMemo(() => {
    const today = new Date().toISOString().slice(0, 10);
    if (preset === "all") {
      return { from: dayRows[0]?.key ?? today, to: today };
    }
    return { from: rangeParams(preset).from?.slice(0, 10) ?? today, to: today };
  }, [preset, dayRows]);

  const totals = rows.reduce(
    (sum, row) => ({
      total: sum.total + row.total_tokens,
      input: sum.input + row.input_tokens,
      output: sum.output + row.output_tokens,
      reasoning: sum.reasoning + row.reasoning_tokens,
      responses: sum.responses + row.responses,
    }),
    { total: 0, input: 0, output: 0, reasoning: 0, responses: 0 },
  );

  return (
    <div className="flex w-full flex-col items-center px-4 py-6 sm:px-6">
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <SettingsHeader
          title="Token usage"
          description=""
          action={
            <Button
              size="sm"
              variant="outline"
              disabled={isFetching}
              onClick={() => void refetch()}
            >
              <RefreshCwIcon className={cn(isFetching && "animate-spin")} />
              Refresh
            </Button>
          }
        />

        <UsageFilters
          preset={preset}
          groupBy={groupBy}
          kind={kind}
          onPresetChange={setPreset}
          onGroupByChange={setGroupBy}
          onKindChange={setKind}
        />

        {error ? (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm font-medium">Failed to load token usage</p>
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
        ) : isLoading ? (
          <>
            <div className="grid grid-cols-2 gap-3 lg:grid-cols-5">
              {Array.from({ length: 5 }).map((_, index) => (
                <Skeleton key={index} className="h-24 rounded-xl" />
              ))}
            </div>
            <Skeleton className="h-52 rounded-xl" />
            <Skeleton className="h-64 rounded-xl" />
            <Skeleton className="h-64 rounded-xl" />
          </>
        ) : rows.length === 0 ? (
          <Empty className="rounded-xl border border-dashed py-16">
            <EmptyHeader>
              <EmptyMedia
                variant="icon"
                className="rounded-full bg-muted text-muted-foreground"
              >
                <ChartColumnIcon className="size-5" />
              </EmptyMedia>
              <EmptyTitle>No token usage yet</EmptyTitle>
              <EmptyDescription>
                Token counts are recorded from provider responses after chat or
                compaction runs. Try a wider time range if you expected data
                here.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <>
            <div className="grid grid-cols-2 gap-3 lg:grid-cols-5">
              <UsageStatCard
                label="Total tokens"
                value={totals.total}
                icon={CoinsIcon}
              />
              <UsageStatCard
                label="Input"
                value={totals.input}
                icon={DownloadIcon}
              />
              <UsageStatCard
                label="Output"
                value={totals.output}
                icon={UploadIcon}
              />
              <UsageStatCard
                label="Reasoning"
                value={totals.reasoning}
                icon={BrainIcon}
              />
              <UsageStatCard
                label="Responses"
                value={totals.responses}
                icon={MessagesSquareIcon}
              />
            </div>

            {dayRows.length > 0 ? (
              <UsageHeatmap
                rows={dayRows}
                from={heatmapRange.from}
                to={heatmapRange.to}
              />
            ) : null}

            <UsageChart rows={rows} isDayGrouping={groupBy === "day"} />

            <UsageTable rows={rows} groupBy={groupBy} />

            <p className="text-xs text-muted-foreground">
              Counts are as reported by the model provider. Day buckets use UTC
              dates.
            </p>
          </>
        )}
      </div>
    </div>
  );
}
