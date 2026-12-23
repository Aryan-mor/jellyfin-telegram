import { toast } from "sonner";
import { ChannelName } from "@/components/channel-name";
import { confirm } from "@/components/confirm";
import { ErrorNote } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { TableCell, TableRow } from "@/components/ui/table";
import { WebLink } from "@/components/web-link";
import { BotCheck } from "@/features/channel/bot-check";
import { useRefreshState } from "@/features/service/queries";
import type { Mirror } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { KindPicks } from "./kind-picks";

const useMirrorActions = (mirror: Mirror) => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"remove" | "save" | "visibility">();
  const isPublic = mirror.username !== "";

  const flipVisibility = async () => {
    const agreed = await confirm({
      title: isPublic ? t("Make this mirror private?") : t("Make this mirror public?"),
      text: isPublic
        ? t("The link t.me/{{username}} stops working. People already in the channel stay.", {
            username: mirror.username,
          })
        : t("Anyone with the link can join. A random username is chosen."),
      button: isPublic ? t("Make private") : t("Make public"),
    });
    if (agreed) {
      await write("/panel/mirrors/visibility", { id: mirror.id, public: !isPublic });
      toast(isPublic ? t("Now private") : t("Now public"));
      await refresh();
    }
  };

  const remove = async () => {
    const agreed = await confirm({
      title: t("Remove this mirror?"),
      text: t("Copying stops. The channel and what is already in it stay in Telegram."),
      button: t("Remove"),
      danger: true,
    });
    if (agreed) {
      await write("/panel/mirrors/remove", { id: mirror.id });
      await refresh();
    }
  };

  const save = async (kinds: Mirror["kinds"]) => {
    await write("/panel/mirrors/save", { id: mirror.id, kinds });
    toast(t("Saved"));
    await refresh();
  };

  return { busy, start, isPublic, flipVisibility, remove, save };
};

interface MirrorRowProps {
  mirror: Mirror;
  hasBot: boolean;
}

export const MirrorRow = ({ mirror, hasBot }: MirrorRowProps) => {
  const { busy, start, isPublic, flipVisibility, remove, save } = useMirrorActions(mirror);
  return (
    <TableRow>
      <TableCell className="space-y-1.5 align-top whitespace-normal">
        <ChannelName name={mirror.title} id={mirror.channelId} username={mirror.username} />
        <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          {isPublic ? (
            <WebLink url={`https://t.me/${mirror.username}`}>t.me/{mirror.username}</WebLink>
          ) : (
            <StatusBadge>{t("private")}</StatusBadge>
          )}
          <span>{t("{{count}} copied", { count: mirror.sent })}</span>
          {!hasBot && <StatusBadge tone="warn">{t("bot connects after restart")}</StatusBadge>}
        </div>
        {hasBot && mirror.error !== "" && <ErrorNote>{mirror.error}</ErrorNote>}
        <BotCheck mirrorId={mirror.id} />
      </TableCell>
      <TableCell className="align-top whitespace-normal">
        <KindPicks
          value={mirror.kinds}
          disabled={busy !== null}
          onChange={(kinds) => {
            if (kinds.length > 0) {
              start("save", () => save(kinds));
            }
          }}
        />
      </TableCell>
      <TableCell className="align-top">
        <div className="flex justify-end gap-2">
          <Button
            size="sm"
            variant="outline"
            disabled={busy !== null}
            loading={busy === "visibility"}
            onClick={() => {
              start("visibility", flipVisibility);
            }}
          >
            {isPublic ? t("Make private") : t("Make public")}
          </Button>
          <Button
            size="sm"
            variant="destructive"
            disabled={busy !== null}
            loading={busy === "remove"}
            onClick={() => {
              start("remove", remove);
            }}
          >
            {t("Remove")}
          </Button>
        </div>
      </TableCell>
    </TableRow>
  );
};
