import { ChatInput, ChatInputSubmission } from "@/components/chat-input";
import { ChatView } from "@/components/chat-view";
import { MessageScrollerProvider } from "@/components/ui/message-scroller";
import { useConversation } from "@/hooks/use-conversation";
import { getErrorMessage } from "@/lib/error";
import { queryClient } from "@/lib/query-client";
import { sessionQuery, sessionsQuery, useSession } from "@/queries/session";
import {
  ConversationStream,
  ConversationSubscription,
} from "@/services/conversation-stream";
import { SessionService } from "@/services/session";
import { ConversationMessage } from "@/types/conversation-message";
import { ModelData } from "@/types/model";
import type { Session } from "@nagare-app/dtos";
import { Link, createFileRoute } from "@tanstack/react-router";
import {
  Loader2Icon,
  OctagonXIcon,
  RotateCwIcon,
  ShrinkIcon,
} from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";

const compactKeepRecentMessages = 10;

const historyPageSize = 50;

export const Route = createFileRoute("/(dashboard)/conversation/$id")({
  component: RouteComponent,
});

function ChatComposer({
  disabled,
  isStreaming,
  isCancelling,
  modelData,
  onSubmit,
  onCancel,
  onModelChange,
}: {
  disabled: boolean;
  isStreaming: boolean;
  isCancelling: boolean;
  modelData: ModelData;
  onSubmit: (data: ChatInputSubmission) => void;
  onCancel: () => void;
  onModelChange: (modelData: ModelData) => void;
}) {
  const [prompt, setPrompt] = useState("");

  return (
    <ChatInput
      value={prompt}
      onValueChange={setPrompt}
      onSubmit={onSubmit}
      onCancel={onCancel}
      onModelChange={onModelChange}
      disabled={disabled}
      isStreaming={isStreaming}
      isCancelling={isCancelling}
      modelData={modelData}
    />
  );
}

