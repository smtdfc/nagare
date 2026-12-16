import type { UsageAggregate } from "@nagare-app/dtos";

import { formatUsageValue } from "@/components/usage-stat-card";
import { cn } from "@/lib/utils";

const dimensionLabels: Record<string, string> = {
  day: "Date (UTC)",
  model: "Model",
  provider: "Provider",
  session: "Session",
  kind: "Kind",
  "": "Total",
};

function shortKey(key: string) {
  return key.length > 18 ? `${key.slice(0, 18)}…` : key;
}

export function usageRowLabel(row: UsageAggregate) {
  if (row.provider_name) {
    return row.provider_name;
  }
  if (row.session_title) {
    return row.session_title;
  }
  return `${row.key}`;
}

export default function UsageTable({
  rows,
  groupBy,
}: {
  rows: UsageAggregate[];
  groupBy: string;
}) {
  const dimensionLabel = dimensionLabels[groupBy] ?? "Group";

  return (
    <div className="overflow-x-auto rounded-xl border bg-card shadow-sm">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b text-left text-xs text-muted-foreground">
            <th className="px-4 py-3 font-medium">{dimensionLabel}</th>
            <th className="px-4 py-3 text-right font-medium">Input</th>
            <th className="px-4 py-3 text-right font-medium">Cached</th>
            <th className="hidden px-4 py-3 text-right font-medium lg:table-cell">
              Cache write
            </th>
            <th className="px-4 py-3 text-right font-medium">Output</th>
            <th className="hidden px-4 py-3 text-right font-medium lg:table-cell">
              Reasoning
            </th>
            <th className="px-4 py-3 text-right font-medium">Total</th>
            <th className="px-4 py-3 text-right font-medium">Responses</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row, index) => (
            <tr
              key={`${row.key}-${index}`}
              className={cn(index > 0 && "border-t")}
            >
              <td
                className="max-w-56 truncate px-4 py-3 font-mono text-xs"
                title={usageRowLabel(row)}
              >
                {shortKey(usageRowLabel(row)) || "—"}
              </td>
              <td className="px-4 py-3 text-right tabular-nums">
                {formatUsageValue(row.input_tokens)}
              </td>
              <td className="px-4 py-3 text-right text-muted-foreground tabular-nums">
                {formatUsageValue(row.cached_tokens)}
              </td>
              <td className="hidden px-4 py-3 text-right text-muted-foreground tabular-nums lg:table-cell">
                {formatUsageValue(row.cache_write_tokens)}
              </td>
              <td className="px-4 py-3 text-right tabular-nums">
                {formatUsageValue(row.output_tokens)}
              </td>
              <td className="hidden px-4 py-3 text-right text-muted-foreground tabular-nums lg:table-cell">
                {formatUsageValue(row.reasoning_tokens)}
              </td>
              <td className="px-4 py-3 text-right font-medium tabular-nums">
                {formatUsageValue(row.total_tokens)}
              </td>
              <td className="px-4 py-3 text-right text-muted-foreground tabular-nums">
                {formatUsageValue(row.responses)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
