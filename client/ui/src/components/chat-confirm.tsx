import { TerminalIcon } from "lucide-react";
import React from "react";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemMedia,
  ItemTitle,
} from "./ui/item";
import { Button } from "./ui/button";

type ChatConfirmProps = {
  prompt: string;
  onApprove: () => void;
  onDeny: () => void;
};

export default function ChatConfirm({
  prompt,
  onApprove,
  onDeny,
}: ChatConfirmProps) {
  return (
    <Item variant="outline" size="sm">
      <ItemMedia variant="icon">
        <TerminalIcon />
      </ItemMedia>
      <ItemContent>
        <ItemTitle>Request approve</ItemTitle>
        <ItemDescription>{prompt}</ItemDescription>
      </ItemContent>
      <ItemActions>
        <Button size="sm" variant="outline" onClick={onDeny}>
          Deny
        </Button>
        <Button size="sm" onClick={onApprove}>
          Approve
        </Button>
      </ItemActions>
    </Item>
  );
}
