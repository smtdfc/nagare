import type {
  AgentEndedMessage,
  AgentInvocationErrorMessage,
  AgentStartedMessage,
  CronJobCreatedMessage,
  FileMessage,
  HumanApprovalRequestMessage,
  ReasoningMessage,
  ResponseFailedMessage,
  TextMessage,
  ToolCallMessage,
  ToolCallResultMessage,
  ToolPromoteMessage,
} from "@nagare-app/message";

export type ConversationMessage =
  | TextMessage
  | ReasoningMessage
  | ToolCallMessage
  | ToolCallResultMessage
  | ToolPromoteMessage
  | AgentStartedMessage
  | AgentEndedMessage
  | AgentInvocationErrorMessage
  | ResponseFailedMessage
  | HumanApprovalRequestMessage
  | CronJobCreatedMessage
  | FileMessage;
