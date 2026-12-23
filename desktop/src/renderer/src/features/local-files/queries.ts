import { useQuery } from "@tanstack/react-query";
import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { useAction } from "@/hooks/use-action";
import { count, fileSize } from "@/lib/format";
import { t } from "@/lib/i18n";
import { ask, read, write } from "@/lib/service";
import { totalSize } from "./files";
import { localFilesSchema, localResultSchema, type LocalFile, type LocalResult } from "./schema";

export const useLocalFiles = () =>
  useQuery({
    queryKey: ["service", "local-files"],
    queryFn: () => read("/panel/local", localFilesSchema),
    refetchInterval: 4000,
  });

const tellQueued = ({ done, bytes, skipped }: LocalResult) => {
  if (done === 0) {
    toast(t("Nothing to queue. {{count}} were already sent or waiting.", { count: skipped }));
    return;
  }
  toast(t("Queued {{files}} ({{size}})", { files: count(done, "file"), size: fileSize(bytes) }), {
    description:
      skipped > 0
        ? t("{{count}} skipped, already sent or waiting.", { count: skipped })
        : undefined,
  });
};

const tellDeleted = ({ done, bytes, errors }: LocalResult) => {
  if (done === 0) {
    toast.error(t("Nothing was deleted."), { description: errors.slice(0, 3).join(" ") });
    return;
  }
  toast(
    t("Deleted {{files}} and freed {{size}}", {
      files: count(done, "file"),
      size: fileSize(bytes),
    }),
    {
      description:
        errors.length > 0
          ? t("Kept {{count}}: {{detail}}", {
              count: errors.length,
              detail: errors.slice(0, 2).join(" "),
            })
          : undefined,
    },
  );
};

const agreesToDelete = (files: LocalFile[]) => {
  const [only] = files;
  const single = files.length === 1 && only !== undefined;
  return confirm({
    title: t("Delete from this computer?"),
    text: t(
      "This deletes {{what}} ({{size}}) from this computer for good. It is already in the Telegram channel, and the copy there stays.",
      { what: single ? only.name : count(files.length, "file"), size: fileSize(totalSize(files)) },
    ),
    button: t("Delete"),
    danger: true,
  });
};

type LocalAction = "cancel" | "delete" | "upload";

const idsOf = (files: LocalFile[]) => files.map(({ id }) => id);

/** What can be done with files, one thing at a time. */
export const useLocalActions = () => {
  const { refetch } = useLocalFiles();
  const { busy, start } = useAction<LocalAction>();

  const upload = async (files: LocalFile[]) => {
    tellQueued(await ask("/panel/local/upload", { ids: idsOf(files) }, localResultSchema));
    await refetch();
  };

  const remove = async (files: LocalFile[]) => {
    if (await agreesToDelete(files)) {
      tellDeleted(await ask("/panel/local/delete", { ids: idsOf(files) }, localResultSchema));
      await refetch();
    }
  };

  const cancel = async (file: LocalFile) => {
    await write("/panel/local/cancel", { ids: [file.id] });
    toast(t("Taken out of the line"));
    await refetch();
  };

  return {
    busy,
    upload: (files: LocalFile[]) => {
      start("upload", () => upload(files));
    },
    remove: (files: LocalFile[]) => {
      start("delete", () => remove(files));
    },
    cancel: (file: LocalFile) => {
      start("cancel", () => cancel(file));
    },
  };
};

export type LocalActions = ReturnType<typeof useLocalActions>;
