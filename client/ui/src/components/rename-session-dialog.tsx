import { useEffect, useState } from "react";
import { Loader2Icon } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

type RenameSessionDialogProps = {
  open: boolean;
  sessionTitle: string;
  isRenaming?: boolean;
  onOpenChange: (open: boolean) => void;
  onConfirm: (title: string) => void;
};

export function RenameSessionDialog({
  open,
  sessionTitle,
  isRenaming = false,
  onOpenChange,
  onConfirm,
}: RenameSessionDialogProps) {
  const [draft, setDraft] = useState(sessionTitle);

  useEffect(() => {
    if (open) setDraft(sessionTitle);
  }, [open, sessionTitle]);

  const trimmed = draft.trim();
  const canSubmit =
    trimmed.length > 0 && trimmed !== sessionTitle && !isRenaming;

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next && !isRenaming) onOpenChange(false);
      }}
    >
      <DialogContent>
        <form
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            if (canSubmit) onConfirm(trimmed);
          }}
        >
          <DialogHeader>
            <DialogTitle>Rename conversation</DialogTitle>
            <DialogDescription>
              Enter a new title for this conversation.
            </DialogDescription>
          </DialogHeader>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="rename-session-title">Title</Label>
            <Input
              id="rename-session-title"
              value={draft}
              disabled={isRenaming}
              autoFocus
              onFocus={(event) => event.currentTarget.select()}
              onChange={(event) => setDraft(event.target.value)}
            />
          </div>

          <DialogFooter>
            <DialogClose
              render={
                <Button
                  type="button"
                  variant="outline"
                  disabled={isRenaming}
                />
              }
            >
              Cancel
            </DialogClose>
            <Button type="submit" disabled={!canSubmit}>
              {isRenaming ? <Loader2Icon className="animate-spin" /> : null}
              Rename
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
