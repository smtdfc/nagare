import { MessageScrollerItem } from "./ui/message-scroller";
import { TextMessage } from "@nagare-app/message";
import { Message, MessageContent } from "./ui/message";
import { Bubble, BubbleContent } from "./ui/bubble";

type ChatUserMessageProps = {
  message: TextMessage;
};

export function ChatUserTextMessage({ message }: ChatUserMessageProps) {
  return (
    <MessageScrollerItem
      key={message.id}
      messageId={message.id}
      scrollAnchor
    >
      <Message align="end">
        <MessageContent>
          <Bubble align="end" variant="muted">
            <BubbleContent>{message.content}</BubbleContent>
          </Bubble>
        </MessageContent>
      </Message>
    </MessageScrollerItem>
  );
}
