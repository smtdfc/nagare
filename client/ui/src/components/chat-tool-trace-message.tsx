import {
  Activity,
  AppWindow,
  Archive,
  Bell,
  Braces,
  CalendarCheck,
  CalendarClock,
  CalendarDays,
  CalendarX2,
  Camera,
  Clipboard,
  Clock,
  CloudSun,
  Copy,
  Crosshair,
  DatabaseSearch,
  Download,
  Eye,
  FileClock,
  FilePen,
  FileSearch,
  FileText,
  FolderOpen,
  FolderPlus,
  FolderTree,
  Globe,
  Hash,
  Info,
  Keyboard,
  LayoutGrid,
  ListPlus,
  Monitor,
  Mouse,
  MousePointerClick,
  Move,
  Pencil,
  Power,
  Rocket,
  ScanText,
  Search,
  SearchCheck,
  Sun,
  Terminal,
  TextSearch,
  Trash2,
  Type,
  Volume2,
  Wrench,
  type LucideIcon,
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
  // Shell and system
  run_command: Terminal,
  process_manage: Activity,
  get_system_stats: Activity,
  get_os_info: Info,
  get_current_time: Clock,
  get_env: Braces,
  power_control: Power,

  // Files
  read_file: FileText,
  write_file: FilePen,
  append_file: ListPlus,
  edit_file: Pencil,
  list_directory: FolderTree,
  get_directories: FolderTree,
  create_directory: FolderPlus,
  search_files: FileSearch,
  search_content: TextSearch,
  delete_file: Trash2,
  copy_file: Copy,
  move_file: Move,
  stat_file: Info,
  trash: Trash2,
  archive: Archive,
  hash_file: Hash,
  open_path: FolderOpen,

  // Network and web
  http_request: Globe,
  download_file: Download,
  open_browser: AppWindow,
  get_weather: CloudSun,

  // Display and media
  volume_control: Volume2,
  brightness_control: Sun,
  screenshot: Camera,
  get_active_display: Monitor,

  // Apps and actions
  launch_app: Rocket,
  notify: Bell,

  // Clipboard
  clipboard_read: Clipboard,
  clipboard_write: Clipboard,

  // Cronjobs
  create_cronjob: CalendarClock,
  list_cronjobs: CalendarDays,
  delete_cronjob: CalendarX2,
  set_active_cronjob: CalendarCheck,

  // Memory
  get_memory_context: DatabaseSearch,
  search_memory: DatabaseSearch,
  search_sessions: DatabaseSearch,
  get_session_summary: FileClock,

  // Meta tools
  search_tool: Search,
  execute_tool: Wrench,
};
function getToolIcon(name: string) {
  if (toolIconMap[name]) return toolIconMap[name];
  return Wrench;
}

function parseExecuteToolTarget(
  rawArguments?: string,
): { name: string; arguments?: string } | null {
  if (!rawArguments) return null;
  try {
    const parsed = JSON.parse(rawArguments) as {
      name?: unknown;
      arguments?: unknown;
    };
    if (typeof parsed?.name !== "string" || parsed.name === "") return null;
    const args =
      typeof parsed.arguments === "string"
        ? parsed.arguments
        : parsed.arguments === undefined
          ? undefined
          : JSON.stringify(parsed.arguments);
    return { name: parsed.name, arguments: args };
  } catch {
    return null;
  }
}

export function ChatToolTraceMessage({
  name,
  rawArguments,
  result,
  isError = false,
}: ChatToolTraceMessageProps) {
  const target =
    name === "execute_tool" ? parseExecuteToolTarget(rawArguments) : null;
  const displayName = target?.name ?? name;
  const hasResult = result !== undefined;
  const title = !hasResult
    ? `Running ${displayName}`
    : isError
      ? `${displayName} failed`
      : `Ran ${displayName}`;

  const ToolIcon = getToolIcon(displayName);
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
