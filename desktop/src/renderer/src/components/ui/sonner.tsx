import { Toaster as Sonner } from "sonner";
import { directionOf, useUiLanguage } from "@/lib/i18n";
import { useTheme } from "@/lib/theme";

/** Short messages in the corner of the window. */
export const Toaster = () => {
  const direction = directionOf(useUiLanguage());
  return (
    <Sonner
      theme={useTheme()}
      dir={direction}
      position={direction === "rtl" ? "bottom-left" : "bottom-right"}
      className="toaster group [&_div[data-content]]:w-full [--normal-bg:var(--popover)] [--normal-border:var(--border)] [--normal-text:var(--popover-foreground)]"
    />
  );
};
