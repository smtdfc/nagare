import { useEffect, useState } from "react";
import { ImageOffIcon } from "lucide-react";

import { Skeleton } from "@/components/ui/skeleton";
import { ResourceService } from "@/services/resource";
import { cn } from "@/lib/utils";

export function ResourceImage({
  resourceId,
  alt = "Attached image",
  className,
}: {
  resourceId: string;
  alt?: string;
  className?: string;
}) {
  const [src, setSrc] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let cancelled = false;
    let objectURL: string | null = null;

    ResourceService.fetchContentObjectURL(resourceId)
      .then((url) => {
        if (cancelled) {
          URL.revokeObjectURL(url);
          return;
        }
        objectURL = url;
        setSrc(url);
      })
      .catch(() => {
        if (!cancelled) setFailed(true);
      });

    return () => {
      cancelled = true;
      if (objectURL) URL.revokeObjectURL(objectURL);
    };
  }, [resourceId]);

  if (failed) {
    return (
      <div
        className={cn(
          "flex items-center gap-2 rounded-lg bg-muted px-3 py-2 text-xs text-muted-foreground",
          className,
        )}
      >
        <ImageOffIcon className="size-4 shrink-0" />
        <span>Image unavailable</span>
      </div>
    );
  }

  if (!src) {
    return <Skeleton className={cn("h-40 w-full rounded-lg", className)} />;
  }

  return (
    <img
      src={src}
      alt={alt}
      className={cn("max-h-80 w-auto rounded-lg object-contain", className)}
    />
  );
}
