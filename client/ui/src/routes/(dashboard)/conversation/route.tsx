import { createFileRoute, Outlet, useMatch, useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";
import {
  MoreVerticalIcon,
  PencilIcon,
  ShrinkIcon,
  Trash2Icon,
} from "lucide-react";

import { DeleteSessionDialog } from "@/components/delete-session-dialog";
import { RenameSessionDialog } from "@/components/rename-session-dialog";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { SidebarTrigger } from "@/components/ui/sidebar";
import {
  useSessionDelete,
  useSessionRename,
} from "@/hooks/use-session-actions";
import { useSession } from "@/queries/session";

export const Route = createFileRoute("/(dashboard)/conversation")({
  component: Layout,
});

function Layout() {
  const match = useMatch({
    from: "/(dashboard)/conversation/$id",
    shouldThrow: false,
  });
  const id = match?.params.id ?? "";
  const { data: session } = useSession(id);
  const navigate = useNavigate();

  const { renameOpen, setRenameOpen, isRenaming, startRename, commitRename } =
    useSessionRename(session);
  const { deleteOpen, setDeleteOpen, isDeleting, handleDelete } =
    useSessionDelete(session, {
      onDeleted: () => navigate({ to: "/" }),
    });

  useEffect(() => {
    setRenameOpen(false);
    setDeleteOpen(false);
  }, [id, setRenameOpen, setDeleteOpen]);

  const handleCompact = () => {
    window.dispatchEvent(new CustomEvent("nagare:compact-conversation"));
  };

  return (
    <>
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        <SidebarTrigger />
        <span className="min-w-0 flex-1 truncate text-sm font-medium">
          {session?.title || "Conversation"}
        </span>

        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Conversation actions"
                disabled={!session}
              >
                <MoreVerticalIcon />
              </Button>
            }
          />
          <DropdownMenuContent align="end" className="w-48">
            <DropdownMenuItem
              disabled={!session || isRenaming}
              onClick={startRename}
            >
              <PencilIcon />
              <span>Rename</span>
            </DropdownMenuItem>
            <DropdownMenuItem disabled={!id} onClick={handleCompact}>
              <ShrinkIcon />
              <span>Compact</span>
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              variant="destructive"
              disabled={!session || isDeleting}
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2Icon />
              <span>Delete</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </header>
      <div className="flex min-h-0 min-w-0 flex-1 flex-col">
        <Outlet />
      </div>

      <RenameSessionDialog
        open={renameOpen}
        sessionTitle={session?.title ?? ""}
        isRenaming={isRenaming}
        onOpenChange={setRenameOpen}
        onConfirm={(title) => void commitRename(title)}
      />

      <DeleteSessionDialog
        open={deleteOpen}
        sessionTitle={session?.title}
        isDeleting={isDeleting}
        onOpenChange={setDeleteOpen}
        onConfirm={() => void handleDelete()}
      />
    </>
  );
}
