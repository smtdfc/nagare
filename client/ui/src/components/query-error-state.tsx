import { OctagonXIcon, RotateCwIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";

export default function QueryErrorState({
  title,
  error,
  isRetrying = false,
  onRetry,
}: {
  title: string;
  error: unknown;
  isRetrying?: boolean;
  onRetry: () => void;
}) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
      <OctagonXIcon className="size-6 text-destructive" />
      <p className="text-sm font-medium">{title}</p>
      <p className="max-w-md text-xs text-muted-foreground">
        {getErrorMessage(error)}
      </p>
      <Button
        size="sm"
        variant="outline"
        disabled={isRetrying}
        onClick={onRetry}
      >
        <RotateCwIcon className={cn(isRetrying && "animate-spin")} />
        Retry
      </Button>
    </div>
  );
}
