import { useState } from "react";
import { Outlet } from "react-router";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
import { Banners } from "@/features/service/banners";
import type { ServiceState } from "@/features/service/schema";
import { AppSidebar } from "./app-sidebar";
import { GoToScreen } from "./go-to-screen";
import { Header } from "./header";
import { navigation } from "./navigation";

interface ShellProps {
  state: ServiceState;
  serviceVersion: string;
}

/**
 * The frame around every screen of a running service. The header spans the window as its title bar,
 * and only the screen below it scrolls, so the window buttons never cover a scroll bar.
 */
export const Shell = ({ state, serviceVersion }: ShellProps) => {
  const [searching, setSearching] = useState(false);
  const groups = navigation(state);
  return (
    <SidebarProvider className="h-svh flex-col">
      <Header
        onSearch={() => {
          setSearching(true);
        }}
      />
      <div className="flex min-h-0 flex-1">
        <AppSidebar groups={groups} version={serviceVersion} />
        <SidebarInset className="min-w-0 overflow-y-auto">
          <main className="space-y-4 p-4">
            <Banners state={state} serviceVersion={serviceVersion} />
            <Outlet context={state} />
          </main>
        </SidebarInset>
      </div>
      <GoToScreen groups={groups} open={searching} onOpenChange={setSearching} />
    </SidebarProvider>
  );
};
