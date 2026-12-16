import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  Loader2Icon,
  OctagonXIcon,
  PlusIcon,
  RefreshCwIcon,
  RotateCwIcon,
  ServerIcon,
} from "lucide-react";
import type { ModelProvider } from "@nagare-app/dtos";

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
import ModelProviderCard from "@/components/model-provider-card";
import ModelProviderDialog, {
  type ModelProviderFormValues,
} from "@/components/model-provider-dialog";
import ModelProviderModelsDialog from "@/components/model-provider-models-dialog";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { modelProvidersQuery, useModelProviders } from "@/queries/model-provider";
import { ModelProviderService } from "@/services/model-provider";

export const Route = createFileRoute("/(dashboard)/settings/providers")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Model providers",
  },
});

function RouteComponent() {
  const queryClient = useQueryClient();
  const {
    data: providers = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useModelProviders();

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingProvider, setEditingProvider] =
    useState<ModelProvider | null>(null);
  const [modelsProvider, setModelsProvider] =
    useState<ModelProvider | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<ModelProvider | null>(null);

  const invalidateProviders = () =>
    queryClient.invalidateQueries({
      queryKey: modelProvidersQuery.queryKey,
    });

  const handleError = (error: unknown) =>
    toast.add({
      type: "error",
      description: getErrorMessage(error),
      priority: "high",
    });

  const saveMutation = useMutation({
    mutationFn: (values: ModelProviderFormValues) =>
      editingProvider
        ? ModelProviderService.updateModelProvider(
            editingProvider.id,
            values,
          )
        : ModelProviderService.createModelProvider(values),
    onSuccess: () => {
      void invalidateProviders();
      setDialogOpen(false);
      toast.add({
        type: "success",
        description: editingProvider
          ? "Model provider updated."
          : "Model provider added.",
        priority: "high",
      });
    },
    onError: handleError,
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => ModelProviderService.deleteModelProvider(id),
    onSuccess: () => {
      void invalidateProviders();
      setDeleteTarget(null);
      toast.add({
        type: "success",
        description: "Model provider deleted.",
        priority: "high",
      });
    },
    onError: handleError,
  });

  const openCreate = () => {
    setEditingProvider(null);
    setDialogOpen(true);
  };

  const openEdit = (provider: ModelProvider) => {
    setEditingProvider(provider);
    setDialogOpen(true);
  };

  return (
    <div className="flex w-full flex-col items-center px-4 py-6 sm:px-6">
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <SettingsHeader
          title="Model providers"
          description="Manage the API providers Nagare uses for chat and compaction models."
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
              <Button size="sm" onClick={openCreate}>
                <PlusIcon />
                Add provider
              </Button>
            </div>
          }
        />

        {error ? (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm font-medium">
              Failed to load model providers
            </p>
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
            <Skeleton className="h-24 rounded-xl" />
            <Skeleton className="h-24 rounded-xl" />
            <Skeleton className="h-24 rounded-xl" />
          </div>
        ) : providers.length === 0 ? (
          <Empty className="rounded-xl border border-dashed py-16">
            <EmptyHeader>
              <EmptyMedia
                variant="icon"
                className="rounded-full bg-muted text-muted-foreground"
              >
                <ServerIcon className="size-5" />
              </EmptyMedia>
              <EmptyTitle>No model providers yet</EmptyTitle>
              <EmptyDescription>
                Add an OpenAI-compatible provider with its base URL and API
                key to start using models.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <div className="flex flex-col gap-3">
            {providers.map((provider) => (
              <ModelProviderCard
                key={provider.id}
                provider={provider}
                onFetchModels={() => setModelsProvider(provider)}
                onEdit={() => openEdit(provider)}
                onDelete={() => setDeleteTarget(provider)}
              />
            ))}
          </div>
        )}
      </div>

      <ModelProviderDialog
        open={dialogOpen}
        provider={editingProvider}
        isSaving={saveMutation.isPending}
        onOpenChange={setDialogOpen}
        onConfirm={(values) => saveMutation.mutate(values)}
      />

      <ModelProviderModelsDialog
        open={modelsProvider !== null}
        provider={modelsProvider}
        onOpenChange={(open) => {
          if (!open) setModelsProvider(null);
        }}
      />

      <AlertDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete this model provider?</AlertDialogTitle>
            <AlertDialogDescription>
              {deleteTarget
                ? `"${deleteTarget.name}" will be removed. Sessions configured to use it will fail until pointed at another provider. This cannot be undone.`
                : "This model provider will be removed. This cannot be undone."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>
              Cancel
            </AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={deleteMutation.isPending}
              onClick={() => {
                if (deleteTarget) deleteMutation.mutate(deleteTarget.id);
              }}
            >
              {deleteMutation.isPending ? (
                <Loader2Icon className="animate-spin" />
              ) : (
                "Delete"
              )}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
