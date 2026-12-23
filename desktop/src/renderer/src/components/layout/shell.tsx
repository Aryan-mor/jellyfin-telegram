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

/** The frame around every screen of a running service. */
export const Shell = ({ state, serviceVersion }: ShellProps) => {
  const [searching, setSearching] = useState(false);
  const groups = navigation(state);
  return (
    <SidebarProvider>
      <AppSidebar groups={groups} version={serviceVersion} />
      <SidebarInset className="min-w-0">
        <Header
          onSearch={() => {
            setSearching(true);
          }}
        />
        <main className="space-y-4 p-4">
          <Banners state={state} serviceVersion={serviceVersion} />
          <Outlet context={state} />
        </main>
      </SidebarInset>
      <GoToScreen groups={groups} open={searching} onOpenChange={setSearching} />
    </SidebarProvider>
  );
};
