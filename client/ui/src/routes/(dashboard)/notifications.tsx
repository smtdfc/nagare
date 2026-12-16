import { useState } from "react";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  BellIcon,
  CheckCheckIcon,
  Loader2Icon,
  OctagonXIcon,
  RefreshCwIcon,
  RotateCwIcon,
} from "lucide-react";
import type { Notification } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { toast } from "@/components/ui/toast";
import NotificationItem from "@/components/notification-item";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { useNotifications } from "@/queries/notification";
import { NotificationService } from "@/services/notification";

export const Route = createFileRoute("/(dashboard)/notifications")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Notifications",
  },
});

function RouteComponent() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [unreadOnly, setUnreadOnly] = useState(false);

  const {
    data: notifications = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useNotifications({ limit: 50, unreadOnly });

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ["notifications"] });

  const handleError = (error: unknown) =>
    toast.add({
      type: "error",
      description: getErrorMessage(error),
      priority: "high",
    });

  const markReadMutation = useMutation({
    mutationFn: (id: string) => NotificationService.markRead(id),
    onSuccess: invalidate,
    onError: handleError,
  });

  const markAllReadMutation = useMutation({
    mutationFn: () => NotificationService.markAllRead(),
    onSuccess: invalidate,
    onError: handleError,
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => NotificationService.delete(id),
    onSuccess: invalidate,
    onError: handleError,
  });

  const openNotification = (notification: Notification) => {
    if (!notification.is_read) {
      markReadMutation.mutate(notification.id);
    }
    if (notification.session_id) {
      void navigate({
        to: "/conversation/$id",
        params: { id: notification.session_id },
      });
    }
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        <SidebarTrigger />
        <span className="text-sm font-medium">Notifications</span>
      </header>

      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto flex w-full max-w-4xl flex-col gap-4 p-6">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div className="flex flex-col gap-1">
              <h3 className="text-lg font-semibold tracking-tight">
                Notifications
              </h3>
              <p className="text-xs text-muted-foreground">
                Activity from cronjobs, conversations and compaction.
              </p>
            </div>
            <div className="flex shrink-0 gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={isFetching}
                onClick={() => void refetch()}
              >
                <RefreshCwIcon className={cn(isFetching && "animate-spin")} />
                Refresh
              </Button>
              <Button
                size="sm"
                disabled={markAllReadMutation.isPending}
                onClick={() => markAllReadMutation.mutate()}
              >
                {markAllReadMutation.isPending ? (
                  <Loader2Icon className="animate-spin" />
                ) : (
                  <CheckCheckIcon />
                )}
                Mark all read
              </Button>
            </div>
          </div>

          <div className="flex items-center gap-2">
            <Switch
              checked={unreadOnly}
              onCheckedChange={setUnreadOnly}
              aria-label="Unread only"
            />
            <span className="text-sm">Unread only</span>
          </div>

          {error ? (
            <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
              <OctagonXIcon className="size-6 text-destructive" />
              <p className="text-sm font-medium">Failed to load notifications</p>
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
            <div className="flex flex-col gap-3">
              <Skeleton className="h-20 rounded-xl" />
              <Skeleton className="h-20 rounded-xl" />
              <Skeleton className="h-20 rounded-xl" />
            </div>
          ) : notifications.length === 0 ? (
            <Empty className="rounded-xl border border-dashed py-16">
              <EmptyHeader>
                <EmptyMedia
                  variant="icon"
                  className="rounded-full bg-muted text-muted-foreground"
                >
                  <BellIcon className="size-5" />
                </EmptyMedia>
                <EmptyTitle>
                  {unreadOnly ? "No unread notifications" : "No notifications yet"}
                </EmptyTitle>
                <EmptyDescription>
                  {unreadOnly
                    ? "You are all caught up. New activity will appear here."
                    : "Cronjob runs, conversation failures and compaction results will appear here."}
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          ) : (
            <div className="flex flex-col rounded-xl border bg-card p-2 shadow-sm">
              {notifications.map((notification) => (
                <NotificationItem
                  key={notification.id}
                  notification={notification}
                  isDeleting={
                    deleteMutation.isPending &&
                    deleteMutation.variables === notification.id
                  }
                  onOpen={openNotification}
                  onDelete={(item) => deleteMutation.mutate(item.id)}
                />
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
