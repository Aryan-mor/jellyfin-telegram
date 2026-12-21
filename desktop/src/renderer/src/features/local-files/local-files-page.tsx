import { RefreshCw } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router";
import { toast } from "sonner";
import { FolderList } from "@/components/folder-list";
import { Notice } from "@/components/notice";
import { EmptyNote, Page, Section } from "@/components/page";
import { StatCard } from "@/components/stat-card";
import { Button } from "@/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { messageOf, useAction } from "@/hooks/use-action";
import { clockTime, count, fileSize, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { Category } from "./file-list";
import { allFiles, filtered, isShown, totalSize, type FileFilter } from "./files";
import { useLocalActions, useLocalFiles } from "./queries";
import type { LocalFile, LocalFiles } from "./schema";

const Totals = ({ totals: { local, busy, synced, problem } }: Pick<LocalFiles, "totals">) => (
  <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
    <StatCard
      label={t("Only on this computer")}
      value={String(local.count)}
      note={
        local.count > 0
          ? t("{{size}} to free once uploaded", { size: fileSize(local.bytes) })
          : t("Nothing is waiting")
      }
    />
    <StatCard
      label={t("On the way")}
      value={String(busy.count)}
      note={busy.count > 0 ? fileSize(busy.bytes) : t("Nothing is being sent")}
    />
    <StatCard
      label={t("In Telegram")}
      value={String(synced.count)}
      note={
        synced.count > 0
          ? t("{{size}} can be deleted from here", { size: fileSize(synced.bytes) })
          : t("Nothing yet")
      }
    />
    {problem.count > 0 && (
      <StatCard
        label={t("Needs a look")}
        value={String(problem.count)}
        note={t("Open the list to see why")}
      />
    )}
  </div>
);

const scanText = ({ scanning, scanned }: LocalFiles) => {
  if (scanning) {
    return t("Scanning…");
  }
  return scanned > 0 ? t("Scanned at {{time}}", { time: clockTime(scanned) }) : undefined;
};

const Folders = ({ view }: { view: LocalFiles }) => {
  const { refetch } = useLocalFiles();
  const { busy, start } = useAction<"scan">();
  const change = async (path: string, body: Record<string, unknown>) => {
    await write(path, body);
    await refetch();
  };
  return (
    <Section
      title={t("Folders")}
      text={scanText(view)}
      actions={
        <Button
          size="sm"
          variant="outline"
          loading={busy !== null || view.scanning}
          onClick={() => {
            start("scan", () => change("/panel/local/scan", {}));
          }}
        >
          <RefreshCw />
          {t("Scan now")}
        </Button>
      }
    >
      <FolderList
        folders={view.folders.map(({ path, error, files, bytes }) => ({
          path,
          error,
          summary: joined([count(files, "video"), fileSize(bytes)]),
        }))}
        empty={t("No folder yet. Add the folder that holds your films or series.")}
        placeholder="D:\Library\Movie"
        onAdd={async (add) => {
          await change("/panel/local/folder", { add });
          toast(t("Folder added. Scanning it now."));
        }}
        onRemove={(remove) => change("/panel/local/folder", { remove })}
      />
    </Section>
  );
};

const filterNames = (): { filter: FileFilter; name: string }[] => [
  { filter: "all", name: t("All") },
  { filter: "local", name: t("Only here") },
  { filter: "busy", name: t("On the way") },
  { filter: "synced", name: t("In Telegram") },
  { filter: "problem", name: t("Needs a look") },
];

interface FilterTabsProps {
  files: LocalFile[];
  value: FileFilter;
  onChange: (filter: FileFilter) => void;
}

const FilterTabs = ({ files, value, onChange }: FilterTabsProps) => (
  <Tabs value={value}>
    <TabsList>
      {filterNames().map(({ filter, name }) => (
        <TabsTrigger
          key={filter}
          value={filter}
          onClick={() => {
            onChange(filter);
          }}
        >
          {name} {files.filter((file) => isShown(file, filter)).length}
        </TabsTrigger>
      ))}
    </TabsList>
  </Tabs>
);

const emptyText = (hasFolders: boolean, filter: FileFilter) => {
  if (!hasFolders) {
    return t("Add a folder above to see its videos.");
  }
  return filter === "all" ? t("No videos found in these folders yet.") : t("Nothing here.");
};

const Files = ({ view }: { view: LocalFiles }) => {
  const [filter, setFilter] = useState<FileFilter>("all");
  const actions = useLocalActions();
  const files = allFiles(view.categories);
  const local = files.filter(({ status }) => status === "local");
  const synced = files.filter(({ status }) => status === "synced");
  const shown = filtered(view.categories, filter);
  return (
    <Section title={t("Files")}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <FilterTabs files={files} value={filter} onChange={setFilter} />
        <div className="flex flex-wrap gap-2">
          <Button
            size="sm"
            disabled={local.length === 0 || view.problem !== ""}
            loading={actions.busy === "upload"}
            onClick={() => {
              actions.upload(local);
            }}
          >
            {t("Upload everything that is only here ({{count}}, {{size}})", {
              count: local.length,
              size: fileSize(totalSize(local)),
            })}
          </Button>
          <Button
            size="sm"
            variant="destructive"
            disabled={synced.length === 0}
            loading={actions.busy === "delete"}
            onClick={() => {
              actions.remove(synced);
            }}
          >
            {t("Delete every local copy that is in Telegram ({{count}})", {
              count: synced.length,
            })}
          </Button>
        </div>
      </div>
      {shown.map((category) => (
        <Category key={`${category.id}/${filter}`} category={category} actions={actions} />
      ))}
      {shown.length === 0 && <EmptyNote>{emptyText(view.folders.length > 0, filter)}</EmptyNote>}
    </Section>
  );
};

export const LocalFilesPage = () => {
  const { data: view, error } = useLocalFiles();
  return (
    <Page
      title={t("Local files")}
      text={t(
        "Videos already on this computer, sorted into films and series. Nothing is uploaded or deleted until you press a button.",
      )}
    >
      {error && <Notice tone="bad">{messageOf(error)}</Notice>}
      {view && (
        <>
          <Totals totals={view.totals} />
          {view.problem !== "" && (
            <Notice
              tone="warn"
              action={
                <Button size="sm" variant="outline" asChild>
                  <Link to="/accounts">{t("Accounts")}</Link>
                </Button>
              }
            >
              {view.problem}
            </Notice>
          )}
          <Folders view={view} />
          <Files view={view} />
        </>
      )}
    </Page>
  );
};
