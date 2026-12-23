import { FolderOpen } from "lucide-react";
import type { ReactNode } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useConnection } from "@/features/connect/queries";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";

interface FolderFieldProps {
  label: string;
  value: string;
  onChange: (path: string) => void;
  placeholder?: string;
  children?: ReactNode;
}

/**
 * A folder of the computer where the service runs. The folder window of this computer only helps
 * when both are the same one, so for a service elsewhere the path is typed.
 */
export const FolderField = ({
  label,
  value,
  onChange,
  placeholder,
  children,
}: FolderFieldProps) => {
  const connection = useConnection().data;
  const local = connection !== undefined && "local" in connection && connection.local;

  const pick = async () => {
    try {
      const path = await window.desktop.pickFolder();
      if (path !== null) {
        onChange(path);
      }
    } catch (error) {
      toast.error(messageOf(error));
    }
  };

  return (
    <div className="flex gap-2">
      <Input
        dir="ltr"
        aria-label={label}
        value={value}
        placeholder={placeholder}
        onChange={(event) => {
          onChange(event.target.value);
        }}
      />
      {local && (
        <Button
          variant="outline"
          onClick={() => {
            void pick();
          }}
        >
          <FolderOpen />
          {t("Browse")}
        </Button>
      )}
      {children}
    </div>
  );
};
