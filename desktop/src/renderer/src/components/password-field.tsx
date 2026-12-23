import { Check, Copy, Eye, EyeOff } from "lucide-react";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";

export const MASK = "••••••••";

/** A secret that stays hidden until asked for, and can be copied while hidden. */
export const PasswordField = ({ label, value }: { label?: string; value: string }) => {
  const [shown, setShown] = useState(false);
  const [copied, setCopied] = useState(false);
  useEffect(() => {
    if (!copied) {
      return undefined;
    }
    const timer = setTimeout(() => {
      setCopied(false);
    }, 2000);
    return () => {
      clearTimeout(timer);
    };
  }, [copied]);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      toast(t("Copied"));
    } catch (error) {
      toast.error(messageOf(error));
    }
  };
  let text = shown ? value : MASK;
  if (value === "") {
    text = "—";
  }
  const toggle = shown ? t("Hide password") : t("Show password");
  return (
    <div className="flex items-center gap-2">
      <div className="min-w-0 flex-1">
        {label !== undefined && <div className="text-xs text-muted-foreground">{label}</div>}
        <code dir="ltr" className="block truncate text-sm" data-testid="password-value">
          {text}
        </code>
      </div>
      <Button
        size="sm"
        variant="ghost"
        disabled={value === ""}
        aria-label={toggle}
        aria-pressed={shown}
        title={toggle}
        onClick={() => {
          setShown((s) => !s);
        }}
      >
        {shown ? <EyeOff /> : <Eye />}
      </Button>
      <Button
        size="sm"
        variant="outline"
        disabled={value === ""}
        aria-label={t("Copy password")}
        onClick={() => {
          void copy();
        }}
      >
        {copied ? <Check /> : <Copy />}
        {copied ? t("Copied") : t("Copy")}
      </Button>
    </div>
  );
};
