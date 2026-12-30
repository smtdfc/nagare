import {
  ClockIcon,
  Loader2Icon,
  MessagesSquareIcon,
  MoreHorizontalIcon,
  PauseIcon,
  PlayIcon,
  Trash2Icon,
} from "lucide-react";
import type { CronJob } from "@nagare-app/dtos";
import { Link } from "@tanstack/react-router";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import StatusPill from "@/components/status-pill";

const dateTimeFormatter = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "short",
});

function formatDateTime(value: string | null) {
  if (!value) return "—";

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "—";

  return dateTimeFormatter.format(date);
}

export default function CronJobCard({
  job,
  sessionTitle,
  isToggling,
  onToggle,
  onDelete,
}: {
  job: CronJob;
  sessionTitle?: string;
  isToggling: boolean;
  onToggle: () => void;
  onDelete: () => void;
}) {
  const scheduled = job.status === "scheduled";

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <h5 className="truncate text-sm font-medium text-card-foreground">
              {job.name}
            </h5>

            <StatusPill tone={scheduled ? "success" : "muted"}>
              {scheduled ? "Scheduled" : "Paused"}
            </StatusPill>
          </div>
          <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <ClockIcon className="size-3.5" />
            <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-foreground">
              {job.cronExpr}
            </code>
          </div>
        </div>

        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Cronjob actions"
                disabled={isToggling}
              >
                {isToggling ? (
                  <Loader2Icon className="animate-spin" />
                ) : (
                  <MoreHorizontalIcon />
                )}
              </Button>
            }
          />
          <DropdownMenuContent align="end" className="w-44">
            <DropdownMenuGroup>
              <DropdownMenuItem onClick={onToggle}>
                {scheduled ? <PauseIcon /> : <PlayIcon />}
                <span>{scheduled ? "Pause" : "Resume"}</span>
              </DropdownMenuItem>
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onClick={onDelete}>
              <Trash2Icon />
              <span>Delete</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <p className="mt-3 line-clamp-2 text-xs text-muted-foreground">
        {job.prompt}
      </p>

      <div className="mt-3 flex flex-wrap items-center gap-x-5 gap-y-1.5 border-t pt-3 text-xs text-muted-foreground">
        <span>
          Next run{" "}
          <span className="text-foreground">
            {formatDateTime(job.nextRunTime)}
          </span>
        </span>
        <span>
          Last run{" "}
          <span className="text-foreground">
            {formatDateTime(job.lastRunTime)}
          </span>
        </span>
        <Link
          to="/conversation/$id"
          params={{ id: job.sessionId }}
          className="ml-auto inline-flex items-center gap-1 text-primary hover:underline"
        >
          <MessagesSquareIcon className="size-3.5" />
          <span className="max-w-48 truncate">
            {sessionTitle ?? "Open conversation"}
          </span>
        </Link>
      </div>
    </div>
  );
}
