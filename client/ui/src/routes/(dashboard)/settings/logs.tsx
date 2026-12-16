import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { FolderOpenIcon, Loader2Icon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { SettingsHeader } from "@/components/settings-header";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import {
  canOpenLogsDir,
  isDesktopEnvironment,
  openLogsDir,
} from "@/lib/environment";

export const Route = createFileRoute("/(dashboard)/settings/logs")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Logs",
  },
});

function RouteComponent() {
  const [isOpening, setIsOpening] = useState(false);
  const [openedPath, setOpenedPath] = useState<string | null>(null);
  const desktop = isDesktopEnvironment();
  const supported = canOpenLogsDir();

  const handleOpen = async () => {
    setIsOpening(true);
    try {
      const path = await openLogsDir();
      setOpenedPath(path);
      toast.add({
        type: "success",
        description: "Opened the logs folder.",
        priority: "high",
      });
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsOpening(false);
    }
  };

  return (
    <div className="flex w-full flex-col items-center px-4 py-6 sm:px-6">
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <SettingsHeader
          title="Logs"
          description="Application log files written by Nagare and its plugins."
        />

        <div className="flex flex-col gap-3 rounded-xl border bg-card p-4 shadow-sm">
          <div className="flex items-center gap-2">
            <FolderOpenIcon className="size-4 text-muted-foreground" />
            <p className="text-sm font-medium">Logs folder</p>
          </div>
          <p className="text-xs text-muted-foreground">
            {openedPath
              ? `Opened: ${openedPath}`
              : "Log files live in ~/.nagare/logs (plugin logs under logs/plugins). Open the folder in your file explorer to inspect or share them."}
          </p>
          {desktop && supported ? (
            <div>
              <Button
                size="sm"
                disabled={isOpening}
                onClick={() => void handleOpen()}
              >
                {isOpening ? (
                  <Loader2Icon className="animate-spin" />
                ) : (
                  <FolderOpenIcon />
                )}
                Open logs folder
              </Button>
            </div>
          ) : (
            <p className="text-xs text-muted-foreground">
              Opening the logs folder is only available in the desktop app.
            </p>
          )}
        </div>
      </div>
    </div>
  );
}
