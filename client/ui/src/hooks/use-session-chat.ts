import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { useChatStore } from "@/lib/chat-store";
import { chatStreamManager } from "@/services/chat-stream-manager";
import { SessionService } from "@/services/session";
import type { ConversationMessage } from "@/types/conversation-message";

const EMPTY_MESSAGES: ConversationMessage[] = [];
const HISTORY_PAGE_SIZE = 50;

const endTypes: ReadonlySet<ConversationMessage["type"]> = new Set([
  "AgentEnded",
  "AgentInvocationError",
  "ResponseFailed",
]);


function revealStep(remaining: number): number {
  return Math.min(200, Math.max(1, Math.ceil(remaining * 0.08)));
}

function streamContent(message: ConversationMessage): string | null {
  if (message.type === "text" && message.role === "agent") {
    return message.content;
  }
  if (message.type === "Reasoning") {
    return message.content;
  }
  return null;
}

export function useSessionChat(sessionID: string) {
  const slice = useChatStore((state) => state.sessions[sessionID]);
  const readyRef = useRef<Promise<void>>(Promise.resolve());
  const loadingOlderRef = useRef(false);
  const hasMoreOlderRef = useRef(true);

  useEffect(() => {
    hasMoreOlderRef.current = true;
    loadingOlderRef.current = false;
    const attaching = chatStreamManager.attach(sessionID);
    readyRef.current = attaching;
    return () => {
      void chatStreamManager.detach(sessionID);
    };
  }, [sessionID]);

  const messages = slice?.messages ?? EMPTY_MESSAGES;

  const target = useMemo(() => {
    for (let i = messages.length - 1; i >= 0; i--) {
      const candidate = messages[i];
      if (streamContent(candidate) === null) continue;
      const followedByBoundary = messages
        .slice(i + 1)
        .some((message) => !endTypes.has(message.type));
      return followedByBoundary ? null : candidate;
    }
    return null;
  }, [messages]);

  const targetRef = useRef<{ id: string; length: number }>({
    id: "",
    length: 0,
  });
  const revealedRef = useRef(0);
  const [revealed, setRevealed] = useState(0);

  const targetID = target?.id ?? "";
  const targetText = target ? (streamContent(target) ?? "") : "";
  const targetLength = targetText.length;

  useEffect(() => {
    if (!target) {
      targetRef.current = { id: "", length: 0 };
      if (revealedRef.current !== 0) {
        revealedRef.current = 0;
        setRevealed(0);
      }
      return;
    }

    if (targetRef.current.id !== target.id) {
      targetRef.current = { id: target.id, length: targetText.length };
      const first = revealStep(targetText.length);
      revealedRef.current = first;
      setRevealed(first);
      if (first >= targetText.length) return;
    } else {
      targetRef.current.length = targetText.length;
    }

    let raf = 0;
    const frame = () => {
      const remaining = targetRef.current.length - revealedRef.current;
      if (remaining <= 0) return;
      revealedRef.current += revealStep(remaining);
      setRevealed(revealedRef.current);
      if (revealedRef.current < targetRef.current.length) {
        raf = requestAnimationFrame(frame);
      }
    };
    raf = requestAnimationFrame(frame);
    return () => cancelAnimationFrame(raf);
  }, [target, targetID, targetLength, targetText]);

  const visibleMessages = useMemo(() => {
    if (!target) return messages;
    const shown = Math.min(revealed, targetText.length);
    if (shown >= targetText.length) return messages;
    return messages.map((message) =>
      message.id === target.id
        ? ({ ...message, content: targetText.slice(0, shown) } as ConversationMessage)
        : message,
    );
  }, [messages, target, targetText, revealed]);

  const send = useCallback(
    async (text: string, resourceIds: string[] = []) => {
      const store = useChatStore.getState();
      const current = store.sessions[sessionID];
      if (current?.isSending || current?.isStreaming) return;
      if (text.trim().length === 0 && resourceIds.length === 0) return;

      store.setSending(sessionID, true);
      try {
        const response = await SessionService.sendMessage(sessionID, {
          text: text.trim(),
          resource_ids: resourceIds.length > 0 ? resourceIds : undefined,
        });
        store.beginInvoke(sessionID, response.invoke_id);
      } catch (error) {
        store.setSending(sessionID, false);
        throw error;
      }
    },
    [sessionID],
  );

  const cancel = useCallback(async () => {
    const store = useChatStore.getState();
    const invokeID = store.sessions[sessionID]?.invokeID ?? "";
    if (!invokeID || store.sessions[sessionID]?.isCancelling) return;

    store.setCancelling(sessionID, true);
    try {
      await SessionService.cancelInvocation(sessionID, invokeID);
    } catch (error) {
      store.setCancelling(sessionID, false);
      throw error;
    }
  }, [sessionID]);

  const compact = useCallback(async () => {
    const store = useChatStore.getState();
    store.setCompacting(sessionID, true);
    try {
      const response = await SessionService.compactSession(sessionID);
      store.beginInvoke(sessionID, response.invoke_id, "compaction");
      store.setCompacting(sessionID, true);
    } catch (error) {
      store.setCompacting(sessionID, false);
      throw error;
    }
  }, [sessionID]);

  const loadOlder = useCallback(async () => {
    if (loadingOlderRef.current || !hasMoreOlderRef.current) return;

    const oldest = useChatStore.getState().sessions[sessionID]?.messages[0];
    if (!oldest) return;

    loadingOlderRef.current = true;
    try {
      const older = await SessionService.getHistory(sessionID, oldest.id);
      if (older.length < HISTORY_PAGE_SIZE) {
        hasMoreOlderRef.current = false;
      }
      if (older.length > 0) {
        useChatStore.getState().setOlderMessages(sessionID, older);
      }
    } finally {
      loadingOlderRef.current = false;
    }
  }, [sessionID]);

  const reload = useCallback(
    () => chatStreamManager.reconcile(sessionID, true),
    [sessionID],
  );

  return {
    ready: readyRef.current,
    messages: visibleMessages,
    invokeID: slice?.invokeID ?? "",
    activeKind: slice?.activeKind ?? null,
    isStreaming: slice?.isStreaming ?? false,
    isSending: slice?.isSending ?? false,
    isCancelling: slice?.isCancelling ?? false,
    isCompacting: slice?.isCompacting ?? false,
    initialized: slice?.initialized ?? false,
    lastError: slice?.lastError ?? null,
    send,
    cancel,
    compact,
    loadOlder,
    reload,
  };
}
