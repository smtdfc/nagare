import { useState } from "react";
import type { Session } from "@nagare-app/dtos";

import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { queryClient } from "@/lib/query-client";
import { sessionQuery, sessionsQuery } from "@/queries/session";
import { SessionService } from "@/services/session";

export function useSessionRename(session?: Session) {
  const [renameOpen, setRenameOpen] = useState(false);
  const [isRenaming, setIsRenaming] = useState(false);

  const startRename = () => {
    if (!session) return;
    setRenameOpen(true);
  };

  const commitRename = async (title: string) => {
    if (!session || !title || title === session.title) return;

    setIsRenaming(true);
    try {
      const updated = await SessionService.renameSession(session.id, title);
      queryClient.setQueryData(sessionQuery(updated.id).queryKey, updated);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (current = []) =>
          current.map((item) => (item.id === updated.id ? updated : item)),
      );
      setRenameOpen(false);
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsRenaming(false);
    }
  };

  return { renameOpen, setRenameOpen, isRenaming, startRename, commitRename };
}

export function useSessionDelete(
  session?: Session,
  options: {
    clearChatQuery?: boolean;
    onDeleted?: () => void | Promise<void>;
  } = {},
) {
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [isDeleting, setIsDeleting] = useState(false);

  const handleDelete = async () => {
    if (!session || isDeleting) return;

    setIsDeleting(true);
    try {
      await SessionService.deleteSession(session.id);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (current = []) => current.filter((item) => item.id !== session.id),
      );
      queryClient.removeQueries({ queryKey: sessionQuery(session.id).queryKey });
      if (options.clearChatQuery) {
        queryClient.removeQueries({ queryKey: ["chat", session.id] });
      }
      void queryClient.invalidateQueries({ queryKey: sessionsQuery.queryKey });
      setDeleteOpen(false);
      await options.onDeleted?.();
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setIsDeleting(false);
    }
  };

  return { deleteOpen, setDeleteOpen, isDeleting, handleDelete };
}
