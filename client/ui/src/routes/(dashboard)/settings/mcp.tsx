import { useState } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  Loader2Icon,
  OctagonXIcon,
  PlugZapIcon,
  PlusIcon,
  RefreshCwIcon,
  RotateCwIcon,
} from "lucide-react";
import type {
  McpServer,
  McpServerCreate,
  McpServerUpdate,
} from "@nagare-app/dtos";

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
import { SettingsHeader } from "@/components/settings-header";
import { Skeleton } from "@/components/ui/skeleton";
import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { cn } from "@/lib/utils";
import McpServerCard from "@/components/mcp-server-card";
import McpServerDialog from "@/components/mcp-server-dialog";
import {
  parseCommaList,
  parseHeaderText,
  parseKeyValueText,
  type McpServerFormValues,
} from "@/components/mcp-server-form";
import { mcpServersQuery, useMcpServers } from "@/queries/mcp";
import { McpService } from "@/services/mcp";

export const Route = createFileRoute("/(dashboard)/settings/mcp")({
  component: RouteComponent,
  staticData: {
    breadcrumb: "MCP servers",
  },
});

function toCreatePayload(values: McpServerFormValues): McpServerCreate {
  const env = parseKeyValueText(values.envText);
  const headers = parseHeaderText(values.headersText);
  return {
    name: values.name,
    transport: values.transport,
    command: values.command || undefined,
    args: parseCommaList(values.argsText),
    env: Object.keys(env).length > 0 ? env : undefined,
    cwd: values.cwd || undefined,
    url: values.url || undefined,
    headers: Object.keys(headers).length > 0 ? headers : undefined,
    categories: parseCommaList(values.categoriesText),
    approval_policy: values.approvalPolicy,
    enabled: values.enabled,
  };
}

function toUpdatePayload(values: McpServerFormValues): McpServerUpdate {
  const env = parseKeyValueText(values.envText);
  const headers = parseHeaderText(values.headersText);
  return {
    name: values.name,
    transport: values.transport,
    command: values.command,
    args: parseCommaList(values.argsText),
    env: Object.keys(env).length > 0 ? env : undefined,
    cwd: values.cwd,
    url: values.url,
    headers: Object.keys(headers).length > 0 ? headers : undefined,
    categories: parseCommaList(values.categoriesText),
    approval_policy: values.approvalPolicy,
    enabled: values.enabled,
    clear_secrets: values.clearSecrets,
  };
}

function RouteComponent() {
  const queryClient = useQueryClient();
  const {
    data: servers = [],
    isLoading,
    isFetching,
    error,
    refetch,
  } = useMcpServers();

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingServer, setEditingServer] = useState<McpServer | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<McpServer | null>(null);

  const invalidateServers = () =>
    queryClient.invalidateQueries({ queryKey: mcpServersQuery.queryKey });

  const handleMutationError = (error: unknown) => {
    toast.add({
      type: "error",
      description: getErrorMessage(error),
      priority: "high",
    });
  };

  const saveMutation = useMutation({
    mutationFn: (values: McpServerFormValues) =>
      editingServer
        ? McpService.update(editingServer.id, toUpdatePayload(values))
        : McpService.create(toCreatePayload(values)),
    onSuccess: () => {
      void invalidateServers();
      setDialogOpen(false);
      toast.add({
        type: "success",
        description: editingServer
          ? "MCP server updated."
          : "MCP server added.",
        priority: "high",
      });
    },
    onError: handleMutationError,
  });

  const connectMutation = useMutation({
    mutationFn: (id: string) => McpService.connect(id),
    onSuccess: () => {
      void invalidateServers();
      toast.add({
        type: "success",
        description: "Connected to MCP server.",
        priority: "high",
      });
    },
    onError: handleMutationError,
  });

  const disconnectMutation = useMutation({
    mutationFn: (id: string) => McpService.disconnect(id),
    onSuccess: () => {
      void invalidateServers();
      toast.add({
        type: "success",
        description: "Disconnected from MCP server.",
        priority: "high",
      });
    },
    onError: handleMutationError,
  });

  const refreshMutation = useMutation({
    mutationFn: (id: string) => McpService.refreshTools(id),
    onSuccess: (tools) => {
      void invalidateServers();
      toast.add({
        type: "success",
        description: `Discovered ${tools.length} tools.`,
        priority: "high",
      });
    },
    onError: handleMutationError,
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => McpService.delete(id),
    onSuccess: () => {
      void invalidateServers();
      setDeleteTarget(null);
      toast.add({
        type: "success",
        description: "MCP server deleted.",
        priority: "high",
      });
    },
    onError: handleMutationError,
  });

  const busyId = [connectMutation, disconnectMutation, refreshMutation].find(
    (mutation) => mutation.isPending,
  )?.variables;

  const openCreate = () => {
    setEditingServer(null);
    setDialogOpen(true);
  };

  const openEdit = (server: McpServer) => {
    setEditingServer(server);
    setDialogOpen(true);
  };

  return (
    <div className="flex w-full flex-col items-center px-4 py-6 sm:px-6">
      <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
        <SettingsHeader
          title="MCP servers"
          description="Connect external MCP servers and expose their tools to the agent."
          action={
            <div className="flex shrink-0 gap-2">
              <Button
                size="sm"
                variant="outline"
                disabled={isFetching}
                onClick={() => void refetch()}
              >
                <RefreshCwIcon className={cn(isFetching && "animate-spin")} />
                Refresh
              </Button>
              <Button size="sm" onClick={openCreate}>
                <PlusIcon />
                Add server
              </Button>
            </div>
          }
        />

        {error ? (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-16 text-center">
            <OctagonXIcon className="size-6 text-destructive" />
            <p className="text-sm font-medium">Failed to load MCP servers</p>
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
            <Skeleton className="h-32 rounded-xl" />
            <Skeleton className="h-32 rounded-xl" />
            <Skeleton className="h-32 rounded-xl" />
          </div>
        ) : servers.length === 0 ? (
          <Empty className="rounded-xl border border-dashed py-16">
            <EmptyHeader>
              <EmptyMedia
                variant="icon"
                className="rounded-full bg-muted text-muted-foreground"
              >
                <PlugZapIcon className="size-5" />
              </EmptyMedia>
              <EmptyTitle>No MCP servers yet</EmptyTitle>
              <EmptyDescription>
                Add an MCP server over stdio or HTTP and its tools become
                available to the agent after discovery.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <div className="flex flex-col gap-3">
            {servers.map((server) => (
              <McpServerCard
                key={server.id}
                server={server}
                isBusy={busyId === server.id}
                onToggleConnection={() =>
                  server.status === "connected"
                    ? disconnectMutation.mutate(server.id)
                    : connectMutation.mutate(server.id)
                }
                onRefresh={() => refreshMutation.mutate(server.id)}
                onEdit={() => openEdit(server)}
                onDelete={() => setDeleteTarget(server)}
              />
            ))}
          </div>
        )}
      </div>

      <McpServerDialog
        open={dialogOpen}
        server={editingServer}
        isSaving={saveMutation.isPending}
        onOpenChange={setDialogOpen}
        onConfirm={(values) => saveMutation.mutate(values)}
      />

      <AlertDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete this MCP server?</AlertDialogTitle>
            <AlertDialogDescription>
              {deleteTarget
                ? `"${deleteTarget.name}" will be disconnected, its tools removed, and its configuration deleted. This cannot be undone.`
                : "This MCP server will be disconnected, its tools removed, and its configuration deleted. This cannot be undone."}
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
