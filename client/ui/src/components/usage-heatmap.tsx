import type { UsageAggregate } from "@nagare-app/dtos";

import { formatUsageValue } from "@/components/usage-stat-card";
import { cn } from "@/lib/utils";

const levelClasses = [
  "bg-muted",
  "bg-primary/20",
  "bg-primary/40",
  "bg-primary/70",
  "bg-primary",
];

const weekdayLabels = ["", "Mon", "", "Wed", "", "Fri", ""];

function parseDayKey(key: string) {
  return new Date(`${key}T00:00:00Z`);
}

function toDayKey(date: Date) {
  return date.toISOString().slice(0, 10);
}

function addDays(key: string, days: number) {
  const date = parseDayKey(key);
  date.setUTCDate(date.getUTCDate() + days);
  return toDayKey(date);
}

interface HeatmapWeek {
  label: string | null;
  cells: (string | null)[];
}

function buildWeeks(from: string, to: string): HeatmapWeek[] {
  const alignedStart = addDays(from, -parseDayKey(from).getUTCDay());
  const weeks: HeatmapWeek[] = [];
  let previousMonth: number | null = null;

  for (let cursor = alignedStart; cursor <= to; cursor = addDays(cursor, 7)) {
    const cells: (string | null)[] = [];
    let monthLabel: string | null = null;

    for (let day = 0; day < 7; day++) {
      const key = addDays(cursor, day);
      if (key < from || key > to) {
        cells.push(null);
        continue;
      }
      cells.push(key);

      const month = parseDayKey(key).getUTCMonth();
      if (monthLabel === null && previousMonth !== null && month !== previousMonth) {
        monthLabel = parseDayKey(key).toLocaleDateString("en", {
          month: "short",
          timeZone: "UTC",
        });
      }
    }

    const firstInRange = cells.find((cell) => cell !== null);
    if (firstInRange) {
      previousMonth = parseDayKey(firstInRange).getUTCMonth();
    }
    weeks.push({ label: monthLabel, cells });
  }

  return weeks;
}

export default function UsageHeatmap({
  rows,
  from,
  to,
}: {
  rows: UsageAggregate[];
  from: string;
  to: string;
}) {
  const rowsByDay = new Map(rows.map((row) => [row.key, row]));
  const maxTotal = rows.reduce(
    (max, row) => Math.max(max, row.total_tokens),
    0,
  );
  const weeks = buildWeeks(from, to);

  const levelClass = (value: number) => {
    if (!value || maxTotal === 0) {
      return levelClasses[0];
    }
    const bucket = Math.ceil(Math.sqrt(value / maxTotal) * 4);
    return levelClasses[Math.min(bucket, 4)];
  };

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-center justify-between">
        <h4 className="text-sm font-medium">Daily usage</h4>
        <span className="text-xs text-muted-foreground">
          {formatUsageValue(rows.length)} days with usage
        </span>
      </div>

      <div className="mt-4 overflow-x-auto pb-1">
        <div className="flex min-w-max gap-2">
          <div className="flex flex-col gap-1 pt-5">
            {weekdayLabels.map((label, index) => (
              <span
                key={index}
                className="flex h-3.5 items-center text-[10px] text-muted-foreground"
              >
                {label}
              </span>
            ))}
          </div>

          <div className="flex flex-col gap-1">
            <div className="flex gap-1">
              {weeks.map((week, index) => (
                <span
                  key={index}
                  className="h-4 w-3.5 text-[10px] whitespace-nowrap text-muted-foreground"
                >
                  {week.label ?? ""}
                </span>
              ))}
            </div>
            <div className="flex gap-1">
              {weeks.map((week, weekIndex) => (
                <div key={weekIndex} className="flex flex-col gap-1">
                  {week.cells.map((key, dayIndex) => {
                    if (key === null) {
                      return (
                        <span key={dayIndex} className="size-3.5 bg-transparent" />
                      );
                    }
                    const row = rowsByDay.get(key);
                    const total = row?.total_tokens ?? 0;
                    return (
                      <span
                        key={dayIndex}
                        className={cn("size-3.5 rounded-[3px]", levelClass(total))}
                        title={
                          row
                            ? `${key}: ${formatUsageValue(total)} tokens · ${formatUsageValue(row.responses)} responses`
                            : `${key}: no usage`
                        }
                      />
                    );
                  })}
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      <div className="mt-3 flex items-center justify-end gap-1.5 text-[10px] text-muted-foreground">
        <span>Less</span>
        {levelClasses.map((classes, index) => (
          <span key={index} className={cn("size-3.5 rounded-[3px]", classes)} />
        ))}
        <span>More</span>
      </div>
    </div>
  );
}
