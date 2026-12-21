import { useState } from "react";
import { toast } from "sonner";
import { z } from "zod";
import { ChannelName } from "@/components/channel-name";
import { FolderList } from "@/components/folder-list";
import { Notice } from "@/components/notice";
import { EmptyNote, Page, Section } from "@/components/page";
import { StatusBadge, type Tone } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableRow } from "@/components/ui/table";
import { messageOf, useAction } from "@/hooks/use-action";
import { count } from "@/lib/format";
import { t } from "@/lib/i18n";
import { ask, write } from "@/lib/service";
import { number } from "@/lib/service-schema";
import { useHomeVideos, type HomeVideos } from "./queries";

const SHOWN_FILES = 80;
const queuedSchema = z.object({ queued: number });

const toneOf = (status: string): Tone => {
  if (/error|fail|problem/i.test(status)) {
    return "bad";
  }
  return /sent|synced|done|in telegram/i.test(status) ? "ok" : "warn";
};

const ChannelCard = ({ home }: { home: HomeVideos }) => {
  const { refetch } = useHomeVideos();
  const { busy, start } = useAction<"save">();
  const [channel, setChannel] = useState("");
  const save = async () => {
    await write("/panel/home/channel", { channel: channel.trim() });
    setChannel("");
    toast(t("Saved. Restart to use it."));
    await refetch();
  };
  return (
    <Section
      title={t("Channel")}
      text={t("A private channel only for these files. Saving it needs a restart.")}
    >
      {home.channel !== 0 && <ChannelName name={home.title} id={home.channel} />}
      <div className="flex gap-2">
        <Input
          dir="ltr"
          aria-label={t("Channel link")}
          value={channel}
          placeholder={t("https://t.me/c/1234567890/5 or -100…")}
          onChange={(event) => {
            setChannel(event.target.value);
          }}
        />
        <Button
          disabled={channel.trim() === ""}
          loading={busy !== null}
          onClick={() => {
            start("save", save);
          }}
        >
          {t("Save")}
        </Button>
      </div>
    </Section>
  );
};

const FoldersCard = ({ home }: { home: HomeVideos }) => {
  const { refetch } = useHomeVideos();
  const { busy, start } = useAction<"sync">();
  const change = async (body: Record<string, unknown>) => {
    await write("/panel/home/folder", body);
    await refetch();
  };
  const sync = async () => {
    const { queued } = await ask("/panel/home/sync", {}, queuedSchema);
    toast(
      queued > 0
        ? t("Queued {{count}}", { count: count(queued, "file") })
        : t("Nothing new to send"),
    );
  };
  return (
    <Section
      title={t("Folders")}
      actions={
        <Button
          size="sm"
          variant="outline"
          loading={busy !== null}
          onClick={() => {
            start("sync", sync);
          }}
        >
          {t("Sync into the channel")}
        </Button>
      }
    >
      <FolderList
        folders={home.folders.map((folder) => ({
          ...folder,
          summary: count(folder.files, "file"),
        }))}
        empty={t("No folder yet.")}
        placeholder="D:\Home\Videos"
        onAdd={(path) => change({ path })}
        onRemove={(path) => change({ path, remove: true })}
      />
    </Section>
  );
};

const FilesCard = ({ files }: { files: HomeVideos["files"] }) => (
  <Section title={t("Files")}>
    <Table>
      <TableBody>
        {files.slice(0, SHOWN_FILES).map(({ name, note, status }) => (
          <TableRow key={name}>
            <TableCell className="whitespace-normal">
              {name}
              {note !== "" && <div className="text-xs text-muted-foreground">{note}</div>}
            </TableCell>
            <TableCell className="text-end">
              <StatusBadge tone={toneOf(status)}>{status}</StatusBadge>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
    {files.length > SHOWN_FILES && (
      <EmptyNote>{t("And {{count}} more.", { count: files.length - SHOWN_FILES })}</EmptyNote>
    )}
  </Section>
);

export const HomeVideosPage = () => {
  const { data: home, error } = useHomeVideos();
  return (
    <Page
      title={t("Home videos")}
      text={t(
        "Personal videos and photos. They get their own Telegram channel, and a Jellyfin library called Home Videos and Photos.",
      )}
    >
      {error && <Notice tone="bad">{messageOf(error)}</Notice>}
      {home && (
        <>
          {home.problem !== "" && <Notice tone="bad">{home.problem}</Notice>}
          <ChannelCard home={home} />
          <FoldersCard home={home} />
          {home.files.length > 0 && <FilesCard files={home.files} />}
        </>
      )}
    </Page>
  );
};
