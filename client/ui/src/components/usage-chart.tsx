import type { UsageAggregate } from "@nagare-app/dtos";

import { formatUsageValue } from "@/components/usage-stat-card";
import { usageRowLabel } from "@/components/usage-table";
import { cn } from "@/lib/utils";

function barLabel(key: string, isDay: boolean) {
  if (isDay && key.length >= 10) {
    return key.slice(5);
  }
  return key.length > 12 ? `${key.slice(0, 10)}…` : key;
}

function segmentHeight(value: number, max: number) {
  if (max <= 0) return "0%";
  return `${Math.max((value / max) * 100, value > 0 ? 1.5 : 0)}%`;
}

export default function UsageChart({
  rows,
  isDayGrouping,
}: {
  rows: UsageAggregate[];
  isDayGrouping: boolean;
}) {
  const maxTotal = rows.reduce(
    (max, row) => Math.max(max, row.total_tokens),
    0,
  );

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-center justify-between">
        <h4 className="text-sm font-medium">Token usage</h4>
        <div className="flex items-center gap-4 text-xs text-muted-foreground">
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm bg-primary/35" />
            Input
          </span>
          <span className="flex items-center gap-1.5">
            <span className="size-2.5 rounded-sm bg-primary" />
            Output
          </span>
        </div>
      </div>

      <div className="mt-4 overflow-x-auto pb-1">
        <div className="flex min-w-max items-end gap-1.5">
          {rows.map((row, index) => (
            <div
              key={`${row.key}-${index}`}
              className="flex w-10 shrink-0 flex-col items-center gap-1.5"
              title={`${usageRowLabel(row)}: ${formatUsageValue(row.total_tokens)} tokens (input ${formatUsageValue(row.input_tokens)}, output ${formatUsageValue(row.output_tokens)}, ${formatUsageValue(row.responses)} responses)`}
            >
              <div className="flex h-44 w-full flex-col justify-end">
                <div
                  className="w-full rounded-t-sm bg-primary"
                  style={{
                    height: segmentHeight(row.output_tokens, maxTotal),
                  }}
                />
                <div
                  className={cn(
                    "w-full bg-primary/35",
                    row.output_tokens === 0 && "rounded-t-sm",
                  )}
                  style={{
                    height: segmentHeight(row.input_tokens, maxTotal),
                  }}
                />
              </div>
              <span className="w-full truncate text-center text-[10px] text-muted-foreground">
                {barLabel(usageRowLabel(row), isDayGrouping)}
              </span>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
