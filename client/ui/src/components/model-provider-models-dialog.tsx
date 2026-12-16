import { OctagonXIcon, RotateCwIcon } from "lucide-react";
import type { ModelProvider } from "@nagare-app/dtos";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { useProviderModels } from "@/queries/model-provider";

export default function ModelProviderModelsDialog({
  open,
  provider,
  onOpenChange,
}: {
  open: boolean;
  provider: ModelProvider | null;
  onOpenChange: (open: boolean) => void;
}) {
  const {
    data: models = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useProviderModels(open ? (provider?.id ?? undefined) : undefined);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{provider?.name ?? "Provider"} models</DialogTitle>
          <DialogDescription>
            Models reported by this provider. Use these IDs when configuring
            chat or summary models.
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
            This provider returned no models.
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
      </DialogContent>
    </Dialog>
  );
}
