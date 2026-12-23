import { toast } from "sonner";
import { ChannelName } from "@/components/channel-name";
import { confirm } from "@/components/confirm";
import { ErrorNote } from "@/components/page";
import { SelectField } from "@/components/select-field";
import { StatusBadge, type Tone } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { TableCell, TableRow } from "@/components/ui/table";
import { useAction } from "@/hooks/use-action";
import { ago, handle } from "@/lib/format";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { channelLookBackChoices, FOLLOWS_RULE } from "./look-back";
import { sourceActionPath, useSources } from "./queries";
import type { Source, SourcesKind } from "./schema";
import { sourceName } from "./source-name";

const statusOf = (source: Source, running: boolean): { label: string; tone: Tone } => {
  if (source.noForwards) {
    return { label: t("copying forbidden"), tone: "bad" };
  }
  if (source.error !== "") {
    return { label: t("problem"), tone: "bad" };
  }
  if (!source.enabled) {
    return { label: t("paused"), tone: "warn" };
  }
  if (source.inProgress) {
    return { label: t("going through history"), tone: "info" };
  }
  if (source.lastScan > 0) {
    return { label: t("up to date"), tone: "ok" };
  }
  return { label: running ? t("checking now") : t("waiting for the first check"), tone: "info" };
};

interface RowActionsProps {
  kind: SourcesKind;
  source: Source;
}

const RowActions = ({ kind, source }: RowActionsProps) => {
  const { refetch } = useSources();
  const { busy, start } = useAction<"look-back" | "pause" | "remove" | "strict">();
  const { id, enabled, strict, lookBackDays } = source;

  const change = async (path: string, body: Record<string, unknown> = {}) => {
    await write(path, { id, ...body });
    await refetch();
  };

  const remove = async () => {
    const agreed = await confirm({
      title: t("Remove this channel?"),
      text: t("Nothing more is copied from it. What is already in the library stays."),
      button: t("Remove"),
      danger: true,
    });
    if (agreed) {
      await change(sourceActionPath(kind, "remove"));
      toast(t("Channel removed"));
    }
  };

  return (
    <div className="flex flex-wrap items-center justify-end gap-1">
      <SelectField
        className="w-44"
        label={t("Look back")}
        value={String(lookBackDays ?? FOLLOWS_RULE)}
        choices={channelLookBackChoices(lookBackDays)}
        onChange={(days) => {
          start("look-back", () =>
            change(sourceActionPath(kind, "lookback"), { days: Number(days) }),
          );
        }}
      />
      {!source.noForwards && (
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          onClick={() => {
            start("pause", () => change(sourceActionPath(kind, "pause"), { enabled: !enabled }));
          }}
        >
          {enabled ? t("Pause") : t("Resume")}
        </Button>
      )}
      {kind === "files" && (
        <Button
          size="sm"
          variant="ghost"
          disabled={busy !== null}
          title={t(
            "Strict keeps only files whose name shows a year or an episode number. Use it for a channel that posts everything.",
          )}
          onClick={() => {
            start("strict", () => change("/panel/sources/strict", { strict: !strict }));
          }}
        >
          {strict ? t("Strict: on") : t("Strict: off")}
        </Button>
      )}
      <Button
        size="sm"
        variant="ghost"
        className="text-destructive"
        disabled={busy !== null}
        onClick={() => {
          start("remove", remove);
        }}
      >
        {t("Remove")}
      </Button>
    </div>
  );
};

type ChannelRowProps = RowActionsProps & { running: boolean };

export const ChannelRow = ({ kind, source, running }: ChannelRowProps) => {
  const { label, tone } = statusOf(source, running);
  const { title, username, copied, lastScan, error, channelId } = source;
  return (
    <TableRow>
      <TableCell className="whitespace-normal">
        <ChannelName name={sourceName(source)} id={channelId} username={username} />
        <div className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
          {title !== "" && username !== "" && <span>{handle(username)}</span>}
          <StatusBadge tone={tone}>{label}</StatusBadge>
          <span>
            {kind === "news"
              ? t("{{count}} forwarded", { count: copied })
              : t("{{count}} copied", { count: copied })}
          </span>
          {lastScan > 0 && <span>{t("checked {{when}}", { when: ago(lastScan) })}</span>}
        </div>
        {error !== "" && <ErrorNote>{error}</ErrorNote>}
      </TableCell>
      <TableCell>
        <RowActions kind={kind} source={source} />
      </TableCell>
    </TableRow>
  );
};
