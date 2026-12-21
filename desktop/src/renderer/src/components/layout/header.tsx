import { Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { t } from "@/lib/i18n";
import { LanguageMenu } from "./language-menu";
import { ThemeMenu } from "./theme-menu";

/** The bar above every screen. */
export const Header = ({ onSearch }: { onSearch: () => void }) => (
  <header className="sticky top-0 z-40 flex h-14 items-center gap-3 border-b bg-background/80 px-4 backdrop-blur-lg">
    <SidebarTrigger variant="outline" aria-label={t("Open menu")} />
    <Separator orientation="vertical" className="h-6!" />
    <Button
      variant="outline"
      size="sm"
      className="w-56 justify-start font-normal text-muted-foreground"
      onClick={onSearch}
    >
      <Search />
      <span className="flex-1 truncate text-start">{t("Go to a screen")}</span>
      <kbd dir="ltr" className="rounded border bg-muted px-1.5 text-[10px]">
        Ctrl K
      </kbd>
    </Button>
    <div className="ms-auto flex items-center gap-1">
      <LanguageMenu />
      <ThemeMenu />
    </div>
  </header>
);
