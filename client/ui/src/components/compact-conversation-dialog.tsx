import { Loader2Icon, ShrinkIcon } from "lucide-react";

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

export default function CompactConversationDialog({
  open,
  isCompacting,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  isCompacting: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: () => void;
}) {
  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => {
        if (!next && !isCompacting) onOpenChange(false);
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Compact conversation?</AlertDialogTitle>
          <AlertDialogDescription>
            Older messages will be replaced by a summary generated with the
            summary model (or this session's model). The most recent messages
            are kept unchanged.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={isCompacting}>Cancel</AlertDialogCancel>
          <Button disabled={isCompacting} onClick={onConfirm}>
            {isCompacting ? (
              <Loader2Icon className="animate-spin" />
            ) : (
              <ShrinkIcon />
            )}
            Compact
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
