import { Link } from "@tanstack/react-router";
import { ChevronRightIcon, type LucideIcon } from "lucide-react";

export interface SettingItem {
  title: string;
  description: string;
  icon: LucideIcon;
  to:
    | "/settings/conversation"
    | "/settings/usage"
    | "/settings/plugins"
    | "/settings/channels"
    | "/settings/mcp";
}

export interface SettingSection {
  category: string;
  items: SettingItem[];
}

export function SettingItem({ item }: { item: SettingItem }) {
  const Icon = item.icon;

  return (
    <Link
      to={item.to}
      className="group flex items-center justify-between rounded-xl border bg-card p-4 shadow-sm transition-all duration-200 hover:bg-accent/50"
    >
      <div className="flex items-center gap-4">
        <div className="rounded-lg bg-primary/10 p-2.5 text-primary transition-colors group-hover:bg-primary group-hover:text-primary-foreground">
          <Icon className="size-5" />
        </div>
        <div>
          <h5 className="text-sm font-medium text-card-foreground">
            {item.title}
          </h5>
          <p className="text-xs text-muted-foreground">{item.description}</p>
        </div>
      </div>
      <ChevronRightIcon className="size-5 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
    </Link>
  );
}
