import McpSelectField from "@/components/mcp-select-field";
import { cn } from "@/lib/utils";

export type UsageRangePreset = "7d" | "30d" | "90d" | "all";

const presets: { label: string; value: UsageRangePreset }[] = [
  { label: "7D", value: "7d" },
  { label: "30D", value: "30d" },
  { label: "90D", value: "90d" },
  { label: "All", value: "all" },
];

const groupByItems = [
  { label: "By day", value: "day" },
  { label: "By model", value: "model" },
  { label: "By provider", value: "provider" },
  { label: "By session", value: "session" },
  { label: "By kind", value: "kind" },
];

const kindItems = [
  { label: "All kinds", value: "all" },
  { label: "Chat", value: "chat" },
  { label: "Compaction", value: "compaction" },
];

export default function UsageFilters({
  preset,
  groupBy,
  kind,
  onPresetChange,
  onGroupByChange,
  onKindChange,
}: {
  preset: UsageRangePreset;
  groupBy: string;
  kind: string;
  onPresetChange: (preset: UsageRangePreset) => void;
  onGroupByChange: (groupBy: string) => void;
  onKindChange: (kind: string) => void;
}) {
  return (
    <div className="flex flex-wrap items-end gap-4">
      <div className="flex rounded-lg border bg-card p-1">
        {presets.map((item) => (
          <button
            key={item.value}
            type="button"
            onClick={() => onPresetChange(item.value)}
            className={cn(
              "rounded-md px-3 py-1.5 text-xs font-medium transition-colors",
              preset === item.value
                ? "bg-primary text-primary-foreground"
                : "text-muted-foreground hover:bg-accent hover:text-foreground",
            )}
          >
            {item.label}
          </button>
        ))}
      </div>

      <div className="min-w-44 flex-1 sm:flex-none">
        <McpSelectField
          label="Group by"
          value={groupBy}
          items={groupByItems}
          onChange={onGroupByChange}
        />
      </div>

      <div className="min-w-44 flex-1 sm:flex-none">
        <McpSelectField
          label="Kind"
          value={kind}
          items={kindItems}
          onChange={onKindChange}
        />
      </div>
    </div>
  );
}
