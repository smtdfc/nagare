import {
  CircleAlertIcon,
  CircleCheckIcon,
  InfoIcon,
  Loader2Icon,
  OctagonXIcon,
  Trash2Icon,
} from "lucide-react";
import type { Notification } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function formatNotificationTime(value: string) {
  const date = new Date(value);
  const diffMs = Date.now() - date.getTime();
  const minutes = Math.floor(diffMs / 60_000);

  if (minutes < 1) {
    return "just now";
  }
  if (minutes < 60) {
    return `${minutes}m ago`;
  }
  const hours = Math.floor(minutes / 60);
  if (hours < 24) {
    return `${hours}h ago`;
  }
  const days = Math.floor(hours / 24);
  if (days < 7) {
    return `${days}d ago`;
  }
  return date.toLocaleDateString("en", {
    month: "short",
    day: "numeric",
    year: "numeric",
  });
}

function LevelIcon({ level }: { level: string }) {
  switch (level) {
    case "success":
      return <CircleCheckIcon className="size-4 text-emerald-500" />;
    case "warning":
      return <CircleAlertIcon className="size-4 text-amber-500" />;
    case "error":
      return <OctagonXIcon className="size-4 text-destructive" />;
    default:
      return <InfoIcon className="size-4 text-primary" />;
  }
}

export default function NotificationItem({
  notification,
  isDeleting = false,
  onOpen,
  onDelete,
}: {
  notification: Notification;
  isDeleting?: boolean;
  onOpen?: (notification: Notification) => void;
  onDelete?: (notification: Notification) => void;
}) {
  return (
    <div
      className={cn(
        "group flex items-start gap-3 rounded-lg px-3 py-2.5 transition-colors",
        onOpen && "cursor-pointer hover:bg-accent/70",
        !notification.is_read && "bg-accent/40",
      )}
      onClick={() => onOpen?.(notification)}
    >
      <span className="mt-0.5 shrink-0">
        <LevelIcon level={notification.level} />
      </span>
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <div className="flex items-center gap-2">
          <p
            className={cn(
              "truncate text-sm",
              notification.is_read ? "font-normal" : "font-medium",
            )}
          >
            {notification.title}
          </p>
          {!notification.is_read ? (
            <span className="size-1.5 shrink-0 rounded-full bg-primary" />
          ) : null}
        </div>
        {notification.body ? (
          <p className="line-clamp-2 text-xs break-words text-muted-foreground">
            {notification.body}
          </p>
        ) : null}
        <p className="text-[11px] text-muted-foreground">
          {notification.sender ? `${notification.sender} · ` : ""}
          {formatNotificationTime(notification.created_at)}
        </p>
      </div>
      {onDelete ? (
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label="Delete notification"
          className="shrink-0 opacity-0 transition-opacity group-hover:opacity-100"
          disabled={isDeleting}
          onClick={(event) => {
            event.stopPropagation();
            onDelete(notification);
          }}
        >
          {isDeleting ? (
            <Loader2Icon className="animate-spin" />
          ) : (
            <Trash2Icon />
          )}
        </Button>
      ) : null}
    </div>
  );
}
