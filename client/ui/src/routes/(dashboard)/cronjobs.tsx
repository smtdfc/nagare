import { useState } from "react";
import { createFileRoute, Link } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  CalendarClockIcon,
  ClockIcon,
  Loader2Icon,
  MessagesSquareIcon,
  MoreHorizontalIcon,
  PauseIcon,
  PlayIcon,
  RefreshCwIcon,
  Trash2Icon,
} from "lucide-react";
import type { CronJob } from "@nagare-app/dtos";

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { cronJobsQuery, useCronJobs } from "@/queries/cronjob";
import { useSessions } from "@/queries/session";
import { CronJobService } from "@/services/cronjob";

export const Route = createFileRoute("/(dashboard)/cronjobs")({
  component: RouteComponent,
});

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

function CronJobCard({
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

            <span
              className={cn(
                "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium",
                scheduled
                  ? "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
                  : "bg-muted text-muted-foreground",
              )}
            >
              {scheduled ? "Scheduled" : "Paused"}
            </span>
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

function RouteComponent() {
  const queryClient = useQueryClient();
  const { data: jobs = [], isLoading, isFetching, refetch } = useCronJobs();
  const { data: sessions = [] } = useSessions();
  const [deleteTarget, setDeleteTarget] = useState<CronJob | null>(null);

  const sessionTitles = new Map(
    sessions.map((session) => [session.id, session.title]),
  );

  const toggleMutation = useMutation({
    mutationFn: (job: CronJob) =>
      CronJobService.updateStatus(job.id, job.status !== "scheduled"),
    onSuccess: (updated) => {
      queryClient.setQueryData<CronJob[]>(
        cronJobsQuery.queryKey,
        (current = []) =>
          current.map((job) => (job.id === updated.id ? updated : job)),
      );
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => CronJobService.delete(id),
    onSuccess: (_, id) => {
      queryClient.setQueryData<CronJob[]>(
        cronJobsQuery.queryKey,
        (current = []) => current.filter((job) => job.id !== id),
      );
      setDeleteTarget(null);
      toast.add({
        type: "success",
        description: "Cronjob deleted.",
        priority: "high",
      });
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    },
  });

  const togglingID = toggleMutation.isPending
    ? toggleMutation.variables?.id
    : undefined;

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        <SidebarTrigger />
        <span className="text-sm font-medium">Cronjobs</span>
      </header>

      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto flex w-full max-w-4xl flex-col gap-4 p-6">
          <div className="flex items-start justify-between gap-4">
            <div className="flex flex-col gap-1">
              <h3 className="text-lg font-semibold tracking-tight">Cronjobs</h3>
              <p className="text-xs text-muted-foreground">
                Scheduled tasks that post their results into a conversation.
              </p>
            </div>
            <Button
              size="sm"
              variant="outline"
              disabled={isFetching}
              onClick={() => void refetch()}
            >
              <RefreshCwIcon className={cn(isFetching && "animate-spin")} />
              Refresh
            </Button>
          </div>

          {isLoading ? (
            <div className="flex flex-col gap-3">
              <Skeleton className="h-32 rounded-xl" />
              <Skeleton className="h-32 rounded-xl" />
              <Skeleton className="h-32 rounded-xl" />
            </div>
          ) : jobs.length === 0 ? (
            <Empty className="rounded-xl border border-dashed py-16">
              <EmptyHeader>
                <EmptyMedia
                  variant="icon"
                  className="rounded-full bg-muted text-muted-foreground"
                >
                  <CalendarClockIcon className="size-5" />
                </EmptyMedia>
                <EmptyTitle>No cronjobs yet</EmptyTitle>
                <EmptyDescription>
                  Ask the agent to schedule a task in a conversation and it will
                  show up here.
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          ) : (
            <div className="flex flex-col gap-3">
              {jobs.map((job) => (
                <CronJobCard
                  key={job.id}
                  job={job}
                  sessionTitle={sessionTitles.get(job.sessionId)}
                  isToggling={togglingID === job.id}
                  onToggle={() => toggleMutation.mutate(job)}
                  onDelete={() => setDeleteTarget(job)}
                />
              ))}
            </div>
          )}
        </div>
      </div>

      <AlertDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete this cronjob?</AlertDialogTitle>
            <AlertDialogDescription>
              {deleteTarget
                ? `"${deleteTarget.name}" will stop running and be removed. This cannot be undone.`
                : "This cronjob will stop running and be removed. This cannot be undone."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>
              Cancel
            </AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={deleteMutation.isPending}
              onClick={() => {
                if (deleteTarget) deleteMutation.mutate(deleteTarget.id);
              }}
            >
              {deleteMutation.isPending ? (
                <Loader2Icon className="animate-spin" />
              ) : (
                "Delete"
              )}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
