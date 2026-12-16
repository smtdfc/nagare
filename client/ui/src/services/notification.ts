import { del, get, patch } from "@/lib/axios";
import {
  DeleteNotificationEndpoint,
  GetUnreadNotificationCountEndpoint,
  ListNotificationsEndpoint,
  ListNotificationsResponse,
  MarkAllNotificationsReadEndpoint,
  MarkAllNotificationsReadResponse,
  MarkNotificationReadEndpoint,
  Notification,
  UnreadNotificationCountResponse,
} from "@nagare-app/dtos";

export interface NotificationListParams {
  limit?: number;
  offset?: number;
  unreadOnly?: boolean;
}

export class NotificationService {
  static async list(
    params: NotificationListParams,
  ): Promise<Notification[]> {
    const resp = await get<ListNotificationsResponse>(
      ListNotificationsEndpoint,
      {
        params: {
          limit: params.limit,
          offset: params.offset,
          unread_only: params.unreadOnly ? "true" : undefined,
        },
      },
    );

    return resp.data.notifications.filter(
      (notification): notification is Notification => notification !== null,
    );
  }

  static async unreadCount() {
    const resp = await get<UnreadNotificationCountResponse>(
      GetUnreadNotificationCountEndpoint,
    );

    return resp.data.unread_count;
  }

  static async markRead(id: string) {
    await patch<undefined, Record<string, never>>(
      MarkNotificationReadEndpoint.replace(":id", id),
      undefined,
    );
  }

  static async markAllRead() {
    const resp = await patch<
      undefined,
      MarkAllNotificationsReadResponse
    >(MarkAllNotificationsReadEndpoint, undefined);

    return resp.data.updated;
  }

  static async delete(id: string) {
    await del(DeleteNotificationEndpoint.replace(":id", id));
  }
}
