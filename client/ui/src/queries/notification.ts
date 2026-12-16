import {
  NotificationService,
  type NotificationListParams,
} from "@/services/notification";
import { queryOptions, useQuery } from "@tanstack/react-query";

export const notificationsQuery = (params: NotificationListParams) =>
  queryOptions({
    queryKey: ["notifications", "list", params],
    queryFn: () => NotificationService.list(params),
  });

export function useNotifications(params: NotificationListParams) {
  return useQuery(notificationsQuery(params));
}

export const unreadNotificationCountQuery = queryOptions({
  queryKey: ["notifications", "unread-count"],
  queryFn: () => NotificationService.unreadCount(),
});

export function useUnreadNotificationCount() {
  return useQuery({
    ...unreadNotificationCountQuery,
    refetchInterval: 30_000,
  });
}
