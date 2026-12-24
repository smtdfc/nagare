import { ChatInput, ChatInputSubmission } from "@/components/chat-input";
import { ChatHILApprovalMessage } from "@/components/chat-hil-approval-message";
import { ChatView } from "@/components/chat-view";
import { MessageScrollerProvider } from "@/components/ui/message-scroller";
import { useSessionChat } from "@/hooks/use-session-chat";
import { getErrorMessage } from "@/lib/error";
import { queryClient } from "@/lib/query-client";
import { sessionQuery, sessionsQuery, useSession } from "@/queries/session";
import { chatStreamManager } from "@/services/chat-stream-manager";
import { SessionService } from "@/services/session";
import { ModelData } from "@/types/model";
import type { Session } from "@nagare-app/dtos";
import { Link, createFileRoute } from "@tanstack/react-router";
import {
  Loader2Icon,
  OctagonXIcon,
  RotateCwIcon,
  ShrinkIcon,
} from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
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
  const chat = useSessionChat(id);
  const { messages } = chat;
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
  const compactingWasRef = useRef(false);
  const [decidedApprovals, setDecidedApprovals] = useState<
    Record<string, boolean>
  >({});
  const [compactOpen, setCompactOpen] = useState(false);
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

  const handleSubmit = (data: ChatInputSubmission) => {
    void (async () => {
      try {
        if (data.modelData) {
          await applyModel(data.modelData);
        }
        await chat.send(data.text, data.resourceIds);
      } catch (error) {
        toast.add({
          type: "error",
          description: getErrorMessage(error),
          priority: "high",
        });
      }
    })();
  };

  const loadOlderHistory = useCallback(async () => {
    try {
      await chat.loadOlder();
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    }
  }, [chat.loadOlder]);

  const handleCancel = async () => {
    try {
      await chat.cancel();
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    }
  };

  const handleCompact = async () => {
    try {
      await chat.compact();
      setCompactOpen(false);
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    }
  };

  useEffect(() => {
    if (!pendingMessage || flushed.current) return;
    flushed.current = true;
    void (async () => {
      try {
        await chat.ready;
        await applyModel(pendingMessage.modelData);
        await chat.send(pendingMessage.text, pendingMessage.resourceIds);
        queryClient.removeQueries({ queryKey: ["conversation", id] });
      } catch (error) {
        flushed.current = false;
        console.error("Failed to send pending message", error);
      }
    })();
  }, [id, pendingMessage, applyModel, chat.ready, chat.send]);

  useEffect(() => {
    const handler = () => {
      if (
        messages.length > compactKeepRecentMessages &&
        !chat.isStreaming &&
        !chat.isSending &&
        !chat.isCompacting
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
  }, [messages.length, chat.isStreaming, chat.isSending, chat.isCompacting]);

  useEffect(() => {
    if (compactingWasRef.current && !chat.isCompacting) {
      if (chat.lastError) {
        toast.add({
          type: "error",
          description: chat.lastError,
          priority: "high",
        });
      } else {
        toast.add({
          type: "success",
          description: "Conversation compacted.",
          priority: "high",
        });
      }
      void chatStreamManager.reconcile(id, true);
    }
    compactingWasRef.current = chat.isCompacting;
  }, [chat.isCompacting, chat.lastError, id]);

  const pinnedApprovalIDs = useMemo(() => {
    const ids = new Set<string>();
    for (let i = messages.length - 1; i >= 0; i--) {
      const message = messages[i];
      if (message.type !== "HumanApprovalRequest") continue;
      if (
        !(message.request_id in decidedApprovals) &&
        (chat.isStreaming || i >= messages.length - 3)
      ) {
        ids.add(message.id);
      }
      break;
    }
    return ids;
  }, [messages, decidedApprovals, chat.isStreaming]);

  const pendingApprovals = messages.flatMap((message) =>
    message.type === "HumanApprovalRequest" && pinnedApprovalIDs.has(message.id)
      ? [message]
      : [],
  );

  const loadError =
    sessionError ??
    (!chat.initialized && chat.lastError ? chat.lastError : null);
  const handleRetry = () => {
    setIsRetrying(true);
    void (async () => {
      try {
        await Promise.allSettled([refetchSession(), chat.reload()]);
      } finally {
        setIsRetrying(false);
      }
    })();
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
            isStreaming={chat.isStreaming}
            onScrollToStart={loadOlderHistory}
            approvalDecisions={decidedApprovals}
            pinnedApprovalIDs={pinnedApprovalIDs}
            onApprovalDecision={(requestID, approved) =>
              setDecidedApprovals((current) => ({
                ...current,
                [requestID]: approved,
              }))
            }
          />
        </div>

        <div className="shrink-0 p-8 pt-0">
          {pendingApprovals.length > 0 ? (
            <div className="mb-3 flex flex-col gap-2">
              {pendingApprovals.map((message) => (
                <ChatHILApprovalMessage
                  key={message.id}
                  sessionID={id}
                  requestID={message.request_id}
                  prompt={message.prompt}
                  onDecision={(approved) =>
                    setDecidedApprovals((current) => ({
                      ...current,
                      [message.request_id]: approved,
                    }))
                  }
                />
              ))}
            </div>
          ) : null}

          <ChatComposer
            key={id}
            onSubmit={handleSubmit}
            onCancel={handleCancel}
            onModelChange={handleModelChange}
            disabled={chat.isSending || chat.isStreaming}
            isStreaming={chat.isStreaming}
            isCancelling={chat.isCancelling}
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
            if (!open && !chat.isCompacting) setCompactOpen(false);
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
              <AlertDialogCancel disabled={chat.isCompacting}>
                Cancel
              </AlertDialogCancel>
              <Button
                disabled={chat.isCompacting}
                onClick={() => void handleCompact()}
              >
                {chat.isCompacting ? (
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
