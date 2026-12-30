import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

export default function ListSkeletons({
  count = 3,
  height = "h-32",
}: {
  count?: number;
  height?: string;
}) {
  return (
    <div className="flex flex-col gap-3">
      {Array.from({ length: count }).map((_, index) => (
        <Skeleton key={index} className={cn(height, "rounded-xl")} />
      ))}
    </div>
  );
}
