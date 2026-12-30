import DeleteConfirmDialog from "@/components/delete-confirm-dialog";

type DeleteSessionDialogProps = {
  open: boolean;
  sessionTitle?: string;
  isDeleting?: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: () => void;
};

export function DeleteSessionDialog({
  open,
  sessionTitle,
  isDeleting = false,
  onOpenChange,
  onConfirm,
}: DeleteSessionDialogProps) {
  return (
    <DeleteConfirmDialog
      open={open}
      onOpenChange={(next) => {
        if (!next && !isDeleting) onOpenChange(false);
      }}
      title="Delete this conversation?"
      description={
        sessionTitle
          ? `"${sessionTitle}" and its history will be permanently deleted. This cannot be undone.`
          : "This conversation and its history will be permanently deleted. This cannot be undone."
      }
      isPending={isDeleting}
      onConfirm={onConfirm}
    />
  );
}
