import { useState } from "react";
import { confirm } from "@/components/confirm";
import { FolderField } from "@/components/folder-field";
import { EmptyNote, ErrorNote } from "@/components/page";
import { Button } from "@/components/ui/button";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";

interface Folder {
  path: string;
  error: string;
  summary: string;
}

interface FolderListProps {
  folders: Folder[];
  empty: string;
  placeholder: string;
  onAdd: (path: string) => Promise<unknown>;
  onRemove: (path: string) => Promise<unknown>;
}

/** Folders the service looks into, with a way to add and remove them. */
export const FolderList = ({ folders, empty, placeholder, onAdd, onRemove }: FolderListProps) => {
  const { busy, start } = useAction<"add" | "remove">();
  const [path, setPath] = useState("");

  const remove = async (folder: string) => {
    const agreed = await confirm({
      title: t("Remove this folder?"),
      text: t("Its files on this computer are not touched."),
      button: t("Remove"),
      danger: true,
    });
    if (agreed) {
      await onRemove(folder);
    }
  };

  return (
    <>
      <ul className="divide-y">
        {folders.map((folder) => (
          <li key={folder.path} className="flex items-center justify-between gap-4 py-2">
            <div className="min-w-0">
              <code dir="ltr" className="block truncate text-sm">
                {folder.path}
              </code>
              {folder.error === "" ? (
                <p className="text-xs text-muted-foreground">{folder.summary}</p>
              ) : (
                <ErrorNote>{folder.error}</ErrorNote>
              )}
            </div>
            <Button
              size="sm"
              variant="ghost"
              disabled={busy !== null}
              onClick={() => {
                start("remove", () => remove(folder.path));
              }}
            >
              {t("Remove")}
            </Button>
          </li>
        ))}
      </ul>
      {folders.length === 0 && <EmptyNote>{empty}</EmptyNote>}
      <FolderField
        label={t("Add folder")}
        value={path}
        placeholder={placeholder}
        onChange={setPath}
      >
        <Button
          disabled={path.trim() === ""}
          loading={busy === "add"}
          onClick={() => {
            start("add", async () => {
              await onAdd(path.trim());
              setPath("");
            });
          }}
        >
          {t("Add folder")}
        </Button>
      </FolderField>
    </>
  );
};
