import { useEffect, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { OctagonXIcon, PlusIcon, RotateCwIcon, XIcon } from "lucide-react";
import type { ModelProvider } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import {
  modelProvidersQuery,
  providerModelsQuery,
  useModelProviders,
  useProviderModels,
} from "@/queries/model-provider";
import { ModelProviderService } from "@/services/model-provider";

export default function ModelProviderModelsDialog({
  open,
  provider,
  onOpenChange,
}: {
  open: boolean;
  provider: ModelProvider | null;
  onOpenChange: (open: boolean) => void;
}) {
  const queryClient = useQueryClient();
  const { data: providers = [] } = useModelProviders();
  const currentProvider = provider
    ? (providers.find((item) => item.id === provider.id) ?? provider)
    : null;
  const manualModels = currentProvider?.models ?? [];
  const [newModel, setNewModel] = useState("");

  useEffect(() => {
    if (open) {
      setNewModel("");
    }
  }, [open, provider?.id]);

  const {
    data: models = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useProviderModels(open ? (provider?.id ?? undefined) : undefined);

  const updateModelsMutation = useMutation({
    mutationFn: (nextModels: string[]) => {
      if (!currentProvider) {
        return Promise.reject(new Error("No provider selected."));
      }
      return ModelProviderService.updateModelProvider(currentProvider.id, {
        name: currentProvider.name,
        baseUrl: currentProvider.base_url,
        apiKey: "",
        compatible: currentProvider.compatible,
        models: nextModels,
      });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: modelProvidersQuery.queryKey,
      });
      if (currentProvider) {
        void queryClient.invalidateQueries({
          queryKey: providerModelsQuery(currentProvider.id).queryKey,
        });
      }
      setNewModel("");
    },
    onError: (mutationError) => {
      toast.add({
        type: "error",
        description: getErrorMessage(mutationError),
        priority: "high",
      });
    },
  });

  const handleAddModel = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const model = newModel.trim();
    if (!model || manualModels.includes(model)) {
      setNewModel("");
      return;
    }
    updateModelsMutation.mutate([...manualModels, model]);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{provider?.name ?? "Provider"} models</DialogTitle>
          <DialogDescription>
            Models reported by this provider plus the ones you add manually.
            Use these IDs when configuring chat or summary models.
          </DialogDescription>
        </DialogHeader>

        {error ? (
          <div className="flex flex-col items-center gap-3 py-8 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm text-muted-foreground">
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
          <div className="flex flex-col gap-2 py-2">
            <Skeleton className="h-8 rounded-lg" />
            <Skeleton className="h-8 rounded-lg" />
            <Skeleton className="h-8 rounded-lg" />
          </div>
        ) : models.length === 0 ? (
          <p className="py-8 text-center text-sm text-muted-foreground">
            This provider returned no models. Add one manually below.
          </p>
        ) : (
          <div className="flex max-h-80 flex-col gap-1 overflow-y-auto">
            {models.map((model) => (
              <code
                key={model}
                className="rounded bg-muted px-2 py-1.5 font-mono text-xs break-all"
              >
                {model}
              </code>
            ))}
          </div>
        )}

        {currentProvider ? (
          <div className="flex flex-col gap-2 border-t pt-4">
            <div className="flex flex-col gap-0.5">
              <p className="text-sm font-medium">Manual models</p>
              <p className="text-xs text-muted-foreground">
                For providers without a models endpoint. These are merged
                into every model picker.
              </p>
            </div>

            {manualModels.length > 0 ? (
              <div className="flex flex-col gap-1">
                {manualModels.map((model) => (
                  <div
                    key={model}
                    className="flex items-center justify-between gap-2 rounded bg-muted py-1 pr-1 pl-2"
                  >
                    <code className="min-w-0 truncate font-mono text-xs break-all">
                      {model}
                    </code>
                    <Button
                      type="button"
                      size="icon-sm"
                      variant="ghost"
                      aria-label={`Remove ${model}`}
                      disabled={updateModelsMutation.isPending}
                      onClick={() =>
                        updateModelsMutation.mutate(
                          manualModels.filter((item) => item !== model),
                        )
                      }
                    >
                      <XIcon />
                    </Button>
                  </div>
                ))}
              </div>
            ) : null}

            <form className="flex gap-2" onSubmit={handleAddModel}>
              <Input
                value={newModel}
                onChange={(event) => setNewModel(event.target.value)}
                placeholder="gemini-2.5-flash"
                aria-label="Manual model ID"
                className="flex-1 font-mono"
              />
              <Button
                type="submit"
                size="sm"
                disabled={!newModel.trim() || updateModelsMutation.isPending}
              >
                <PlusIcon />
                Add
              </Button>
            </form>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}
