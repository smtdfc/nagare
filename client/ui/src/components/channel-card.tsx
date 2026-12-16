import { UpdateChannelSettings } from "@/services/channel";
import { Channel } from "@nagare-app/dtos";
import { Switch } from "./ui/switch";

function shortId(id: string) {
  return id.length > 12 ? `${id.slice(0, 8)}…` : id;
}

export default function ChannelCard({
  channel,
  isUpdating,
  onUpdate,
}: {
  channel: Channel;
  isUpdating: boolean;
  onUpdate: (settings: UpdateChannelSettings) => void;
}) {
  const title = channel.session_title || channel.external_id || "Session";

  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm">
      <div className="flex flex-wrap items-center gap-2">
        <h5 className="truncate text-sm font-medium text-card-foreground">
          {title}
        </h5>
        {channel.external_id ? (
          <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-foreground">
            {channel.external_id}
          </code>
        ) : null}
      </div>
      <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
        <span>
          Session{" "}
          <code className="font-mono" title={channel.session_id}>
            {shortId(channel.session_id)}
          </code>
        </span>
        {channel.plugin_id ? (
          <span>
            Plugin{" "}
            <code className="font-mono" title={channel.plugin_id}>
              {shortId(channel.plugin_id)}
            </code>
          </span>
        ) : null}
      </div>

      <div className="mt-3 flex flex-col gap-3 border-t pt-3">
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
