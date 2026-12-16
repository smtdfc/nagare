import { Brain, ChevronRightIcon } from "lucide-react";
import { useState } from "react";
import {
  Trace,
  TraceCollapsible,
  TraceCollapsibleContent,
  TraceCollapsibleTrigger,
  TraceIcon,
  TraceLine,
  TraceTitle,
} from "./ui/trace";

type ChatReasoningMessageProps = {
  text: string;
  running: boolean;
};

export function ChatReasoningMessage({
  text,
  running,
}: ChatReasoningMessageProps) {
  const [open, setOpen] = useState<boolean | undefined>(undefined);
  const isOpen = open ?? running;

  const line = (
    <TraceLine status={running ? "running" : "pending"}>
      <TraceIcon>
        <Brain
          className={`size-3.5 text-muted-foreground transition-transform`}
        />
      </TraceIcon>
      <TraceTitle className="text-xs text-muted-foreground">
        {running ? "Thinking..." : "Thought process"}
      </TraceTitle>
    </TraceLine>
  );

  return (
    <Trace>
      <TraceCollapsible open={isOpen} onOpenChange={setOpen}>
        <TraceCollapsibleTrigger className="w-full cursor-pointer text-left">
          {line}
        </TraceCollapsibleTrigger>
        <TraceCollapsibleContent className="whitespace-pre-wrap">
          {text}
        </TraceCollapsibleContent>
      </TraceCollapsible>
    </Trace>
  );
}
