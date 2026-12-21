import { FolderField } from "@/components/folder-field";
import { ErrorNote } from "@/components/page";
import { messageOf } from "@/hooks/use-action";
import { useSettled } from "@/hooks/use-settled";
import { fileSize, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { useDefaultFolder, useFolderCheck } from "./queries";

interface FolderQuestionProps {
  value: string;
  onChange: (folder: string) => void;
}

const Check = ({ path }: { path: string }) => {
  const { data, error } = useFolderCheck(path);
  if (error) {
    return <ErrorNote>{messageOf(error)}</ErrorNote>;
  }
  if (!data) {
    return null;
  }
  const free = fileSize(data.free);
  return data.low ? (
    <ErrorNote>{t("Only {{free}} free. At least 10 GB is recommended.", { free })}</ErrorNote>
  ) : (
    <p className="text-sm text-muted-foreground">
      {joined([t("{{free}} free", { free }), data.exists ? "" : t("The folder will be created.")])}
    </p>
  );
};

/** The folder for everything the service keeps. */
export const FolderQuestion = ({ value, onChange }: FolderQuestionProps) => {
  const usual = useDefaultFolder();
  const typed = value.trim();
  const path = useSettled(typed === "" ? usual : typed);
  return (
    <div className="space-y-2">
      <div>
        <h2 className="text-sm font-medium">{t("Where to keep the files")}</h2>
        <p className="text-sm text-muted-foreground">
          {t(
            "One folder for Jellyfin, Seerr, the cache and the library. Pick a drive with enough free space.",
          )}
        </p>
      </div>
      <FolderField
        label={t("Where to keep the files")}
        value={value}
        placeholder={usual}
        onChange={onChange}
      />
      <Check path={path} />
    </div>
  );
};
