import {
  ConversationMessage as ConversationMessageEvent,
  ConversationMessagePayload,
  ListenConversation,
  ListenConversationError,
  ListenConversationErrorPayload,
  ListenConversationPayload,
  ListenConversationSuccess,
  Payload,
  UnlistenConversation,
  UnlistenConversationError,
  UnlistenConversationErrorPayload,
  UnlistenConversationPayload,
  UnlistenConversationSuccess,
} from "@nagare-app/dtos";
import { getWebsocketInstance, WebSocketHelper } from "@/lib/websocket";
import { ConversationMessage } from "@/types/conversation-message";

export interface ConversationChunkMeta {
  sessionId: string;
  seq: number;
}

export type ConversationMessageListener = (
  message: ConversationMessage,
  meta: ConversationChunkMeta,
) => void;

export interface ConversationSubscription {
  readonly ready: Promise<void>;
  close(): Promise<void>;
}

async function listen(socket: WebSocketHelper, sessionID: string) {
  await socket.request<
    ListenConversationPayload,
    void,
    ListenConversationErrorPayload
  >(
    ListenConversation,
    { session_id: sessionID },
    ListenConversationSuccess,
    ListenConversationError,
  );
}

async function unlisten(socket: WebSocketHelper, sessionID: string) {
  await socket.request<
    UnlistenConversationPayload,
    void,
    UnlistenConversationErrorPayload
  >(
    UnlistenConversation,
    { session_id: sessionID },
    UnlistenConversationSuccess,
    UnlistenConversationError,
  );
}

export class ConversationStream {
  static subscribe(
    sessionID: string,
    listener: ConversationMessageListener,
  ): ConversationSubscription {
    let closed = false;
    let release: (() => Promise<void>) | null = null;

    const ready = (async () => {
      const socket = await getWebsocketInstance();
      if (closed) return;

      const handleMessage = (payload: Payload<ConversationMessagePayload>) => {
        listener(payload.data.message as ConversationMessage, {
          sessionId: payload.data.session_id,
          seq: payload.data.seq,
        });
      };

      await listen(socket, sessionID);

      if (closed) {
        await unlisten(socket, sessionID);
        return;
      }

      socket.on(ConversationMessageEvent, handleMessage);

      // A reconnect opens a fresh server-side connection, so the room
      // subscription has to be replayed.
      const stopReconnect = socket.onReconnect(() => listen(socket, sessionID));

      release = async () => {
        socket.off(ConversationMessageEvent, handleMessage);
        stopReconnect();
        await unlisten(socket, sessionID);
      };
    })();

    return {
      ready,
      async close() {
        if (closed) return;
        closed = true;

        try {
          await ready;
        } catch {
          // The subscription never became ready, so there is nothing to release.
        }

        const stop = release;
        release = null;
        if (stop) await stop();
      },
    };
  }
}
