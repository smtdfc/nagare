import { memo, useEffect, useRef } from "react";
import { Loader2Icon } from "lucide-react";
import {
  isCronJobTriggerMessage,
  isFileMessage,
  isTextMessage,
  isUserFileMessage,
  isUserTextMessage,
} from "@/lib/conversation";
import { ConversationMessage } from "@/types/conversation-message";
import { ChatAgentMessage } from "./chat-agent-message";
import { ChatUserFileMessage } from "./chat-user-file-message";
import { ChatUserTextMessage } from "./chat-user-text-message";
import { Message, MessageContent } from "./ui/message";
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerViewport,
} from "./ui/message-scroller";
import { ChatCronjobTriggerMessage } from "./chat-cronjob-trigger";

type ChatViewProps = {
  messages: ConversationMessage[];
  sessionID?: string;
  isStreaming?: boolean;
  onScrollToStart?: () => void;
  approvalDecisions?: Record<string, boolean>;
  onApprovalDecision?: (requestID: string, approved: boolean) => void;
  pinnedApprovalIDs?: Set<string>;
};

const NO_PINNED_APPROVALS = new Set<string>();

function awaitingModelOutput(messages: ConversationMessage[]): boolean {
  const last = messages[messages.length - 1];
  if (!last) return true;

  switch (last.type) {
    case "AgentStarted":
    case "ToolCallResult":
      return true;
    case "text":
      return isUserTextMessage(last);
    case "File":
      return isUserFileMessage(last);
    default:
      return false;
  }
}

export const ChatView = memo(function ChatView({
  messages,
  sessionID,
  isStreaming = false,
  onScrollToStart,
  approvalDecisions,
  onApprovalDecision,
  pinnedApprovalIDs = NO_PINNED_APPROVALS,
}: ChatViewProps) {
  const viewportRef = useRef<HTMLDivElement>(null);
  const stickToBottomRef = useRef(true);

  useEffect(() => {
    const last = messages[messages.length - 1];
    if (last && (isUserTextMessage(last) || isUserFileMessage(last))) {
      stickToBottomRef.current = true;
    }
    if (!stickToBottomRef.current) return;
    const viewport = viewportRef.current;
    if (!viewport) return;
    const frame = requestAnimationFrame(() => {
      viewport.scrollTop = viewport.scrollHeight;
    });
    return () => cancelAnimationFrame(frame);
  }, [messages]);

  const toolCalls = new Set<string>();
  const toolResultsByCallId = new Map<string, ConversationMessage>();

  for (const message of messages) {
    if (message.type === "ToolCall") {
      toolCalls.add(message.call_id);
    } else if (message.type === "ToolCallResult") {
      toolResultsByCallId.set(message.call_id, message);
    }
  }

  return (
    <MessageScroller>
      <MessageScrollerViewport
        ref={viewportRef}
        onScroll={(event) => {
          const viewport = event.currentTarget;
          stickToBottomRef.current =
            viewport.scrollHeight - viewport.scrollTop - viewport.clientHeight <
            80;
          if (viewport.scrollTop <= 400) onScrollToStart?.();
        }}
      >
        <MessageScrollerContent className="gap-3 px-8 pt-0 pb-10">
          {messages.map((message, index) => {
            console.log(message);
            if (message.type === "ToolPromote") {
              return null;
            }

            if (pinnedApprovalIDs.has(message.id)) {
              return null;
            }

            if (isFileMessage(message) && isUserFileMessage(message)) {
              return <ChatUserFileMessage key={message.id} message={message} />;
            }

            if (isTextMessage(message) && isUserTextMessage(message)) {
              return <ChatUserTextMessage key={message.id} message={message} />;
            }

            if (isCronJobTriggerMessage(message)) {
              return (
                <ChatCronjobTriggerMessage key={message.id} message={message} />
              );
            }
            if (
              message.type === "ToolCallResult" &&
              toolCalls.has(message.call_id)
            ) {
              return null;
            }

            const toolResult =
              message.type === "ToolCall"
                ? toolResultsByCallId.get(message.call_id)
                : undefined;

            return (
              <MessageScrollerItem key={message.id} messageId={message.id}>
                <Message>
                  <MessageContent className="gap-3">
                    <ChatAgentMessage
                      sessionID={sessionID}
                      message={message}
                      running={index === messages.length - 1}
                      toolResult={toolResult}
                      approvalDecision={
                        message.type === "HumanApprovalRequest"
                          ? (approvalDecisions?.[message.request_id] ?? null)
                          : null
                      }
                      onApprovalDecision={onApprovalDecision}
                    />
                  </MessageContent>
                </Message>
              </MessageScrollerItem>
            );
          })}
          {isStreaming && awaitingModelOutput(messages) ? (
            <MessageScrollerItem
              key="thinking-indicator"
              messageId="thinking-indicator"
            >
              <Message>
                <MessageContent>
                  <div className="flex items-center gap-2 text-xs text-muted-foreground">
                    <Loader2Icon className="size-3.5 animate-spin" />
                    <span>Thinking...</span>
                  </div>
                </MessageContent>
              </Message>
            </MessageScrollerItem>
          ) : null}
        </MessageScrollerContent>
      </MessageScrollerViewport>
      <MessageScrollerButton />
    </MessageScroller>
  );
});
