import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  Loader2Icon,
  OctagonXIcon,
  PlusIcon,
  PuzzleIcon,
  RefreshCwIcon,
  RotateCwIcon,
} from "lucide-react";
import type { Plugin } from "@nagare-app/dtos";

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { SettingsHeader } from "@/components/settings-header";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";

import { cn } from "@/lib/utils";
import { pluginsQuery, usePlugins } from "@/queries/plugin";
import { PluginService } from "@/services/plugin";
import PluginCard from "@/components/plugin-card";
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
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm font-medium">Failed to load plugins</p>
            <p className="max-w-md text-xs text-muted-foreground">
              {getErrorMessage(error)}
            </p>
            <Button
              size="sm"
              variant="outline"
              disabled={isFetching}
              onClick={() => void refetch()}
            >
              <RotateCwIcon className={cn(isFetching && "animate-spin")} />
              Retry
            </Button>
          </div>
        ) : isLoading ? (
          <div className="flex flex-col gap-3">
            <Skeleton className="h-32 rounded-xl" />
            <Skeleton className="h-32 rounded-xl" />
            <Skeleton className="h-32 rounded-xl" />
          </div>
        ) : plugins.length === 0 ? (
          <Empty className="rounded-xl border border-dashed py-16">
            <EmptyHeader>
              <EmptyMedia
                variant="icon"
                className="rounded-full bg-muted text-muted-foreground"
              >
                <PuzzleIcon className="size-5" />
              </EmptyMedia>
              <EmptyTitle>No plugins installed</EmptyTitle>
              <EmptyDescription>
                Install a plugin package to add tools, model providers or chat
                features to Nagare.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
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

      <AlertDialog
        open={uninstallTarget !== null}
        onOpenChange={(open) => {
          if (!open) setUninstallTarget(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Uninstall this plugin?</AlertDialogTitle>
            <AlertDialogDescription>
              {uninstallTarget
                ? `"${uninstallTarget.name || uninstallTarget.packageName}" will be stopped and removed. This cannot be undone.`
                : "This plugin will be stopped and removed. This cannot be undone."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={uninstallMutation.isPending}>
              Cancel
            </AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={uninstallMutation.isPending}
              onClick={() => {
                if (uninstallTarget)
                  uninstallMutation.mutate(uninstallTarget.id);
              }}
            >
              {uninstallMutation.isPending ? (
                <Loader2Icon className="animate-spin" />
              ) : (
                "Uninstall"
              )}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
