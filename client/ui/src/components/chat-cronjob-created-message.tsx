import { CalendarClock } from "lucide-react";
import { memo } from "react";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemMedia,
  ItemTitle,
} from "./ui/item";
import { Button } from "./ui/button";
import { Link } from "@tanstack/react-router";

type ChatCronJobCreatedMessageProps = {
  name: string;
  cronExpr: string;
  nextRunTime?: string | null;
};

export const ChatCronJobCreatedMessage = memo(
  function ChatCronJobCreatedMessage({
    name,
    cronExpr,
    nextRunTime,
  }: ChatCronJobCreatedMessageProps) {
    return (
      <>
        <Item variant="outline" size="sm">
          <ItemMedia variant="icon">
            <CalendarClock className="size-5" />
          </ItemMedia>
          <ItemContent>
            <ItemTitle>Scheduled job created</ItemTitle>
            <ItemDescription>
              <span className="block">{name}</span>
              <span className="text-xs">
                <code className="font-mono">{cronExpr}</code>
                {nextRunTime ? (
                  <span> · Next run {new Date(nextRunTime).toLocaleString()}</span>
                ) : null}
              </span>
            </ItemDescription>
          </ItemContent>
          <ItemActions>
            <Link to={"/cronjobs"}>
              <Button>View</Button>
            </Link>
          </ItemActions>
        </Item>
      </>
    );
  },
);
