import { useEffect } from "react";
import { useNavigate } from "react-router";
import {
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { t } from "@/lib/i18n";
import type { NavGroup, NavItem } from "./navigation";

interface GoToScreenProps {
  groups: NavGroup[];
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

const screensOf = (item: NavItem) => item.screens ?? [item];

/** A list of every screen with a search, opened with Ctrl K. */
export const GoToScreen = ({ groups, open, onOpenChange }: GoToScreenProps) => {
  const navigate = useNavigate();

  useEffect(() => {
    const toggle = (event: KeyboardEvent) => {
      if (event.key === "k" && (event.metaKey || event.ctrlKey)) {
        event.preventDefault();
        onOpenChange(!open);
      }
    };
    document.addEventListener("keydown", toggle);
    return () => {
      document.removeEventListener("keydown", toggle);
    };
  }, [open, onOpenChange]);

  return (
    <CommandDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t("Go to a screen")}
      description={t("Search")}
    >
      <CommandInput placeholder={t("Search")} />
      <CommandList>
        <CommandEmpty>{t("Nothing found")}</CommandEmpty>
        {groups.map(({ title, items }) => (
          <CommandGroup key={title} heading={title}>
            {items.flatMap(screensOf).map((item) => (
              <CommandItem
                key={item.path}
                value={`${title} ${item.label}`}
                onSelect={() => {
                  onOpenChange(false);
                  void navigate(item.path);
                }}
              >
                <item.icon />
                {item.label}
              </CommandItem>
            ))}
          </CommandGroup>
        ))}
      </CommandList>
    </CommandDialog>
  );
};
