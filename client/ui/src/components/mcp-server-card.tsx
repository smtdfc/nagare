import {
  Loader2Icon,
  MoreHorizontalIcon,
  PencilIcon,
  PowerIcon,
  RefreshCwIcon,
  Trash2Icon,
} from "lucide-react";
import type { McpServer } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useMcpTools } from "@/queries/mcp";
import { cn } from "@/lib/utils";

const policyLabels: Record<string, string> = {
  ask: "Ask",
  auto: "Auto",
  deny: "Deny",
};

function StatusBadge({ status }: { status: string }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium",
        status === "connected"
          ? "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
          : status === "error"
            ? "bg-destructive/10 text-destructive"
            : "bg-muted text-muted-foreground",
      )}
    >
      {status === "connected"
        ? "Connected"
        : status === "error"
          ? "Error"
          : "Disconnected"}
    </span>
  );
}

export default function McpServerCard({
  server,
  isBusy,
  onToggleConnection,
  onRefresh,
  onEdit,
  onDelete,
}: {
  server: McpServer;
  isBusy: boolean;
  onToggleConnection: () => void;
  onRefresh: () => void;
  onEdit: () => void;
  onDelete: () => void;
}) {
  const connected = server.status === "connected";
  const { data: tools = [] } = useMcpTools(server.id, connected);
  const endpoint =
    server.transport === "http"
      ? server.url
      : [server.command, ...(server.args ?? [])].filter(Boolean).join(" ");

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <h5 className="truncate text-sm font-medium text-card-foreground">
              {server.name}
            </h5>
            <StatusBadge status={server.status} />
            <span className="rounded-full bg-muted px-2 py-0.5 text-[11px] text-muted-foreground">
              {server.transport}
            </span>
            <span
              className={cn(
                "rounded-full px-2 py-0.5 text-[11px] font-medium",
                server.approval_policy === "auto"
                  ? "bg-amber-500/10 text-amber-600 dark:text-amber-400"
                  : server.approval_policy === "deny"
                    ? "bg-destructive/10 text-destructive"
                    : "bg-muted text-muted-foreground",
              )}
            >
              {policyLabels[server.approval_policy] ??
                server.approval_policy}
            </span>
          </div>
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
            {endpoint ? (
              <code className="max-w-96 truncate rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-foreground">
                {endpoint}
              </code>
            ) : null}
            {server.has_env ? <span>Env configured</span> : null}
            {server.has_auth ? <span>Auth configured</span> : null}
            <span>
              {server.tool_count}{" "}
              {server.tool_count === 1 ? "tool" : "tools"}
            </span>
          </div>
        </div>

        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="MCP server actions"
                disabled={isBusy}
              >
                {isBusy ? (
                  <Loader2Icon className="animate-spin" />
                ) : (
                  <MoreHorizontalIcon />
                )}
              </Button>
            }
          />
          <DropdownMenuContent align="end" className="w-48">
            <DropdownMenuGroup>
              <DropdownMenuItem
                disabled={isBusy}
                onClick={onToggleConnection}
              >
                <PowerIcon />
                <span>{connected ? "Disconnect" : "Connect"}</span>
              </DropdownMenuItem>
              <DropdownMenuItem
                disabled={isBusy || !connected}
                onClick={onRefresh}
              >
                <RefreshCwIcon />
                <span>Refresh tools</span>
              </DropdownMenuItem>
              <DropdownMenuItem disabled={isBusy} onClick={onEdit}>
                <PencilIcon />
                <span>Edit</span>
              </DropdownMenuItem>
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              variant="destructive"
              disabled={isBusy}
              onClick={onDelete}
            >
              <Trash2Icon />
              <span>Delete</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      {connected && tools.length > 0 ? (
        <div className="mt-3 flex flex-wrap gap-1.5 border-t pt-3">
          {tools.map((tool) => (
            <code
              key={tool.exposed_name}
              title={`${tool.name} → ${tool.exposed_name}`}
              className="rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-foreground"
            >
              {tool.exposed_name}
            </code>
          ))}
        </div>
      ) : null}

      {server.last_error ? (
        <p className="mt-3 line-clamp-2 border-t pt-3 text-xs text-destructive">
          {server.last_error}
        </p>
      ) : null}
    </div>
  );
}
