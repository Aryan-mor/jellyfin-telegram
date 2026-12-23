import { Disclosure } from "@/components/disclosure";
import { Button } from "@/components/ui/button";
import { count, fileSize, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { FileRow } from "./file-row";
import { groupName, totalSize } from "./files";
import type { LocalActions } from "./queries";
import type { LocalCategory, LocalGroup } from "./schema";

const SHOWS = "shows";

interface GroupProps {
  group: LocalGroup;
  isShow: boolean;
  actions: LocalActions;
}

const Group = ({ group, isShow, actions }: GroupProps) => {
  const { files } = group;
  const [first] = files;
  if (files.length === 1 && first && !isShow) {
    return <FileRow file={first} actions={actions} />;
  }
  const local = files.filter(({ status }) => status === "local");
  const synced = files.filter(({ status }) => status === "synced");
  return (
    <Disclosure
      nested
      title={groupName(group)}
      meta={joined([
        count(files.length, isShow ? "episode" : "file"),
        fileSize(totalSize(files)),
        synced.length > 0 ? t("{{count}} in Telegram", { count: synced.length }) : "",
      ])}
      actions={
        <>
          {local.length > 0 && (
            <Button
              size="sm"
              variant="outline"
              onClick={() => {
                actions.upload(local);
              }}
            >
              {t("Upload {{count}}", { count: local.length })}
            </Button>
          )}
          {synced.length > 0 && (
            <Button
              size="sm"
              variant="ghost"
              className="text-destructive"
              onClick={() => {
                actions.remove(synced);
              }}
            >
              {t("Delete {{count}} local", { count: synced.length })}
            </Button>
          )}
        </>
      }
    >
      {files.map((file) => (
        <FileRow key={file.id} file={file} actions={actions} />
      ))}
    </Disclosure>
  );
};

interface CategoryProps {
  category: LocalCategory;
  actions: LocalActions;
}

/** The films, the series or another kind, each with its files. */
export const Category = ({ category: { id, label, groups }, actions }: CategoryProps) => {
  const files = groups.flatMap((group) => group.files);
  return (
    <Disclosure
      defaultOpen
      title={label}
      meta={joined([count(files.length, "file"), fileSize(totalSize(files))])}
    >
      {groups.map((group) => (
        <Group
          key={`${group.title}/${group.year}`}
          group={group}
          isShow={id === SHOWS}
          actions={actions}
        />
      ))}
    </Disclosure>
  );
};
