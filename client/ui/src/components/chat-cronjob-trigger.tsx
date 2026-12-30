import { CronJobTriggerMessage } from "@nagare-app/message";
import { Marker, MarkerContent } from "./ui/marker";

type ChatCronjobTriggerMessageProps = {
  message: CronJobTriggerMessage;
};

export function ChatCronjobTriggerMessage({
  message,
}: ChatCronjobTriggerMessageProps) {
  return (
    <Marker variant="separator">
      <MarkerContent className="inline-flex items-center gap-2">
        Cronjob triggered: {message.id}
      </MarkerContent>
    </Marker>
  );
}