function RouteComponent() {
  const { id } = Route.useParams();
  const { messages, addMessage, setMessages } = useConversation();
  const {
    data: session,
    error: sessionError,
    isFetching: isFetchingSession,
    refetch: refetchSession,
  } = useSession(id);
  const pendingMessage = queryClient.getQueryData<ChatInputSubmission>([
    "conversation",
    id,
  ]);
  const flushed = useRef(false);
  const sending = useRef(false);
  const compactingRef = useRef(false);
  const loadingOlderRef = useRef(false);
  const hasMoreOlderRef = useRef(true);
  const stream = useRef<ConversationSubscription | null>(null);
  const activeInvokeRef = useRef("");
  const lastSeqRef = useRef(0);
  const loadedOlderRef = useRef(false);
  const [invokeID, setInvokeID] = useState("");
  const [isSending, setIsSending] = useState(false);
  const [isStreaming, setIsStreaming] = useState(false);
  const [isCancelling, setIsCancelling] = useState(false);
  const [compactOpen, setCompactOpen] = useState(false);
  const [isCompacting, setIsCompacting] = useState(false);
  const [historyError, setHistoryError] = useState<unknown>(null);
  const [historyAttempt, setHistoryAttempt] = useState(0);
  const [isRetrying, setIsRetrying] = useState(false);

  const applyModel = useCallback(
    async (modelData: ModelData) => {
      if (!modelData.model || !modelData.provider) return;

      const current = queryClient.getQueryData<Session>(
        sessionQuery(id).queryKey,
      );
      if (
        current?.current_model === modelData.model &&
        current?.current_provider_id === modelData.provider
      ) {
        return;
      }

      const updated = await SessionService.switchModel(
        id,
        modelData.provider,
        modelData.model,
      );
      queryClient.setQueryData(sessionQuery(id).queryKey, updated);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (currentList = []) =>
          currentList.map((item) => (item.id === updated.id ? updated : item)),
      );
    },
    [id],
  );

  const appendSnapshotMessages = useCallback(
    (incoming: ConversationMessage[]) => {
      if (incoming.length === 0) return;
      setMessages((current) => {
        const seen = new Set(current.map((message) => message.id));
        const fresh = incoming.filter((message) => !seen.has(message.id));
        return fresh.length > 0 ? [...current, ...fresh] : current;
      });
    },
    [setMessages],
  );

  const handleModelChange = useCallback(
    (modelData: ModelData) => {
      void applyModel(modelData).catch((error) => {
        toast.add({
          type: "error",
          description: getErrorMessage(error),
          priority: "high",
        });
      });
    },
    [applyModel],
  );

  const sendText = async (text: string, modelData?: ModelData) => {
    if (sending.current || isStreaming || text.trim().length === 0) return;
    sending.current = true;
    setIsSending(true);
    setIsStreaming(true);
    try {
      await stream.current?.ready;
      if (modelData) {
        await applyModel(modelData);
      }
      const response = await SessionService.sendMessage(id, {
        text: text.trim(),
      });
      setInvokeID(response.invoke_id);
      activeInvokeRef.current = response.invoke_id;
      lastSeqRef.current = 0;
    } catch (error) {
      setIsStreaming(false);
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
      throw error;
    } finally {
      sending.current = false;
      setIsSending(false);
    }
  };

  const handleSubmit = (data: ChatInputSubmission) => {
    void sendText(data.text, data.modelData);
  };

  const reloadHistory = useCallback(async () => {
    try {
      const history = await SessionService.getHistory(id);
      hasMoreOlderRef.current = history.length >= historyPageSize;
      setMessages(history);
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    }
  }, [id, setMessages]);

  const loadOlderHistory = useCallback(async () => {
    if (loadingOlderRef.current || !hasMoreOlderRef.current) return;

    const oldest = messages[0];
    if (!oldest) return;

    loadingOlderRef.current = true;
    try {
      const older = await SessionService.getHistory(id, oldest.id);
      if (older.length < historyPageSize) {
        hasMoreOlderRef.current = false;
      }
      if (older.length > 0) {
        loadedOlderRef.current = true;
        setMessages((current) => {
          const seen = new Set(current.map((message) => message.id));
          return [
            ...older.filter((message) => !seen.has(message.id)),
            ...current,
          ];
        });
      }
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      loadingOlderRef.current = false;
    }
  }, [id, messages]);

  const handleCancel = async () => {
    if (!invokeID || isCancelling) return;

    setIsCancelling(true);
    try {
      await SessionService.cancelInvocation(id, invokeID);
      setInvokeID("");
      setIsStreaming(false);
      if (compactingRef.current) {
        compactingRef.current = false;
        setIsCompacting(false);
        void reloadHistory();
      }
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsCancelling(false);
    }
  };

  const handleCompact = async () => {
    setIsCompacting(true);
    compactingRef.current = true;
    try {
      const result = await SessionService.compactSession(id);
      setInvokeID(result.invoke_id);
      setIsStreaming(true);
      setCompactOpen(false);
    } catch (error) {
      compactingRef.current = false;
      setIsCompacting(false);
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    }
  };

  const onStream = useCallback(
    (
      message: ConversationMessage,
      meta?: { sessionId: string; seq: number },
    ) => {
      if (meta && meta.seq > lastSeqRef.current) {
        lastSeqRef.current = meta.seq;
      }
      if (message.type === "AgentStarted") {
        setInvokeID(message.invoke_id);
        activeInvokeRef.current = message.invoke_id;
        setIsStreaming(true);
      } else if (
        message.type === "AgentEnded" ||
        message.type === "AgentInvocationError" ||
        message.type === "ResponseFailed"
      ) {
        setInvokeID("");
        setIsStreaming(false);
        if (compactingRef.current) {
          compactingRef.current = false;
          setIsCompacting(false);
          if (message.type === "AgentEnded" && message.is_success) {
            toast.add({
              type: "success",
              description: "Conversation compacted.",
              priority: "high",
            });
          } else {
            toast.add({
              type: "error",
              description: message.error,
              priority: "high",
            });
          }
          void reloadHistory();
        }
      }
      addMessage(message);
    },
    [addMessage, reloadHistory],
  );

  useEffect(() => {
    let disposed = false;

    const subscription = ConversationStream.subscribe(id, (message) => {
      if (!disposed) onStream(message);
    });
    stream.current = subscription;

    const flushPending = async () => {
      if (disposed) return;

      const pending = queryClient.getQueryData<ChatInputSubmission>([
        "conversation",
        id,
      ]);
      if (!pending || flushed.current) return;

      flushed.current = true;
      setIsSending(true);
      setIsStreaming(true);
      try {
        await applyModel(pending.modelData);
        const response = await SessionService.sendMessage(id, {
          text: pending.text,
        });
        setInvokeID(response.invoke_id);
        activeInvokeRef.current = response.invoke_id;
        lastSeqRef.current = 0;
        queryClient.removeQueries({ queryKey: ["conversation", id] });
      } catch (error) {
        flushed.current = false;
        setIsStreaming(false);
        console.error("Failed to send pending message", error);
      } finally {
        setIsSending(false);
      }
    };

    void subscription.ready.then(flushPending).catch((error) => {
      if (!disposed) console.error("Failed to listen conversation", error);
    });

    return () => {
      disposed = true;
      stream.current = null;
      void subscription.close().catch((error) => {
        console.error("Failed to stop listening conversation", error);
      });
    };
  }, [id, onStream, applyModel]);

  useEffect(() => {
    const handler = () => {
      if (
        messages.length > compactKeepRecentMessages &&
        !isStreaming &&
        !isSending &&
        !isCompacting
      ) {
        setCompactOpen(true);
      } else {
        toast.add({
          type: "info",
          description:
            messages.length > compactKeepRecentMessages
              ? "Cannot compact while a response is in progress."
              : "Nothing to compact yet.",
          priority: "high",
        });
      }
    };
    window.addEventListener("nagare:compact-conversation", handler);
    return () =>
      window.removeEventListener("nagare:compact-conversation", handler);
  }, [messages.length, isStreaming, isSending, isCompacting]);

  useEffect(() => {
    setMessages([]);
    setIsSending(false);
    setIsStreaming(false);
    setIsCancelling(false);
    setHistoryError(null);
    setIsCompacting(false);
    setCompactOpen(false);
    compactingRef.current = false;
    activeInvokeRef.current = "";
    lastSeqRef.current = 0;
    loadedOlderRef.current = false;
    loadingOlderRef.current = false;
    hasMoreOlderRef.current = true;
    flushed.current = false;
    sending.current = false;
    setInvokeID("");
  }, [id, setMessages]);

  useEffect(() => {
    let cancelled = false;

    void SessionService.getHistory(id)
      .then((history) => {
        if (cancelled) return;
        hasMoreOlderRef.current = history.length >= historyPageSize;
        setHistoryError(null);
        setIsRetrying(false);
        setMessages((current) => {
          const seen = new Set(current.map((message) => message.id));
          return [
            ...history.filter((message) => !seen.has(message.id)),
            ...current,
          ];
        });
        void SessionService.getSnapshot(id)
          .then((snapshot) => {
            if (cancelled) return;
            appendSnapshotMessages(snapshot.messages as ConversationMessage[]);
            if (snapshot.active_invocation) {
              activeInvokeRef.current = snapshot.active_invocation.invoke_id;
              lastSeqRef.current = snapshot.active_invocation.last_seq;
              setInvokeID(snapshot.active_invocation.invoke_id);
              setIsStreaming(true);
            }
          })
          .catch(() => undefined);
      })
      .catch((error) => {
        if (cancelled) return;
        setHistoryError(error);
        setIsRetrying(false);
      });

    return () => {
      cancelled = true;
    };
  }, [id, setMessages, historyAttempt]);

  useEffect(() => {
    if (!invokeID || !isStreaming) return;

    let cancelled = false;
    const poll = async () => {
      if (compactingRef.current) return;
      try {
        const snapshot = await SessionService.getSnapshot(
          id,
          lastSeqRef.current,
        );
        if (cancelled) return;

        const liveStreamed = (message: ConversationMessage) =>
          message.type === "Reasoning" ||
          (message.type === "text" && message.role === "agent");

        if (snapshot.active_invocation) {
          if (
            snapshot.active_invocation.invoke_id !== activeInvokeRef.current
          ) {
            activeInvokeRef.current = snapshot.active_invocation.invoke_id;
            setInvokeID(snapshot.active_invocation.invoke_id);
          }
          lastSeqRef.current = snapshot.active_invocation.last_seq;
          appendSnapshotMessages(
            (snapshot.messages as ConversationMessage[]).filter(
              (message) => !liveStreamed(message),
            ),
          );
          return;
        }

        appendSnapshotMessages(
          (snapshot.messages as ConversationMessage[]).filter(
            (message) => !liveStreamed(message),
          ),
        );
        if (!loadedOlderRef.current) {
          const full = await SessionService.getSnapshot(id);
          if (!cancelled) {
            setMessages(full.messages as ConversationMessage[]);
          }
        }
        activeInvokeRef.current = "";
        lastSeqRef.current = 0;
        setInvokeID("");
        setIsStreaming(false);
        sending.current = false;
      } catch {
        // Keep polling; the next tick retries the snapshot fetch.
      }
    };

    const timer = setInterval(() => void poll(), 2000);
    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [id, invokeID, isStreaming, appendSnapshotMessages, setMessages]);

  const loadError = sessionError ?? historyError;
  const handleRetry = () => {
    setIsRetrying(true);
    setHistoryError(null);
    setHistoryAttempt((attempt) => attempt + 1);
    void refetchSession();
  };

  if (loadError) {
    return (
      <div className="flex h-dvh w-full items-center justify-center p-6">
        <div className="flex max-w-sm flex-col items-center gap-3 text-center">
          <OctagonXIcon className="size-8 text-destructive" />
          <h3 className="text-base font-semibold">
            Failed to load conversation
          </h3>
          <p className="text-sm text-muted-foreground">
            {getErrorMessage(loadError)}
          </p>
          <div className="mt-2 flex gap-2">
            <Button
              onClick={handleRetry}
              disabled={isRetrying || isFetchingSession}
            >
              {isRetrying || isFetchingSession ? (
                <Loader2Icon className="animate-spin" />
              ) : (
                <RotateCwIcon />
              )}
              Retry
            </Button>
            <Button variant="outline" render={<Link to="/" />}>
              Go to chats
            </Button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <MessageScrollerProvider autoScroll>
      <div className="relative flex h-dvh w-full flex-col overflow-hidden">
        <div className="relative min-h-0 flex-1 overflow-hidden">
          <ChatView
            messages={messages}
            sessionID={id}
            isStreaming={isStreaming}
            onScrollToStart={loadOlderHistory}
          />
        </div>

        <div className="shrink-0 p-8 pt-0">
          <ChatComposer
            key={id}
            onSubmit={handleSubmit}
            onCancel={handleCancel}
            onModelChange={handleModelChange}
            disabled={isSending || isStreaming}
            isStreaming={isStreaming && invokeID !== ""}
            isCancelling={isCancelling}
            modelData={
              pendingMessage?.modelData ?? {
                model: session?.current_model ?? "",
                provider: session?.current_provider_id ?? "",
              }
            }
          />
        </div>

        <AlertDialog
          open={compactOpen}
          onOpenChange={(open) => {
            if (!open && !isCompacting) setCompactOpen(false);
          }}
        >
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>Compact conversation?</AlertDialogTitle>
              <AlertDialogDescription>
                Older messages will be replaced by a summary generated with the
                summary model (or this session's model). The most recent
                messages are kept unchanged.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel disabled={isCompacting}>
                Cancel
              </AlertDialogCancel>
              <Button
                disabled={isCompacting}
                onClick={() => void handleCompact()}
              >
                {isCompacting ? (
                  <Loader2Icon className="animate-spin" />
                ) : (
                  <ShrinkIcon />
                )}
                Compact
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </div>
    </MessageScrollerProvider>
  );
}
