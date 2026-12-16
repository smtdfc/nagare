import type { ReactNode } from "react";

import { Separator } from "@/components/ui/separator";

interface SettingsHeaderProps {
  title: string;
  description: string;
  action?: ReactNode;
}

export function SettingsHeader({
  title,
  description,
  action,
}: SettingsHeaderProps) {
  return (
    <div className="flex w-full flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
        <div className="flex min-w-0 flex-col gap-1">
          <h3 className="text-lg font-semibold tracking-tight">{title}</h3>
          <p className="text-xs text-muted-foreground">{description}</p>
        </div>
        {action && <div className="shrink-0">{action}</div>}
      </div>
      <Separator />
    </div>
  );
}
