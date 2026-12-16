import { Link } from "@tanstack/react-router";
import {
  ChartArea,
  ChartColumnIcon,
  File,
  MessagesSquareIcon,
  Plug2,
  PlugZapIcon,
  RadioIcon,
  ServerIcon,
  type LucideIcon,
} from "lucide-react";

import { isDesktopEnvironment } from "@/lib/environment";
import { cn } from "@/lib/utils";

export interface SettingNavItem {
  title: string;
  icon: LucideIcon;
  to:
    | "/settings/conversation"
    | "/settings/providers"
    | "/settings/channels"
    | "/settings/plugins"
    | "/settings/mcp"
    | "/settings/usage"
    | "/settings/status"
    | "/settings/logs";
}

export interface SettingNavSection {
  category: string;
  show?: () => boolean;
  items: SettingNavItem[];
}

export const settingNavSections: SettingNavSection[] = [
  {
    category: "System & personalization",
    items: [
      {
        title: "Conversation settings",
        icon: MessagesSquareIcon,
        to: "/settings/conversation",
      },
      {
        title: "Model providers",
        icon: ServerIcon,
        to: "/settings/providers",
      },
      {
        title: "Channels",
        icon: RadioIcon,
        to: "/settings/channels",
      },
    ],
  },
  {
    category: "Integrations",
    items: [
      {
        title: "Plugin",
        icon: Plug2,
        to: "/settings/plugins",
      },
      {
        title: "MCP servers",
        icon: PlugZapIcon,
        to: "/settings/mcp",
      },
    ],
  },
  {
    category: "Usage",
    items: [
      {
        title: "Token usage",
        icon: ChartColumnIcon,
        to: "/settings/usage",
      },
    ],
  },
  {
    category: "Debug & logs",
    show: isDesktopEnvironment,
    items: [
      {
        title: "Status",
        icon: ChartArea,
        to: "/settings/status",
      },
      {
        title: "View log",
        icon: File,
        to: "/settings/logs",
      },
    ],
  },
];

export function SettingNav({
  pathname,
  onNavigate,
}: {
  pathname: string;
  onNavigate?: () => void;
}) {
  return (
    <nav className="flex flex-col gap-5" aria-label="Settings">
      {settingNavSections.map((section) => {
        if (section.show && !section.show()) {
          return null;
        }

        return (
          <div key={section.category} className="flex flex-col gap-1">
            <h2 className="px-2 text-[11px] font-semibold tracking-wider text-muted-foreground uppercase">
              {section.category}
            </h2>
            <div className="flex flex-col gap-0.5">
              {section.items.map((item) => {
                const Icon = item.icon;
                const active = pathname === item.to;
                return (
                  <Link
                    key={item.to}
                    to={item.to}
                    onClick={onNavigate}
                    aria-current={active ? "page" : undefined}
                    className={cn(
                      "relative flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm transition-colors",
                      active
                        ? "bg-accent font-medium text-foreground"
                        : "text-muted-foreground hover:bg-accent/60 hover:text-foreground",
                    )}
                  >
                    {active ? (
                      <span className="absolute top-1/2 left-0 h-4 w-0.5 -translate-y-1/2 rounded-full bg-primary" />
                    ) : null}
                    <Icon className="size-4 shrink-0" />
                    <span className="truncate">{item.title}</span>
                  </Link>
                );
              })}
            </div>
          </div>
        );
      })}
    </nav>
  );
}
