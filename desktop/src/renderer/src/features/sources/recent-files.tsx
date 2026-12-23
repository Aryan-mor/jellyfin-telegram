import { EmptyNote, Section } from "@/components/page";
import { StatusBadge, type Tone } from "@/components/status-badge";
import { Table, TableBody, TableCell, TableRow } from "@/components/ui/table";
import { ago, channelNumber, fileSize, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import type { RecentFile, Source, SourcesKind } from "./schema";
import { sourceName } from "./source-name";
import type { SourcesView } from "./view";

const statusOf = (kind: SourcesKind, state: string): { label: string; tone: Tone } => {
  if (kind === "files") {
    return state === "copied"
      ? { label: t("copied"), tone: "ok" }
      : { label: t("skipped"), tone: "warn" };
  }
  switch (state) {
    case "done":
      return { label: t("forwarded"), tone: "ok" };
    case "skipped":
      return { label: t("skipped"), tone: "warn" };
    case "gave_up":
      return { label: t("gave up"), tone: "bad" };
    case "fetched":
      return { label: t("forwarding"), tone: "info" };
    case "pending":
      return { label: t("opening"), tone: "info" };
    default:
      return { label: state === "" ? t("waiting") : state, tone: "info" };
  }
};

interface RecentRowProps {
  kind: SourcesKind;
  file: RecentFile;
  channel?: Source;
}

const RecentRow = ({ kind, file, channel }: RecentRowProps) => {
  const { label, tone } = statusOf(kind, file.state);
  const number = channel ? channelNumber(channel.channelId) : "";
  const name = channel ? sourceName(channel) : "";
  return (
    <TableRow>
      <TableCell className="max-w-xl">
        <div className="truncate">{kind === "news" ? file.url : file.name}</div>
        <div className="truncate text-xs text-muted-foreground" title={number}>
          {joined([
            name === "" ? number : name,
            kind === "files" && file.size > 0 ? fileSize(file.size) : "",
            file.updated > 0 ? ago(file.updated) : "",
            file.error === "" ? file.detail : file.error,
          ])}
        </div>
      </TableCell>
      <TableCell className="text-end">
        <StatusBadge tone={tone}>{label}</StatusBadge>
      </TableCell>
    </TableRow>
  );
};

/** What was copied or skipped last. */
export const RecentFiles = ({ view: { kind, recent, channels } }: { view: SourcesView }) => (
  <Section title={t("Recent")}>
    <Table>
      <TableBody>
        {recent.map((file, index) => (
          <RecentRow
            key={index}
            kind={kind}
            file={file}
            channel={channels.find(({ id }) => id === file.sourceId)}
          />
        ))}
      </TableBody>
    </Table>
    {recent.length === 0 && (
      <EmptyNote>{kind === "news" ? t("Nothing opened yet.") : t("Nothing copied yet.")}</EmptyNote>
    )}
  </Section>
);
