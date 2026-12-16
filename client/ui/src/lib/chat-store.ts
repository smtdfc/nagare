import { create } from "zustand";
import type { GetConversationSnapshotResponse } from "@nagare-app/dtos";

import type { ConversationMessage } from "@/types/conversation-message";

export interface SessionChatState {
  messages: ConversationMessage[];
  invokeID: string;
  activeKind: string | null;
  isStreaming: boolean;
  isSending: boolean;
  isCancelling: boolean;
  isCompacting: boolean;
  lastSeq: number;
  lastStreamDeltaID: string;
  initialized: boolean;
  lastError: string | null;
}

export type LiveChunkOutcome = "applied" | "ignored" | "gap";

const terminalTypes: ReadonlySet<ConversationMessage["type"]> = new Set([
  "AgentEnded",
  "AgentInvocationError",
  "ResponseFailed",
]);

function emptySessionState(): SessionChatState {
  return {
    messages: [],
    invokeID: "",
    activeKind: null,
    isStreaming: false,
    isSending: false,
    isCancelling: false,
    isCompacting: false,
    lastSeq: 0,
    lastStreamDeltaID: "",
    initialized: false,
    lastError: null,
  };
}

function isStreamable(message: ConversationMessage): boolean {
  return (
    (message.type === "text" && message.role === "agent") ||
    message.type === "Reasoning"
  );
}

function sameStream(
  a: ConversationMessage,
  b: ConversationMessage,
): boolean {
  if (a.type !== b.type || a.invoke_id !== b.invoke_id) {
    return false;
  }
  if (a.type === "text" && b.type === "text") {
    return a.role === b.role;
  }
  return true;
}

function appendDelta(
  messages: ConversationMessage[],
  message: ConversationMessage,
): ConversationMessage[] {
  const last = messages[messages.length - 1];
  if (last && last.id !== message.id && sameStream(last, message)) {
    const merged = { ...last } as ConversationMessage;
    if (merged.type === "text" && last.type === "text") {
      merged.content = last.content + (message as typeof last).content;
    } else if (merged.type === "Reasoning" && last.type === "Reasoning") {
      merged.content = last.content + (message as typeof last).content;
    }
    return [...messages.slice(0, -1), merged];
  }
  if (messages.some((item) => item.id === message.id)) {
    return messages;
  }
  return [...messages, message];
}

function appendComplete(
  messages: ConversationMessage[],
  message: ConversationMessage,
): ConversationMessage[] {
  if (messages.some((item) => item.id === message.id)) {
    return messages;
  }
  if (isStreamable(message)) {
    // A persisted complete replaces the live-assembled bubble for the same
    // stream wherever it sits; the bubble's id differs from the complete
    // row's id, so id dedupe alone would leave both copies visible.
    for (let i = messages.length - 1; i >= 0; i--) {
      const candidate = messages[i];
      if (!isStreamable(candidate)) continue;
      const invokeMatches =
        candidate.invoke_id === message.invoke_id ||
        (message.invoke_id === "" && i === messages.length - 1);
      if (
        invokeMatches &&
        candidate.type === message.type &&
        (candidate.type !== "text" ||
          (message.type === "text" && candidate.role === message.role))
      ) {
        const next = [...messages];
        next[i] = message;
        return next;
      }
      break;
    }
  }
  return [...messages, message];
}

function terminalPatch(
  message: ConversationMessage,
): Partial<SessionChatState> | null {
  if (message.type === "AgentStarted") {
    return { invokeID: message.invoke_id, isStreaming: true };
  }
  if (!terminalTypes.has(message.type)) {
    return null;
  }
  let lastError: string | null = null;
  if (message.type === "AgentEnded") {
    lastError = message.is_success ? null : message.error;
  } else if (
    message.type === "AgentInvocationError" ||
    message.type === "ResponseFailed"
  ) {
    lastError = message.error;
  }
  return {
    invokeID: "",
    activeKind: null,
    isStreaming: false,
    isSending: false,
    isCancelling: false,
    isCompacting: false,
    lastError,
  };
}

interface ChatStore {
  sessions: Record<string, SessionChatState>;
  ensureSession: (sessionID: string) => void;
  releaseSession: (sessionID: string) => void;
  hydrateSnapshot: (
    sessionID: string,
    snapshot: GetConversationSnapshotResponse,
  ) => void;
  applySnapshotTail: (
    sessionID: string,
    snapshot: GetConversationSnapshotResponse,
  ) => void;
  applyLiveChunk: (
    sessionID: string,
    message: ConversationMessage,
    seq: number,
  ) => LiveChunkOutcome;
  beginInvoke: (sessionID: string, invokeID: string, kind?: string) => void;
  markTerminal: (sessionID: string, error?: string | null) => void;
  setOlderMessages: (
    sessionID: string,
    older: ConversationMessage[],
  ) => void;
  setSending: (sessionID: string, value: boolean) => void;
  setCancelling: (sessionID: string, value: boolean) => void;
  setCompacting: (sessionID: string, value: boolean) => void;
  setError: (sessionID: string, error: string | null) => void;
}

