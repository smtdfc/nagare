import { createFileRoute } from "@tanstack/react-router";
import {
  ChartColumnIcon,
  MessagesSquareIcon,
  Plug2,
  PlugZapIcon,
  RadioIcon,
} from "lucide-react";

import { SettingItem, type SettingSection } from "@/components/setting-item";

export const Route = createFileRoute("/(dashboard)/settings/")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Settings",
  },
});

const settingSections: SettingSection[] = [
  {
    category: "System & personalization",
    items: [
      {
        title: "Conversation settings",
        description: "Manage the default models used in conversations.",
        icon: MessagesSquareIcon,
        to: "/settings/conversation",
      },
    ],
  },
  {
    category: "Integrations",
    items: [
      {
        title: "Plugin",
        description: "Install, update and toggle plugins.",
        icon: Plug2,
        to: "/settings/plugins",
      },
      {
        title: "Channels",
        description: "Manage messaging channels linked to sessions.",
        icon: RadioIcon,
        to: "/settings/channels",
      },
      {
        title: "MCP servers",
        description: "Connect external MCP servers and expose their tools.",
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
        description: "View token usage statistics.",
        icon: ChartColumnIcon,
        to: "/settings/usage",
      },
    ],
  },
];

function RouteComponent() {
  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-8 px-4 py-6">
      <div>
        <h3 className="text-lg font-bold tracking-tight">Settings</h3>
        <p className="mt-1 text-xs text-muted-foreground">
          Manage system options and your Nagare configuration.
        </p>
      </div>

      <div className="flex flex-col gap-6">
        {settingSections.map((section) => (
          <div key={section.category} className="flex flex-col gap-3">
            <h2 className="px-1 text-xs font-semibold tracking-wider text-muted-foreground uppercase">
              {section.category}
            </h2>
            <div className="grid grid-cols-1 gap-3">
              {section.items.map((item) => (
                <SettingItem key={item.title} item={item} />
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
