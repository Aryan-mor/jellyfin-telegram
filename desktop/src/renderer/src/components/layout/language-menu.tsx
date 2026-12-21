import { Languages } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { messageOf } from "@/hooks/use-action";
import { setUiLanguage, t, UI_LANGUAGES, useUiLanguage, type UiLanguage } from "@/lib/i18n";
import { write } from "@/lib/service";

// The service keeps the language too, so another computer starts with the same one.
const choose = async (language: UiLanguage) => {
  setUiLanguage(language);
  try {
    await write("/panel/ui-language", { language });
  } catch (error) {
    toast.error(messageOf(error));
  }
};

export const LanguageMenu = () => (
  <DropdownMenu>
    <DropdownMenuTrigger asChild>
      <Button variant="ghost" size="icon" aria-label={t("Language")}>
        <Languages />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end">
      <DropdownMenuRadioGroup value={useUiLanguage()}>
        {UI_LANGUAGES.map(({ code, native }) => (
          <DropdownMenuRadioItem
            key={code}
            value={code}
            onSelect={() => {
              void choose(code);
            }}
          >
            {native}
          </DropdownMenuRadioItem>
        ))}
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
);
