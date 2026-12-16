import { useState } from "react";
import {
  createFileRoute,
  Link,
  Outlet,
  useRouterState,
} from "@tanstack/react-router";
import { ListIcon } from "lucide-react";

import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { SettingNav } from "@/components/setting-nav";

export const Route = createFileRoute("/(dashboard)/settings")({
  component: Layout,
});

function Layout() {
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  });
  const pageTitle = useRouterState({
    select: (state) =>
      (
        state.matches[state.matches.length - 1]?.staticData as
          | { breadcrumb?: string }
          | undefined
      )?.breadcrumb,
  });
  const [navOpen, setNavOpen] = useState(false);

  const isRoot = pathname === "/settings" || !pageTitle;

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        <SidebarTrigger />

        <Breadcrumb>
          <BreadcrumbList>
            {isRoot ? (
              <BreadcrumbItem>
                <BreadcrumbPage>{pageTitle ?? "Settings"}</BreadcrumbPage>
              </BreadcrumbItem>
            ) : (
              <>
                <BreadcrumbItem>
                  <BreadcrumbLink render={<Link to="/settings" />}>
                    Settings
                  </BreadcrumbLink>
                </BreadcrumbItem>
                <BreadcrumbSeparator />
                <BreadcrumbItem>
                  <BreadcrumbPage>{pageTitle}</BreadcrumbPage>
                </BreadcrumbItem>
              </>
            )}
          </BreadcrumbList>
        </Breadcrumb>
      </header>

      <div className="flex min-h-0 flex-1">
        <aside className="sticky top-0 hidden h-full w-56 shrink-0 overflow-y-auto border-r p-3 lg:block xl:w-64 xl:p-4">
          <SettingNav pathname={pathname} />
        </aside>

        <div className="flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto">
          <div className="p-3 lg:hidden">
            <Button
              size="sm"
              variant="ghost"
              className="gap-1.5 lg:hidden"
              aria-label="Open settings navigation"
              onClick={() => setNavOpen(true)}
            >
              <ListIcon />
              <span>Open settings</span>
            </Button>
          </div>
          <Outlet />
        </div>
      </div>

      <Sheet open={navOpen} onOpenChange={setNavOpen}>
        <SheetContent side="left" className="w-72 sm:max-w-xs">
          <SheetHeader>
            <SheetTitle>Settings</SheetTitle>
            <SheetDescription>Choose a settings section.</SheetDescription>
          </SheetHeader>
          <div className="overflow-y-auto px-4 pb-6">
            <SettingNav
              pathname={pathname}
              onNavigate={() => setNavOpen(false)}
            />
          </div>
        </SheetContent>
      </Sheet>
    </div>
  );
}
