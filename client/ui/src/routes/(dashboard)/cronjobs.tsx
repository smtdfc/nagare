import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CalendarClockIcon, RefreshCwIcon } from "lucide-react";
import type { CronJob } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { toast } from "@/components/ui/toast";
import CronJobCard from "@/components/cronjob-card";
import DeleteConfirmDialog from "@/components/delete-confirm-dialog";
import EmptyState from "@/components/empty-state";
import ListSkeletons from "@/components/list-skeletons";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { cronJobsQuery, useCronJobs } from "@/queries/cronjob";
import { useSessions } from "@/queries/session";
import { CronJobService } from "@/services/cronjob";

export const Route = createFileRoute("/(dashboard)/cronjobs")({
  component: RouteComponent,
});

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
            <ListSkeletons />
          ) : jobs.length === 0 ? (
            <EmptyState
              icon={CalendarClockIcon}
              title="No cronjobs yet"
              description="Ask the agent to schedule a task in a conversation and it will show up here."
            />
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

      <DeleteConfirmDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        title="Delete this cronjob?"
        description={
          deleteTarget
            ? `"${deleteTarget.name}" will stop running and be removed. This cannot be undone.`
            : "This cronjob will stop running and be removed. This cannot be undone."
        }
        isPending={deleteMutation.isPending}
        onConfirm={() => {
          if (deleteTarget) deleteMutation.mutate(deleteTarget.id);
        }}
      />
    </div>
  );
}
