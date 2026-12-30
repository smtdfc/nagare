import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import {
  BellIcon,
  CheckCheckIcon,
  Loader2Icon,
  RefreshCwIcon,
} from "lucide-react";
import type { Notification } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { Switch } from "@/components/ui/switch";
import EmptyState from "@/components/empty-state";
import ListSkeletons from "@/components/list-skeletons";
import NotificationItem from "@/components/notification-item";
import QueryErrorState from "@/components/query-error-state";
import { useNotificationMutations } from "@/hooks/use-notification-mutations";
import { cn } from "@/lib/utils";
import { useNotifications } from "@/queries/notification";

export const Route = createFileRoute("/(dashboard)/notifications")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Notifications",
  },
});

function RouteComponent() {
  const [unreadOnly, setUnreadOnly] = useState(false);

  const {
    data: notifications = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useNotifications({ limit: 50, unreadOnly });

  const { markReadMutation, markAllReadMutation, deleteMutation } =
    useNotificationMutations();

  const openNotification = (notification: Notification) => {
    if (!notification.is_read) {
      markReadMutation.mutate(notification.id);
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
            <QueryErrorState
              title="Failed to load notifications"
              error={error}
              isRetrying={isFetching}
              onRetry={() => void refetch()}
            />
          ) : isLoading ? (
            <ListSkeletons height="h-20" />
          ) : notifications.length === 0 ? (
            <EmptyState
              icon={BellIcon}
              title={
                unreadOnly ? "No unread notifications" : "No notifications yet"
              }
              description={
                unreadOnly
                  ? "You are all caught up. New activity will appear here."
                  : "Cronjob runs, conversation failures and compaction results will appear here."
              }
            />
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
