import type { LucideIcon } from "lucide-react";

export default function StatusStatCard({
  label,
  value,
  sub,
  icon: Icon,
}: {
  label: string;
  value: string;
  sub?: string;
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
      <p className="mt-2 truncate text-2xl font-semibold tracking-tight">
        {value}
      </p>
      {sub ? (
        <p className="mt-1 truncate text-xs text-muted-foreground">{sub}</p>
      ) : null}
    </div>
  );
}
