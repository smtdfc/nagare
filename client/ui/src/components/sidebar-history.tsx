import {
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarMenu,
} from "./ui/sidebar";
import { useSessions } from "@/queries/session";
import { SidebarHistorySkeleton } from "./sidebar-history-skeleton";
import { SidebarHistoryItem } from "./sidebar-history-item";

export default function SidebarHistory() {
  const { data: sessions = [], isLoading, error } = useSessions();

  return (
    <SidebarGroup className="group-data-[collapsible=icon]:hidden">
      <SidebarGroupLabel>History</SidebarGroupLabel>
      <SidebarGroupContent>
        <SidebarMenu>
          {isLoading ? <SidebarHistorySkeleton /> : ""}
          {error ? <p>{error.message}</p> : ""}
          {sessions.map((chat) => (
            <SidebarHistoryItem key={chat.id} session={chat} />
          ))}
        </SidebarMenu>
      </SidebarGroupContent>
    </SidebarGroup>
  );
}
