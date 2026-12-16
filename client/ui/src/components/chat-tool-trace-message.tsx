import {
  LucideIcon,
  Terminal,
  Wrench,
  Clipboard,
  DatabaseSearch,
  FileClock,
} from "lucide-react";
import { CodeBlock, CodeBlockContent } from "./ui/code-block";
import {
  Trace,
  TraceCollapsible,
  TraceCollapsibleContent,
  TraceCollapsibleTrigger,
  TraceIcon,
  TraceLine,
  TraceTitle,
} from "./ui/trace";

type ChatToolTraceMessageProps = {
  name: string;
  rawArguments?: string;
  result?: string;
  isError?: boolean;
};

const toolIconMap: Record<string, LucideIcon> = {
  run_command: Terminal,
  clipboard_read: Clipboard,
  clipboard_write: Clipboard,
  get_memory_context: DatabaseSearch,
  search_memory: DatabaseSearch,
  search_session: DatabaseSearch,
  get_session_summary: FileClock,
};
function getToolIcon(name: string) {
  if (toolIconMap[name]) return toolIconMap[name];
  return Wrench;
}

export function ChatToolTraceMessage({
  name,
  result,
  isError = false,
}: ChatToolTraceMessageProps) {
  const hasResult = result !== undefined;
  const title = !hasResult
    ? `Running ${name}`
    : isError
      ? `${name} failed`
      : `Ran ${name}`;

  const ToolIcon = getToolIcon(name);
  return (
    <Trace>
      <TraceCollapsible>
        <TraceCollapsibleTrigger className="w-full cursor-pointer text-left">
          <TraceLine
            status={hasResult ? (isError ? "error" : "pending") : "running"}
          >
            <TraceIcon>
              <ToolIcon
                className={`size-3.5 ${
                  isError ? "text-destructive" : "text-muted-foreground"
                }`}
              />
            </TraceIcon>
            <TraceTitle
              className={`text-xs ${
                isError ? "text-destructive" : "text-muted-foreground"
              }`}
            >
              {title}
            </TraceTitle>
          </TraceLine>
        </TraceCollapsibleTrigger>
        <TraceCollapsibleContent className="flex flex-col gap-2">
          {hasResult ? (
            <CodeBlock>
              <CodeBlockContent wrap className="max-h-64">
                {result}
              </CodeBlockContent>
            </CodeBlock>
          ) : null}
        </TraceCollapsibleContent>
      </TraceCollapsible>
    </Trace>
  );
}
