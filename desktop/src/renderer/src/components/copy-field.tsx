import { Copy } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";

const copy = async (value: string) => {
  try {
    await navigator.clipboard.writeText(value);
    toast(t("Copied"));
  } catch (error) {
    toast.error(messageOf(error));
  }
};

/** A value people copy into another app. */
export const CopyField = ({ label, value }: { label?: string; value: string }) => (
  <div className="flex items-center gap-2">
    <div className="min-w-0 flex-1">
      {label !== undefined && <div className="text-xs text-muted-foreground">{label}</div>}
      <code dir="ltr" className="block truncate text-sm">
        {value === "" ? "—" : value}
      </code>
    </div>
    <Button
      size="sm"
      variant="outline"
      disabled={value === ""}
      onClick={() => {
        void copy(value);
      }}
    >
      <Copy />
      {t("Copy")}
    </Button>
  </div>
);
