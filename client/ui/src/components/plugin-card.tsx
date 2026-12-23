import { usePluginStatus } from "@/queries/plugin";
import { Plugin } from "@nagare-app/dtos";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import SignatureBadge from "./plugin-signature-badge";
import { Button } from "./ui/button";
import {
  Loader2Icon,
  MoreHorizontalIcon,
  PowerIcon,
  SettingsIcon,
  Trash2Icon,
  UploadIcon,
} from "lucide-react";
import { cn } from "cn";

function pluginStatus(plugin: Plugin) {
  if (!plugin.isActive) return { label: "Inactive", tone: "muted" as const };
  switch (plugin.lastStatus) {
    case "running":
      return { label: "Running", tone: "running" as const };
    case "failed":
      return { label: "Failed", tone: "failed" as const };
    case "stopped":
      return { label: "Stopped", tone: "muted" as const };
    default:
      return { label: "Unknown", tone: "muted" as const };
  }
}

export default function PluginCard({
  plugin,
  isToggling,
  onToggle,
  onUpdate,
  onUninstall,
  onOpenSettings,
}: {
  plugin: Plugin;
  isToggling: boolean;
  onToggle: () => void;
  onUpdate: () => void;
  onUninstall: () => void;
  onOpenSettings?: () => void;
}) {
  const { data: runtime } = usePluginStatus(plugin.id, plugin.isActive);
  const status = pluginStatus(plugin);
  const title = plugin.name || plugin.packageName;

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <h5 className="truncate text-sm font-medium text-card-foreground">
              {title}
            </h5>
            <span
              className={cn(
                "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium",
                status.tone === "running"
                  ? "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
                  : status.tone === "failed"
                    ? "bg-destructive/10 text-destructive"
                    : "bg-muted text-muted-foreground",
              )}
            >
              {status.label}
            </span>
            <SignatureBadge status={plugin.signatureStatus} />
          </div>
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
            <span>v{plugin.version || "—"}</span>
            {plugin.author ? <span>by {plugin.author}</span> : null}
          </div>
        </div>

        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Plugin actions"
                disabled={isToggling}
              >
                {isToggling ? (
                  <Loader2Icon className="animate-spin" />
                ) : (
                  <MoreHorizontalIcon />
                )}
              </Button>
            }
          />
          <DropdownMenuContent align="end" className="w-44">
            <DropdownMenuGroup>
              <DropdownMenuItem onClick={onToggle}>
                <PowerIcon />
                <span>{plugin.isActive ? "Deactivate" : "Activate"}</span>
              </DropdownMenuItem>
              <DropdownMenuItem onClick={onUpdate}>
                <UploadIcon />
                <span>Update…</span>
              </DropdownMenuItem>
              {plugin.has_config_schema && onOpenSettings ? (
                <DropdownMenuItem onClick={onOpenSettings}>
                  <SettingsIcon />
                  <span>Settings</span>
                </DropdownMenuItem>
              ) : null}
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onClick={onUninstall}>
              <Trash2Icon />
              <span>Uninstall</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <div className="mt-3 border-t pt-3 text-xs text-muted-foreground">
        {plugin.isActive && runtime?.pid ? (
          <span>
            PID <span className="text-foreground">{runtime.pid}</span> · CPU{" "}
            <span className="text-foreground">
              {runtime.cpuPercent.toFixed(1)}%
            </span>{" "}
            · Memory{" "}
            <span className="text-foreground">
              {runtime.memoryUsage.toFixed(1)} MB
            </span>
          </span>
        ) : (
          <span>
            Last status{" "}
            <span className="text-foreground">{plugin.lastStatus || "—"}</span>
          </span>
        )}
      </div>
    </div>
  );
}
