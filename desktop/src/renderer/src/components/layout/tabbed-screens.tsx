import { Outlet } from "react-router";
import { LinkTabs, type LinkTab } from "@/components/link-tabs";
import { useService } from "@/features/service/use-service";

/** Puts the tabs of a group of screens above the one that is open. */
export const TabbedScreens = ({ screens }: { screens: LinkTab[] }) => (
  <div className="space-y-4">
    <div className="mx-auto w-full max-w-5xl">
      <LinkTabs tabs={screens} />
    </div>
    <Outlet context={useService()} />
  </div>
);
