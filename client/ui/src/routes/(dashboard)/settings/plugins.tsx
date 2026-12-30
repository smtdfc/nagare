import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { PlusIcon, PuzzleIcon, RefreshCwIcon } from "lucide-react";
import type { Plugin } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import { SettingsHeader } from "@/components/settings-header";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";

import { cn } from "@/lib/utils";
import { pluginsQuery, usePlugins } from "@/queries/plugin";
import { PluginService } from "@/services/plugin";
import DeleteConfirmDialog from "@/components/delete-confirm-dialog";
import EmptyState from "@/components/empty-state";
import ListSkeletons from "@/components/list-skeletons";
import PluginCard from "@/components/plugin-card";
import QueryErrorState from "@/components/query-error-state";
import InstallPluginDialog from "@/components/install-plugin-dialog";
import PluginSettingsDialog from "@/components/plugin-settings-dialog";

export const Route = createFileRoute("/(dashboard)/settings/plugins")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Plugin settings",
  },
});

function RouteComponent() {
  const queryClient = useQueryClient();
  const {
    data: plugins = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = usePlugins();
  const [installOpen, setInstallOpen] = useState(false);
  const [updateTarget, setUpdateTarget] = useState<Plugin | null>(null);
  const [settingsTarget, setSettingsTarget] = useState<Plugin | null>(null);
  const [uninstallTarget, setUninstallTarget] = useState<Plugin | null>(null);

  const invalidatePlugins = () =>
    queryClient.invalidateQueries({ queryKey: pluginsQuery.queryKey });

  const toggleMutation = useMutation({
    mutationFn: (plugin: Plugin) =>
      plugin.isActive
        ? PluginService.deactivate(plugin.id)
        : PluginService.activate(plugin.id),
    onSuccess: (_data, plugin) => {
      void invalidatePlugins();
      toast.add({
        type: "success",
        description: plugin.isActive
          ? "Plugin deactivated."
          : "Plugin activated.",
        priority: "high",
      });
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    },
  });

  const uninstallMutation = useMutation({
    mutationFn: (id: string) => PluginService.uninstall(id),
    onSuccess: () => {
      void invalidatePlugins();
      setUninstallTarget(null);
      toast.add({
        type: "success",
        description: "Plugin uninstalled.",
        priority: "high",
      });
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    },
  });

  const togglingID = toggleMutation.isPending
    ? toggleMutation.variables?.id
    : undefined;

  const openInstall = () => {
    setUpdateTarget(null);
    setInstallOpen(true);
  };

  const openUpdate = (plugin: Plugin) => {
    setUpdateTarget(plugin);
    setInstallOpen(true);
  };

  return (
    <div className="flex w-full flex-col items-center px-4 py-6 sm:px-6">
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <SettingsHeader
          title="Plugin settings"
          description="Extend Nagare with tools, model providers and chat features."
          action={
            <div className="flex shrink-0 gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={isFetching}
                onClick={() => void refetch()}
              >
                <RefreshCwIcon className={cn(isFetching && "animate-spin")} />
                Refresh
              </Button>
              <Button size="sm" onClick={openInstall}>
                <PlusIcon />
                Install plugin
              </Button>
            </div>
          }
        />

        {error ? (
          <QueryErrorState
            title="Failed to load plugins"
            error={error}
            isRetrying={isFetching}
            onRetry={() => void refetch()}
          />
        ) : isLoading ? (
          <ListSkeletons />
        ) : plugins.length === 0 ? (
          <EmptyState
            icon={PuzzleIcon}
            title="No plugins installed"
            description="Install a plugin package to add tools, model providers or chat features to Nagare."
          />
        ) : (
          <div className="flex flex-col gap-3">
            {plugins.map((plugin) => (
              <PluginCard
                key={plugin.id}
                plugin={plugin}
                isToggling={togglingID === plugin.id}
                onToggle={() => toggleMutation.mutate(plugin)}
                onUpdate={() => openUpdate(plugin)}
                onUninstall={() => setUninstallTarget(plugin)}
                onOpenSettings={() => setSettingsTarget(plugin)}
              />
            ))}
          </div>
        )}
      </div>

      <InstallPluginDialog
        open={installOpen}
        target={updateTarget}
        onOpenChange={setInstallOpen}
      />

      <PluginSettingsDialog
        plugin={settingsTarget}
        open={settingsTarget !== null}
        onOpenChange={(open) => {
          if (!open) setSettingsTarget(null);
        }}
      />

      <DeleteConfirmDialog
        open={uninstallTarget !== null}
        onOpenChange={(open) => {
          if (!open) setUninstallTarget(null);
        }}
        title="Uninstall this plugin?"
        description={
          uninstallTarget
            ? `"${uninstallTarget.name || uninstallTarget.packageName}" will be stopped and removed. This cannot be undone.`
            : "This plugin will be stopped and removed. This cannot be undone."
        }
        confirmLabel="Uninstall"
        isPending={uninstallMutation.isPending}
        onConfirm={() => {
          if (uninstallTarget) uninstallMutation.mutate(uninstallTarget.id);
        }}
      />
    </div>
  );
}
