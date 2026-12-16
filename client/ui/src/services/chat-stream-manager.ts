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

import { useChatStore } from "@/lib/chat-store";
import { getErrorMessage } from "@/lib/error";
import { getWebsocketInstance, WebSocketHelper } from "@/lib/websocket";
import { SessionService } from "@/services/session";
import type { ConversationMessage } from "@/types/conversation-message";

interface TrackedSession {
  refCount: number;
  listening: boolean;
}

class ChatStreamManager {
  private socket: WebSocketHelper | null = null;
  private started = false;
  private startPromise: Promise<void> | null = null;
  private tracked = new Map<string, TrackedSession>();
  private reconciling = new Set<string>();

  private handleSocketMessage = (
    payload: Payload<ConversationMessagePayload>,
  ) => {
    const { message, session_id: sessionID, seq } = payload.data;
    if (!sessionID) return;

    const outcome = useChatStore
      .getState()
      .applyLiveChunk(
        sessionID,
        message as ConversationMessage,
        seq ?? 0,
      );
    if (outcome === "gap") {
      void this.reconcile(sessionID);
    }
  };

  private async ensureStarted() {
    if (this.started) return;
    if (!this.startPromise) {
      this.startPromise = (async () => {
        this.socket = await getWebsocketInstance();
        this.socket.on(ConversationMessageEvent, this.handleSocketMessage);
        this.socket.onReconnect(async () => {
          for (const sessionID of this.tracked.keys()) {
            await this.listen(sessionID).catch(() => undefined);
            await this.reconcile(sessionID).catch(() => undefined);
          }
        });
        this.started = true;
      })();
    }
    await this.startPromise;
  }

  private async listen(sessionID: string) {
    if (!this.socket) return;
    await this.socket.request<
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

  private async unlisten(sessionID: string) {
    if (!this.socket) return;
    await this.socket.request<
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

  async attach(sessionID: string): Promise<void> {
    useChatStore.getState().ensureSession(sessionID);

    const entry = this.tracked.get(sessionID) ?? {
      refCount: 0,
      listening: false,
    };
    entry.refCount += 1;
    this.tracked.set(sessionID, entry);

    await this.ensureStarted();

    if (!entry.listening) {
      await this.listen(sessionID);
      entry.listening = true;
      if (entry.refCount === 0) {
        entry.listening = false;
        await this.unlisten(sessionID).catch(() => undefined);
        return;
      }
    }

    void this.reconcile(sessionID);
  }

  async detach(sessionID: string): Promise<void> {
    const entry = this.tracked.get(sessionID);
    if (!entry) return;

    entry.refCount = Math.max(0, entry.refCount - 1);
    if (entry.refCount === 0 && entry.listening) {
      entry.listening = false;
      await this.unlisten(sessionID).catch(() => undefined);
    }
  }

  async release(sessionID: string): Promise<void> {
    const entry = this.tracked.get(sessionID);
    if (entry?.listening) {
      await this.unlisten(sessionID).catch(() => undefined);
    }
    this.tracked.delete(sessionID);
    useChatStore.getState().releaseSession(sessionID);
  }

  async reconcile(sessionID: string, force = false): Promise<void> {
    if (this.reconciling.has(sessionID)) return;
    this.reconciling.add(sessionID);

    const store = useChatStore.getState();
    try {
      const slice = store.sessions[sessionID];
      if (!slice?.initialized || force) {
        const snapshot = await SessionService.getSnapshot(sessionID);
        store.hydrateSnapshot(sessionID, snapshot);
        return;
      }

      const tail = await SessionService.getSnapshot(
        sessionID,
        slice.lastSeq,
      );
      store.applySnapshotTail(sessionID, tail);

      if (!tail.active_invocation) {
        const full = await SessionService.getSnapshot(sessionID);
        store.hydrateSnapshot(sessionID, full);
      }
    } catch (error) {
      const current = useChatStore.getState().sessions[sessionID];
      if (current && !current.initialized) {
        useChatStore
          .getState()
          .setError(sessionID, getErrorMessage(error));
      }
    } finally {
      this.reconciling.delete(sessionID);
    }
  }
}

export const chatStreamManager = new ChatStreamManager();
