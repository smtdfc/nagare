import { useMutation, useQueryClient } from "@tanstack/react-query";

import { toast } from "@/components/ui/toast";
import { getErrorMessage } from "@/lib/error";
import { NotificationService } from "@/services/notification";

export function useNotificationMutations() {
  const queryClient = useQueryClient();

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ["notifications"] });

  const handleError = (error: unknown) =>
    toast.add({
      type: "error",
      description: getErrorMessage(error),
      priority: "high",
    });

  const markReadMutation = useMutation({
    mutationFn: (id: string) => NotificationService.markRead(id),
    onSuccess: invalidate,
    onError: handleError,
  });

  const markAllReadMutation = useMutation({
    mutationFn: () => NotificationService.markAllRead(),
    onSuccess: invalidate,
    onError: handleError,
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => NotificationService.delete(id),
    onSuccess: invalidate,
    onError: handleError,
  });

  return { markReadMutation, markAllReadMutation, deleteMutation };
}
