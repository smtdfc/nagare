import { ConversationMessage } from "@/types/conversation-message";
import {
  CronJobTriggerMessage,
  FileMessage,
  TextMessage,
} from "@nagare-app/message";

export function isTextMessage(
  message: ConversationMessage,
): message is TextMessage {
  return message.type === "text";
}

export function isUserTextMessage(message: ConversationMessage): boolean {
  return isTextMessage(message) && message.role === "user";
}

export function isFileMessage(
  message: ConversationMessage,
): message is FileMessage {
  return message.type === "File";
}

export function isUserFileMessage(message: ConversationMessage): boolean {
  return isFileMessage(message) && message.role === "user";
}

export function isCronJobTriggerMessage(
  message: ConversationMessage,
): message is CronJobTriggerMessage {
  return message.type == "CronJobTrigger";
}
