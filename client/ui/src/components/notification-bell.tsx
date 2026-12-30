import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { BellIcon, CheckCheckIcon, Loader2Icon } from "lucide-react";
import type { Notification } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { SidebarMenuButton } from "@/components/ui/sidebar";
import { Skeleton } from "@/components/ui/skeleton";
import NotificationItem from "@/components/notification-item";
import { useNotificationMutations } from "@/hooks/use-notification-mutations";
import { cn } from "@/lib/utils";
import {
  useNotifications,
  useUnreadNotificationCount,
} from "@/queries/notification";

export default function NotificationBell() {
  const [open, setOpen] = useState(false);

  const { data: unreadCount = 0 } = useUnreadNotificationCount();
  const { data: notifications = [], isLoading } = useNotifications({
    limit: 10,
  });

  const { markReadMutation, markAllReadMutation } =
    useNotificationMutations();

  const openNotification = (notification: Notification) => {
    if (!notification.is_read) {
      markReadMutation.mutate(notification.id);
    }
    setOpen(false);
  };

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        render={<SidebarMenuButton tooltip="Notifications" />}
      >
        <span className="relative">
          <BellIcon />
          {unreadCount > 0 ? (
            <span className="absolute -top-1.5 -right-1.5 flex min-w-4 items-center justify-center rounded-full bg-destructive px-1 text-[9px] leading-4 font-semibold text-white">
              {unreadCount > 99 ? "99+" : unreadCount}
            </span>
          ) : null}
        </span>
        <span>Notifications</span>
      </PopoverTrigger>

      <PopoverContent
        align="start"
        side="right"
        sideOffset={12}
        className="w-96 max-w-[calc(100vw-2rem)] gap-2 p-2"
      >
        <div className="flex items-center justify-between px-2 pt-1">
          <p className="text-sm font-medium">Notifications</p>
          <Button
            size="sm"
            variant="ghost"
            disabled={unreadCount === 0 || markAllReadMutation.isPending}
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

        <div className="max-h-96 overflow-y-auto">
          {isLoading ? (
            <div className="flex flex-col gap-2 p-2">
              <Skeleton className="h-14 rounded-lg" />
              <Skeleton className="h-14 rounded-lg" />
              <Skeleton className="h-14 rounded-lg" />
            </div>
          ) : notifications.length === 0 ? (
            <p className="px-3 py-8 text-center text-sm text-muted-foreground">
              No notifications yet
            </p>
          ) : (
            notifications.map((notification) => (
              <NotificationItem
                key={notification.id}
                notification={notification}
                onOpen={openNotification}
              />
            ))
          )}
        </div>

        <Link
          to="/notifications"
          onClick={() => setOpen(false)}
          className={cn(
            "rounded-lg px-3 py-2 text-center text-xs font-medium text-muted-foreground",
            "transition-colors hover:bg-accent hover:text-foreground",
          )}
        >
          View all notifications
        </Link>
      </PopoverContent>
    </Popover>
  );
}
