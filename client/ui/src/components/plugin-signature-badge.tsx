import { cn } from "@/lib/utils";

export default function SignatureBadge({ status }: { status: string }) {
  const verified = status === "verified";
  const unverified = status === "unverified";

  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium",
        verified
          ? "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400"
          : unverified
            ? "bg-amber-500/10 text-amber-600 dark:text-amber-400"
            : "bg-muted text-muted-foreground",
      )}
    >
      {verified ? "Verified" : unverified ? "Unverified" : "Unsigned"}
    </span>
  );
}
