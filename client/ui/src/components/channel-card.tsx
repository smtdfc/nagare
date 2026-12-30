import { Loader2Icon, Trash2Icon } from "lucide-react";

import { ModelSelect } from "@/components/model-select";
import { Button } from "@/components/ui/button";
import { UpdateChannelSettings } from "@/services/channel";
import { Channel } from "@nagare-app/dtos";
import { Switch } from "./ui/switch";

function shortId(id: string) {
  return id.length > 12 ? `${id.slice(0, 8)}…` : id;
}

export default function ChannelCard({
  channel,
  isUpdating,
  isDeleting,
  onUpdate,
  onDelete,
}: {
  channel: Channel;
  isUpdating: boolean;
  isDeleting: boolean;
  onUpdate: (settings: UpdateChannelSettings) => void;
  onDelete: () => void;
}) {
  const title = channel.session_title || channel.external_id || "Session";

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex items-start justify-between gap-2">
        <div className="flex min-w-0 flex-wrap items-center gap-2">
          <h5 className="truncate text-sm font-medium text-card-foreground">
            Channel {title}
          </h5>
        </div>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Delete channel"
          disabled={isUpdating || isDeleting}
          onClick={onDelete}
        >
          {isDeleting ? (
            <Loader2Icon className="animate-spin" />
          ) : (
            <Trash2Icon className="size-4" />
          )}
        </Button>
      </div>
      <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
        <span>
          Session{" "}
          <code className="font-mono" title={channel.session_id}>
            {shortId(channel.session_id)}
          </code>
        </span>
        {channel.plugin_name ? (
          <span>Plugin: {channel.plugin_name}</span>
        ) : null}
      </div>

      <div className="mt-3 flex flex-col gap-3 border-t pt-3">
        <div className="flex items-center justify-between gap-4">
          <div>
            <p className="text-sm">Model</p>
            <p className="text-xs text-muted-foreground">
              Provider and model used by this channel session.
            </p>
          </div>
          <ModelSelect
            value={{
              provider: channel.current_provider_id ?? "",
              model: channel.current_model ?? "",
            }}
            disabled={isUpdating}
            onValueChange={(value) => {
              if (!value.provider || !value.model) {
                return;
              }
              onUpdate({
                currentProviderId: value.provider,
                currentModel: value.model,
              });
            }}
          />
        </div>
        <div className="flex items-center justify-between gap-4">
          <div>
            <p className="text-sm">Channel enabled</p>
            <p className="text-xs text-muted-foreground">
              Plugins can use this channel.
            </p>
          </div>
          <Switch
            checked={channel.is_active}
            disabled={isUpdating}
            aria-label="Channel enabled"
            onCheckedChange={(checked) => onUpdate({ isActive: checked })}
          />
        </div>
        <div className="flex items-center justify-between gap-4">
          <div>
            <p className="text-sm">Allow plugin messages</p>
            <p className="text-xs text-muted-foreground">
              Plugins may send messages into this session through the channel.
            </p>
          </div>
          <Switch
            checked={channel.allow_messages}
            disabled={isUpdating}
            aria-label="Allow plugin messages"
            onCheckedChange={(checked) => onUpdate({ allowMessages: checked })}
          />
        </div>
      </div>
    </div>
  );
}
