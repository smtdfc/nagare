import { memo } from "react";
import { ShrinkIcon } from "lucide-react";
import { ConversationMessage } from "@/types/conversation-message";
import { ChatCronJobCreatedMessage } from "./chat-cronjob-created-message";
import { ChatHILApprovalMessage } from "./chat-hil-approval-message";
import { ChatReasoningMessage } from "./chat-reasoning-message";
import { ChatToolTraceMessage } from "./chat-tool-trace-message";
import { Markdown } from "./markdown";
import { Separator } from "./ui/separator";
import { isTextMessage } from "@/lib/conversation";

function ConversationCheckpoint() {
  return (
    <div
      className="flex items-center gap-3 py-1 text-muted-foreground"
      aria-label="Conversation compacted"
    >
      <Separator className="flex-1" />
      <ShrinkIcon className="size-3.5 shrink-0" />
      <span className="text-xs">Conversation compacted</span>
      <Separator className="flex-1" />
    </div>
  );
}

export const ChatAgentMessage = memo(function ChatAgentMessage({
  message,
  running = false,
  toolResult,
  sessionID,
  approvalDecision,
  onApprovalDecision,
}: {
  message: ConversationMessage;
  running?: boolean;
  toolResult?: ConversationMessage;
  sessionID?: string;
  approvalDecision?: boolean | null;
  onApprovalDecision?: (requestID: string, approved: boolean) => void;
}) {
  if (
    isTextMessage(message) &&
    message.role === "system" &&
    message.content.startsWith("[Conversation summary]")
  ) {
    return <ConversationCheckpoint />;
  }

  if (isTextMessage(message)) {
    return <Markdown>{message.content}</Markdown>;
  }

  if (message.type === "CronJobCreated") {
    return (
      <ChatCronJobCreatedMessage
        name={message.name}
        cronExpr={message.cron_expr}
        nextRunTime={message.next_run_time}
      />
    );
  }

  // if (message.type === "HumanApprovalRequest") {
  //   return (
  //     <ChatHILApprovalMessage
  //       sessionID={sessionID ?? ""}
  //       requestID={message.request_id}
  //       prompt={message.prompt}
  //       initialDecision={approvalDecision ?? null}
  //       onDecision={(approved) => onApprovalDecision?.(message.request_id, approved)}
  //     />
  //   );
  // }

  if (message.type === "Reasoning") {
    return <ChatReasoningMessage text={message.content} running={running} />;
  }

  if (message.type === "ToolCall") {
    const result =
      toolResult?.type === "ToolCallResult" ? toolResult : undefined;
    return (
      <ChatToolTraceMessage
        name={message.name}
        rawArguments={message.raw_arguments}
        result={result?.result}
        isError={result?.is_error ?? false}
      />
    );
  }

  if (message.type === "ToolCallResult") {
    return (
      <ChatToolTraceMessage
        name={message.name}
        result={message.result}
        isError={message.is_error}
      />
    );
  }

  if (
    message.type === "AgentInvocationError" ||
    message.type === "ResponseFailed" ||
    (message.type === "AgentEnded" && !message.is_success)
  ) {
    return <p className="text-xs text-destructive">{message.error}</p>;
  }

  return null;
});
