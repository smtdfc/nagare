import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { RadioIcon, RefreshCwIcon } from "lucide-react";
import type { Channel } from "@nagare-app/dtos";

import { SettingsHeader } from "@/components/settings-header";
import { Button } from "@/components/ui/button";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { channelsQuery, useChannels } from "@/queries/channel";
import { ChannelService, type UpdateChannelSettings } from "@/services/channel";
import ChannelCard from "@/components/channel-card";
import DeleteConfirmDialog from "@/components/delete-confirm-dialog";
import EmptyState from "@/components/empty-state";
import ListSkeletons from "@/components/list-skeletons";
import QueryErrorState from "@/components/query-error-state";

export const Route = createFileRoute("/(dashboard)/settings/channels")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "Channels",
  },
});

function RouteComponent() {
  const queryClient = useQueryClient();
  const {
    data: channels = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useChannels();

  const updateMutation = useMutation({
    mutationFn: ({
      id,
      settings,
    }: {
      id: string;
      settings: UpdateChannelSettings;
    }) => ChannelService.update(id, settings),
    onSuccess: (updated) => {
      queryClient.setQueryData<Channel[]>(
        channelsQuery.queryKey,
        (current = []) =>
          current.map((channel) =>
            channel.id === updated.id ? updated : channel,
          ),
      );
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
      void queryClient.invalidateQueries({ queryKey: channelsQuery.queryKey });
    },
  });

  const [deleteTarget, setDeleteTarget] = useState<Channel | null>(null);

  const deleteMutation = useMutation({
    mutationFn: (id: string) => ChannelService.delete(id),
    onSuccess: (_, id) => {
      queryClient.setQueryData<Channel[]>(
        channelsQuery.queryKey,
        (current = []) => current.filter((channel) => channel.id !== id),
      );
      setDeleteTarget(null);
      toast.add({
        type: "success",
        description: "Channel deleted.",
        priority: "high",
      });
    },
    onError: (error) => {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
      void queryClient.invalidateQueries({ queryKey: channelsQuery.queryKey });
    },
  });

  const updatingID = updateMutation.isPending
    ? updateMutation.variables?.id
    : undefined;
  const deletingID = deleteMutation.isPending
    ? deleteMutation.variables
    : undefined;

  return (
    <div className="flex w-full flex-col items-center px-4 py-6 sm:px-6">
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <SettingsHeader
          title="Channels"
          description="Messaging channels linked to sessions. Turn a channel off or block plugin messages without deleting the conversation."
          action={
            <Button
              size="sm"
              variant="outline"
              disabled={isFetching}
              onClick={() => void refetch()}
            >
              <RefreshCwIcon className={cn(isFetching && "animate-spin")} />
              Refresh
            </Button>
          }
        />

        {error ? (
          <QueryErrorState
            title="Failed to load channels"
            error={error}
            isRetrying={isFetching}
            onRetry={() => void refetch()}
          />
        ) : isLoading ? (
          <ListSkeletons height="h-40" />
        ) : channels.length === 0 ? (
          <EmptyState
            icon={RadioIcon}
            title="No channels yet"
            description="Channels are created when a plugin connects a messaging channel to a session."
          />
        ) : (
          <div className="flex flex-col gap-3">
            {channels.map((channel) => (
              <ChannelCard
                key={channel.id}
                channel={channel}
                isUpdating={updatingID === channel.id}
                isDeleting={deletingID === channel.id}
                onUpdate={(settings) =>
                  updateMutation.mutate({ id: channel.id, settings })
                }
                onDelete={() => setDeleteTarget(channel)}
              />
            ))}
          </div>
        )}
      </div>

      <DeleteConfirmDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        title="Delete this channel?"
        description={
          deleteTarget
            ? `"${deleteTarget.session_title || deleteTarget.external_id || "Channel"}" and its session history will be permanently deleted. This cannot be undone.`
            : "This channel and its session history will be permanently deleted. This cannot be undone."
        }
        isPending={deleteMutation.isPending}
        onConfirm={() => {
          if (deleteTarget) deleteMutation.mutate(deleteTarget.id);
        }}
      />
    </div>
  );
}
