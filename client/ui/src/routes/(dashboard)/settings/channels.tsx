import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  Loader2Icon,
  OctagonXIcon,
  RadioIcon,
  RefreshCwIcon,
  RotateCwIcon,
} from "lucide-react";
import type { Channel } from "@nagare-app/dtos";

import { SettingsHeader } from "@/components/settings-header";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import { channelsQuery, useChannels } from "@/queries/channel";
import { ChannelService, type UpdateChannelSettings } from "@/services/channel";
import ChannelCard from "@/components/channel-card";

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
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm font-medium">Failed to load channels</p>
            <p className="max-w-md text-xs text-muted-foreground">
              {getErrorMessage(error)}
            </p>
            <Button
              size="sm"
              variant="outline"
              disabled={isFetching}
              onClick={() => void refetch()}
            >
              <RotateCwIcon className={cn(isFetching && "animate-spin")} />
              Retry
            </Button>
          </div>
        ) : isLoading ? (
          <div className="flex flex-col gap-3">
            <Skeleton className="h-40 rounded-xl" />
            <Skeleton className="h-40 rounded-xl" />
            <Skeleton className="h-40 rounded-xl" />
          </div>
        ) : channels.length === 0 ? (
          <Empty className="rounded-xl border border-dashed py-16">
            <EmptyHeader>
              <EmptyMedia
                variant="icon"
                className="rounded-full bg-muted text-muted-foreground"
              >
                <RadioIcon className="size-5" />
              </EmptyMedia>
              <EmptyTitle>No channels yet</EmptyTitle>
              <EmptyDescription>
                Channels are created when a plugin connects a messaging channel
                to a session.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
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

      <AlertDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete this channel?</AlertDialogTitle>
            <AlertDialogDescription>
              {deleteTarget
                ? `"${deleteTarget.session_title || deleteTarget.external_id || "Channel"}" and its session history will be permanently deleted. This cannot be undone.`
                : "This channel and its session history will be permanently deleted. This cannot be undone."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>
              Cancel
            </AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={deleteMutation.isPending}
              onClick={() => {
                if (deleteTarget) deleteMutation.mutate(deleteTarget.id);
              }}
            >
              {deleteMutation.isPending ? (
                <Loader2Icon className="animate-spin" />
              ) : (
                "Delete"
              )}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
