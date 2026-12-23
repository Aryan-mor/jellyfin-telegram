import { ScrollText, Search } from "lucide-react";
import { NavLink, useLocation } from "react-router";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { t } from "@/lib/i18n";
import { LanguageMenu } from "./language-menu";
import { ThemeMenu } from "./theme-menu";

/** The bar above every screen. It is also the title bar of the window. */
export const Header = ({ onSearch }: { onSearch: () => void }) => {
  const { pathname } = useLocation();
  const onLogs = pathname === "/logs" || pathname.startsWith("/logs/");
  return (
    <header className="title-bar flex h-(--title-bar-height) shrink-0 items-center gap-3 border-b bg-background">
      <SidebarTrigger variant="outline" aria-label={t("Open menu")} />
      <Separator orientation="vertical" className="h-6!" />
      <Button
        variant="outline"
        size="sm"
        className="w-56 min-w-0 shrink justify-start font-normal text-muted-foreground"
        onClick={onSearch}
      >
        <Search />
        <span className="flex-1 truncate text-start">{t("Go to a screen")}</span>
        <kbd dir="ltr" className="hidden rounded border bg-muted px-1.5 text-[10px] sm:inline">
          Ctrl K
        </kbd>
      </Button>
      <div className="ms-auto flex items-center gap-1">
        <Button variant={onLogs ? "secondary" : "outline"} size="sm" asChild>
          <NavLink to="/logs" aria-label={t("Logs")}>
            <ScrollText />
            <span className="hidden sm:inline">{t("Logs")}</span>
          </NavLink>
        </Button>
        <LanguageMenu />
        <ThemeMenu />
      </div>
    </header>
  );
};
