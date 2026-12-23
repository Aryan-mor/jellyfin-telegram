import type { ReactNode } from "react";
import { Progress } from "@/components/progress";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { fileSize, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";
import { fileTitle } from "./files";
import type { LocalActions } from "./queries";
import type { LocalFile } from "./schema";

interface FileProps {
  file: LocalFile;
  actions: LocalActions;
}

const FileButton = ({ children, onClick }: { children: ReactNode; onClick: () => void }) => (
  <Button size="sm" variant="outline" onClick={onClick}>
    {children}
  </Button>
);

const FileStatus = ({ file, actions }: FileProps) => {
  const upload = () => {
    actions.upload([file]);
  };
  const cancel = () => {
    actions.cancel(file);
  };
  switch (file.status) {
    case "local":
      return (
        <>
          <StatusBadge>{t("Only here")}</StatusBadge>
          <FileButton onClick={upload}>{t("Upload")}</FileButton>
        </>
      );
    case "waiting":
      return (
        <>
          <StatusBadge>{t("Waiting")}</StatusBadge>
          <FileButton onClick={cancel}>{t("Cancel")}</FileButton>
        </>
      );
    case "uploading":
      return <StatusBadge>{t("Uploading")}</StatusBadge>;
    case "checking":
      return <StatusBadge>{t("In Telegram, checking")}</StatusBadge>;
    case "synced":
      return (
        <>
          <StatusBadge tone="ok">{t("In Telegram")}</StatusBadge>
          <FileButton
            onClick={() => {
              actions.remove([file]);
            }}
          >
            {t("Delete local copy")}
          </FileButton>
        </>
      );
    case "problem":
      return (
        <>
          <StatusBadge tone="bad">{t("Needs a look")}</StatusBadge>
          {file.state === "mismatch" && (
            <FileButton onClick={upload}>{t("Upload again")}</FileButton>
          )}
          <FileButton onClick={cancel}>{t("Cancel")}</FileButton>
        </>
      );
    default:
      return null;
  }
};

const Upload = ({ file: { progress, total } }: { file: LocalFile }) => {
  const label = t("{{done}} of {{total}}", { done: fileSize(progress), total: fileSize(total) });
  return (
    <div className="max-w-sm space-y-1 pt-1">
      <Progress percent={(progress / total) * 100} label={label} />
      <div className="text-xs text-muted-foreground">{label}</div>
    </div>
  );
};

export const FileRow = ({ file, actions }: FileProps) => (
  <div className="flex flex-wrap items-center justify-between gap-2 border-t py-2 first:border-t-0">
    <div className="min-w-0 flex-1">
      <div className="truncate text-sm">{fileTitle(file)}</div>
      <div className="truncate text-xs text-muted-foreground">
        {joined([file.rel, fileSize(file.size)])}
      </div>
      {file.note !== "" && (
        <div
          className={cn(
            "text-xs",
            file.status === "problem" ? "text-destructive" : "text-muted-foreground",
          )}
        >
          {file.note}
        </div>
      )}
      {file.status === "uploading" && file.total > 0 && <Upload file={file} />}
    </div>
    <div className="flex shrink-0 items-center gap-1.5">
      <FileStatus file={file} actions={actions} />
    </div>
  </div>
);