export const useChatStore = create<ChatStore>()((set, get) => {
  const patch = (sessionID: string, partial: Partial<SessionChatState>) =>
    set((state) => ({
      sessions: {
        ...state.sessions,
        [sessionID]: {
          ...(state.sessions[sessionID] ?? emptySessionState()),
          ...partial,
        },
      },
    }));

  return {
    sessions: {},

    ensureSession: (sessionID) => {
      if (!get().sessions[sessionID]) {
        patch(sessionID, {});
      }
    },

    releaseSession: (sessionID) =>
      set((state) => {
        const sessions = { ...state.sessions };
        delete sessions[sessionID];
        return { sessions };
      }),

    hydrateSnapshot: (sessionID, snapshot) => {
      const current = get().sessions[sessionID] ?? emptySessionState();
      const active = snapshot.active_invocation;
      patch(sessionID, {
        messages: snapshot.messages as ConversationMessage[],
        initialized: true,
        lastError: null,
        invokeID: active?.invoke_id ?? "",
        activeKind: active?.kind ?? null,
        isStreaming: active !== null,
        isCompacting: active?.kind === "compaction",
        lastSeq: active ? active.last_seq : current.lastSeq,
      });
    },

    applySnapshotTail: (sessionID, snapshot) => {
      const current = get().sessions[sessionID] ?? emptySessionState();
      let messages = current.messages;
      for (const raw of snapshot.messages) {
        messages = appendComplete(messages, raw as ConversationMessage);
      }
      const active = snapshot.active_invocation;
      patch(sessionID, {
        messages,
        initialized: true,
        lastError: null,
        invokeID: active?.invoke_id ?? current.invokeID,
        activeKind: active?.kind ?? current.activeKind,
        isStreaming: active ? true : current.isStreaming,
        lastSeq: active ? active.last_seq : current.lastSeq,
      });
    },

    applyLiveChunk: (sessionID, message, seq) => {
      const slice = get().sessions[sessionID];
      if (!slice) {
        return "ignored";
      }

      if (seq > 0) {
        if (seq <= slice.lastSeq) {
          return "ignored";
        }
        if (seq > slice.lastSeq + 1) {
          return "gap";
        }
      }

      // Deltas carry no seq, so a duplicated delivery (double handler,
      // replay) would silently double-append; drop exact repeats.
      if (
        seq === 0 &&
        isStreamable(message) &&
        message.id === slice.lastStreamDeltaID
      ) {
        return "ignored";
      }

      let messages = slice.messages;
      if (seq === 0 && isStreamable(message)) {
        messages = appendDelta(messages, message);
      } else {
        messages = appendComplete(messages, message);
      }

      patch(sessionID, {
        messages,
        lastSeq: seq > 0 ? seq : slice.lastSeq,
        lastStreamDeltaID:
          seq === 0 && isStreamable(message)
            ? message.id
            : slice.lastStreamDeltaID,
        ...terminalPatch(message),
      });
      return "applied";
    },

    beginInvoke: (sessionID, invokeID, kind = "chat") => {
      const current = get().sessions[sessionID] ?? emptySessionState();
      patch(sessionID, {
        invokeID,
        activeKind: kind,
        isStreaming: true,
        isSending: false,
        isCancelling: false,
        lastError: null,
        lastSeq: current.invokeID === invokeID ? current.lastSeq : 0,
      });
    },

    markTerminal: (sessionID, error = null) =>
      patch(sessionID, {
        invokeID: "",
        activeKind: null,
        isStreaming: false,
        isSending: false,
        isCancelling: false,
        isCompacting: false,
        lastError: error,
      }),

    setOlderMessages: (sessionID, older) => {
      const current = get().sessions[sessionID] ?? emptySessionState();
      const seen = new Set(current.messages.map((message) => message.id));
      patch(sessionID, {
        messages: [
          ...older.filter((message) => !seen.has(message.id)),
          ...current.messages,
        ],
      });
    },

    setSending: (sessionID, value) => patch(sessionID, { isSending: value }),
    setCancelling: (sessionID, value) =>
      patch(sessionID, { isCancelling: value }),
    setCompacting: (sessionID, value) =>
      patch(sessionID, { isCompacting: value }),
    setError: (sessionID, error) => patch(sessionID, { lastError: error }),
  };
});
