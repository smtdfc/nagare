import { ConversationMessage } from "@/types/conversation-message";
import { TextMessage } from "@nagare-app/message";

export function isTextMessage(
  message: ConversationMessage,
): message is TextMessage {
  return message.type === "text";
}

export function isUserTextMessage(message: ConversationMessage): boolean {
  return isTextMessage(message) && message.role === "user";
}
