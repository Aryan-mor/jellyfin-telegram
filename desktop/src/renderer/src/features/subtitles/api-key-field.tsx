import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { WebLink } from "@/components/web-link";
import { t } from "@/lib/i18n";

interface ApiKeyFieldProps {
  label: string;
  help: string;
  link: { url: string; text: string };
  /** The service has a key. It never sends the key back. */
  saved: boolean;
  /** The new key, or null while the saved one stays. */
  value: string | null;
  onChange: (value: string | null) => void;
  onRemove: () => void;
  disabled: boolean;
}

/** A key for another site. A saved key only shows that it is there. */
export const ApiKeyField = ({
  label,
  help,
  link,
  saved,
  value,
  onChange,
  onRemove,
  disabled,
}: ApiKeyFieldProps) => (
  <div className="space-y-1.5">
    <div className="text-sm font-medium">{label}</div>
    <div className="flex items-center gap-2">
      {saved && value === null ? (
        <>
          <StatusBadge tone="ok">{t("Entered")}</StatusBadge>
          <Button
            size="sm"
            variant="ghost"
            disabled={disabled}
            onClick={() => {
              onChange("");
            }}
          >
            {t("Replace")}
          </Button>
          <Button size="sm" variant="ghost" disabled={disabled} onClick={onRemove}>
            {t("Remove")}
          </Button>
        </>
      ) : (
        <>
          <Input
            dir="ltr"
            type="password"
            autoComplete="off"
            className="max-w-md"
            aria-label={label}
            value={value ?? ""}
            onChange={(event) => {
              onChange(event.target.value);
            }}
          />
          {saved && (
            <Button
              size="sm"
              variant="ghost"
              disabled={disabled}
              onClick={() => {
                onChange(null);
              }}
            >
              {t("Cancel")}
            </Button>
          )}
        </>
      )}
    </div>
    <p className="text-xs text-muted-foreground">
      {help} <WebLink url={link.url}>{link.text}</WebLink>
    </p>
  </div>
);
