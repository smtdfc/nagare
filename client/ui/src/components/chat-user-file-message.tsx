import type { FileMessage } from "@nagare-app/message";

import { ResourceImage } from "@/components/resource-image";
import { MessageScrollerItem } from "./ui/message-scroller";
import { Message, MessageContent } from "./ui/message";
import { Bubble, BubbleContent } from "./ui/bubble";

type ChatUserFileMessageProps = {
  message: FileMessage;
};

export function ChatUserFileMessage({ message }: ChatUserFileMessageProps) {
  return (
    <MessageScrollerItem
      key={message.id}
      messageId={message.id}
      scrollAnchor
    >
      <Message align="end">
        <MessageContent>
          <Bubble align="end" variant="muted">
            <BubbleContent className="flex flex-col gap-2">
              {message.content ? <span>{message.content}</span> : null}
              {message.attachments?.map((attachment) => (
                <ResourceImage
                  key={attachment.resource_id}
                  resourceId={attachment.resource_id}
                  alt={attachment.name ?? "Attached image"}
                />
              ))}
            </BubbleContent>
          </Bubble>
        </MessageContent>
      </Message>
    </MessageScrollerItem>
  );
}
