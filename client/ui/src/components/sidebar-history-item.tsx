import type { Session } from "@nagare-app/dtos";
import {
  SidebarMenuAction,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "./ui/sidebar";
import { Link, useMatch, useNavigate } from "@tanstack/react-router";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "./ui/dropdown-menu";
import { MoreHorizontalIcon, PencilIcon, Trash2Icon } from "lucide-react";
import { DeleteSessionDialog } from "./delete-session-dialog";
import { RenameSessionDialog } from "./rename-session-dialog";
import {
  useSessionDelete,
  useSessionRename,
} from "@/hooks/use-session-actions";

type SidebarHistoryItemProps = {
  session: Session;
};

export function SidebarHistoryItem({ session }: SidebarHistoryItemProps) {
  const { isMobile } = useSidebar();
  const navigate = useNavigate();
  const activeChatMatch = useMatch({
    from: "/(dashboard)/conversation/$id",
    shouldThrow: false,
  });

  const { renameOpen, setRenameOpen, isRenaming, startRename, commitRename } =
    useSessionRename(session);
  const {
    deleteOpen: confirmDeleteOpen,
    setDeleteOpen: setConfirmDeleteOpen,
    isDeleting,
    handleDelete,
  } = useSessionDelete(session, {
    clearChatQuery: true,
    onDeleted: () => {
      if (activeChatMatch?.params.id === session.id) {
        return navigate({ to: "/" });
      }
    },
  });

  return (
    <SidebarMenuItem>
      <SidebarMenuButton
        tooltip={session.title}
        isActive={activeChatMatch?.params.id === session.id}
        render={<Link to="/conversation/$id" params={{ id: session.id }} />}
      >
        <span>{session.title}</span>
      </SidebarMenuButton>
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <SidebarMenuAction showOnHover className="aria-expanded:bg-muted" />
          }
        >
          <MoreHorizontalIcon />
          <span className="sr-only">More</span>
        </DropdownMenuTrigger>
        <DropdownMenuContent
          className="w-44 rounded-lg"
          side={isMobile ? "bottom" : "right"}
          align={isMobile ? "end" : "start"}
        >
          <DropdownMenuGroup>
            <DropdownMenuItem disabled={isDeleting} onClick={startRename}>
              <PencilIcon className="text-muted-foreground" />
              <span>Rename</span>
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuItem
            variant="destructive"
            disabled={isDeleting}
            onClick={() => setConfirmDeleteOpen(true)}
          >
            <Trash2Icon />
            <span>Delete</span>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <RenameSessionDialog
        open={renameOpen}
        sessionTitle={session.title}
        isRenaming={isRenaming}
        onOpenChange={setRenameOpen}
        onConfirm={(title) => void commitRename(title)}
      />

      <DeleteSessionDialog
        open={confirmDeleteOpen}
        sessionTitle={session.title}
        isDeleting={isDeleting}
        onOpenChange={setConfirmDeleteOpen}
        onConfirm={() => void handleDelete()}
      />
    </SidebarMenuItem>
  );
}
