"use client";

import type { ComponentProps } from "react";
import { Link, useMatch } from "@tanstack/react-router";
import { Clock, Plug2, PlusIcon, Search, SettingsIcon } from "lucide-react";

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  useSidebar,
} from "@/components/ui/sidebar";
import NotificationBell from "./notification-bell";
import SidebarHistory from "./sidebar-history";
import { ThemeToggle } from "./theme-toggle";
import Logo from "./logo";

export function AppSidebar(props: ComponentProps<typeof Sidebar>) {
  const { state: sidebarState, isMobile } = useSidebar();
  const cronJobMatch = useMatch({
    from: "/(dashboard)/cronjobs",
    shouldThrow: false,
  });
  const pluginMatch = useMatch({
    from: "/(dashboard)/settings/plugins",
    shouldThrow: false,
  });

  return (
    <Sidebar collapsible="icon" className="border-r-0" {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" tooltip="Nagare" className="group-data-[collapsible=icon]:justify-center" render={<Link to="/" />}>
              <Logo collapsed={!isMobile && sidebarState === "collapsed"} />
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton tooltip="New chat" render={<Link to="/" />}>
                  <PlusIcon />
                  <span>New chat</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton tooltip="Search" render={<Link to="/" />}>
                  <Search />
                  <span>Search</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
              <SidebarMenuItem>
                <SidebarMenuButton
                  tooltip="Cronjob"
                  isActive={Boolean(cronJobMatch)}
                  render={<Link to="/cronjobs" />}
                >
                  <Clock />
                  <span>Cronjob</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarHistory />
      </SidebarContent>

      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              tooltip="Plugin"
              isActive={Boolean(pluginMatch)}
              render={<Link to="/settings/plugins" />}
            >
              <Plug2 />
              <span>Plugin</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
          <SidebarMenuItem>
            <ThemeToggle />
          </SidebarMenuItem>
          <SidebarMenuItem>
            <NotificationBell />
          </SidebarMenuItem>
          <SidebarMenuItem>
            <SidebarMenuButton
              tooltip="Settings"
              render={<Link to="/settings" />}
            >
              <SettingsIcon />
              <span>Settings</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>

      <SidebarRail />
    </Sidebar>
  );
}
