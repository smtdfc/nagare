import { useMutation, useQueryClient } from "@tanstack/react-query";
import { OctagonXIcon, RotateCwIcon } from "lucide-react";
import type { Plugin } from "@nagare-app/dtos";

import PluginSettingsForm from "@/components/plugin-settings-form";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { pluginSettingsQuery, usePluginSettings } from "@/queries/plugin";
import { PluginService } from "@/services/plugin";

export default function PluginSettingsDialog({
  plugin,
  open,
  onOpenChange,
}: {
  plugin: Plugin | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const {
    data: settings,
    isLoading,
    isFetching,
    error,
    refetch,
  } = usePluginSettings(plugin?.id ?? "", open && plugin !== null);

  const saveMutation = useMutation({
    mutationFn: (payload: Parameters<typeof PluginService.updateSettings>[1]) => {
      if (!plugin) {
        return Promise.reject(new Error("No plugin selected."));
      }
      return PluginService.updateSettings(plugin.id, payload);
    },
    onSuccess: (data) => {
      if (plugin && data.settings) {
        queryClient.setQueryData(pluginSettingsQuery(plugin.id).queryKey, data.settings);
      }
      if (data.restart_required) {
        toast.add({
          type: "info",
          description: "Saved. Restart the plugin to apply all changes.",
          priority: "high",
        });
      } else {
        toast.add({
          type: "success",
          description: "Settings saved.",
          priority: "high",
        });
      }
    },
    onError: (mutationError) => {
      toast.add({
        type: "error",
        description: getErrorMessage(mutationError),
        priority: "high",
      });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>
            {plugin?.name || plugin?.packageName || "Plugin"} settings
          </DialogTitle>
          <DialogDescription>
            Configuration declared by this plugin. Secrets are stored by
            Nagare and never shown back here.
          </DialogDescription>
        </DialogHeader>

        {error ? (
          <div className="flex flex-col items-center gap-3 py-8 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm text-muted-foreground">{getErrorMessage(error)}</p>
            <Button
              size="sm"
              variant="outline"
              disabled={isFetching}
              onClick={() => void refetch()}
            >
              <RotateCwIcon className={isFetching ? "animate-spin" : undefined} />
              Retry
            </Button>
          </div>
        ) : isLoading || !settings ? (
          <div className="flex flex-col gap-2 py-2">
            <Skeleton className="h-10 rounded-lg" />
            <Skeleton className="h-10 rounded-lg" />
            <Skeleton className="h-10 rounded-lg" />
          </div>
        ) : settings.schema ? (
          <PluginSettingsForm
            schema={settings.schema}
            values={settings.values ?? {}}
            secretStatus={settings.secrets ?? {}}
            isSaving={saveMutation.isPending}
            onSave={(payload) => saveMutation.mutate(payload)}
          />
        ) : (
          <p className="py-8 text-center text-sm text-muted-foreground">
            This plugin does not declare any settings.
          </p>
        )}
      </DialogContent>
    </Dialog>
  );
}
