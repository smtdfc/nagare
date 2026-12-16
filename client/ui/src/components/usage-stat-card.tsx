import type { LucideIcon } from "lucide-react";

const compactNumber = new Intl.NumberFormat("en", {
  notation: "compact",
  maximumFractionDigits: 1,
});

export function formatUsageNumber(value: number) {
  return compactNumber.format(value);
}

export function formatUsageValue(value: number) {
  return value.toLocaleString("en");
}

export default function UsageStatCard({
  label,
  value,
  icon: Icon,
}: {
  label: string;
  value: number;
  icon: LucideIcon;
}) {
  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-center gap-2 text-muted-foreground">
        <Icon className="size-4" />
        <span className="text-xs font-medium tracking-wide uppercase">
          {label}
        </span>
      </div>
      <p
        className="mt-2 text-2xl font-semibold tracking-tight"
        title={formatUsageValue(value)}
      >
        {formatUsageNumber(value)}
      </p>
    </div>
  );
}
