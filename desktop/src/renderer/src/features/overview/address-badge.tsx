import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";
import { addressKind, type AddressKind } from "./address-kind";

const LOOK: Record<AddressKind, { label: () => string; hint: () => string; className: string }> = {
  tailscale: {
    label: () => t("Global · Tailscale"),
    hint: () => t("Works from anywhere on your Tailscale network"),
    className: "bg-primary/10 text-primary ring-1 ring-inset ring-primary/20",
  },
  global: {
    label: () => t("Global"),
    hint: () => t("Works from anywhere on the internet"),
    className: "bg-primary/10 text-primary ring-1 ring-inset ring-primary/20",
  },
  local: {
    label: () => t("Local"),
    hint: () => t("Works only on the same Wi-Fi or home network"),
    className: "bg-success/10 text-success-text ring-1 ring-inset ring-success/20",
  },
  "this-pc": {
    label: () => t("This PC"),
    hint: () => t("Works only on the computer that runs Kino"),
    className: "bg-muted text-muted-foreground ring-1 ring-inset ring-border",
  },
};

/** A pill that says where an address works. */
export const AddressBadge = ({ url }: { url: string }) => {
  const kind = addressKind(url);
  const look = LOOK[kind];
  return (
    <span
      data-kind={kind}
      title={look.hint()}
      className={cn(
        "inline-flex shrink-0 items-center rounded-md px-1.5 py-0.5 text-[11px] leading-none font-medium whitespace-nowrap",
        look.className,
      )}
    >
      {look.label()}
    </span>
  );
};
