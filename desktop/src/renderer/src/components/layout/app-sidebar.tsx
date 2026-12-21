import { Send } from "lucide-react";
import { NavLink, useLocation } from "react-router";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  useSidebar,
} from "@/components/ui/sidebar";
import type { NavGroup, NavItem } from "./navigation";

const isActive = (path: string, current: string) =>
  path === "/" ? current === "/" : current === path || current.startsWith(`${path}/`);

const SidebarLink = ({ item }: { item: NavItem }) => {
  const { pathname } = useLocation();
  const { setOpenMobile } = useSidebar();
  return (
    <SidebarMenuItem>
      <SidebarMenuButton asChild isActive={isActive(item.path, pathname)} tooltip={item.label}>
        <NavLink
          to={item.path}
          onClick={() => {
            setOpenMobile(false);
          }}
        >
          <item.icon />
          <span>{item.label}</span>
          {item.alert === true && <span className="ms-auto size-2 rounded-full bg-amber-500" />}
        </NavLink>
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
};

interface AppSidebarProps {
  groups: NavGroup[];
  version: string;
}

export const AppSidebar = ({ groups, version }: AppSidebarProps) => (
  <Sidebar collapsible="icon" className="select-none">
    <SidebarHeader>
      <SidebarMenu>
        <SidebarMenuItem>
          <div className="flex items-center gap-2 p-1.5">
            <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground group-data-[collapsible=icon]:size-6">
              <Send className="size-4" />
            </span>
            <span className="truncate font-semibold group-data-[collapsible=icon]:hidden">
              Jellyfin Telegram
            </span>
          </div>
        </SidebarMenuItem>
      </SidebarMenu>
    </SidebarHeader>
    <SidebarContent>
      {groups.map(({ title, items }) => (
        <SidebarGroup key={title}>
          <SidebarGroupLabel>{title}</SidebarGroupLabel>
          <SidebarMenu>
            {items.map((item) => (
              <SidebarLink key={item.path} item={item} />
            ))}
          </SidebarMenu>
        </SidebarGroup>
      ))}
    </SidebarContent>
    <SidebarFooter>
      <p className="truncate px-2 text-xs text-muted-foreground group-data-[collapsible=icon]:hidden">
        {version}
      </p>
    </SidebarFooter>
    <SidebarRail />
  </Sidebar>
);
