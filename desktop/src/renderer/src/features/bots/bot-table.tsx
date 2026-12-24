import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { promoteBot } from "@/features/channel/bot-check";
import { BotHandle } from "@/features/service/bot-handle";
import { botName } from "@/features/service/names";
import { useRefreshState } from "@/features/service/queries";
import type { Bot } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { ModeCell } from "./mode-cell";

const BotStatus = ({ bot: { connected, ok, admin, error } }: { bot: Bot }) => {
  if (!connected) {
    return <StatusBadge tone="warn">{t("connects after restart")}</StatusBadge>;
  }
  if (ok && admin) {
    return <StatusBadge tone="ok">{t("admin")}</StatusBadge>;
  }
  return <StatusBadge tone="bad">{error === "" ? t("not an admin") : error}</StatusBadge>;
};

const BotRow = ({ bot, isLast }: { bot: Bot; isLast: boolean }) => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"admin" | "remove">();
  const needsAdmin = bot.connected && !(bot.ok && bot.admin);

  const makeAdmin = async () => {
    const result = await promoteBot(bot.id);
    await refresh();
    if (result.error !== "") {
      throw new Error(result.error);
    }
    const checked = result.bots.find((item) => item.id === bot.id);
    if (checked?.state === "ok") {
      toast(t("{{name}} is an admin.", { name: botName(bot) }));
    } else if (checked?.state === "offline") {
      toast(t("{{name}} is not connected yet. Check again in a moment.", { name: botName(bot) }));
    } else {
      throw new Error(checked?.detail ?? t("Something went wrong"));
    }
  };

  const remove = async () => {
    const agreed = await confirm({
      title: t("Remove {{name}}?", { name: botName(bot) }),
      text: t("Its token is deleted from the settings. Mirrors it posts to need another bot."),
      button: t("Remove"),
      danger: true,
    });
    if (agreed) {
      await write("/panel/bots", { remove: bot.id });
      await refresh();
    }
  };

  return (
    <TableRow>
      <TableCell>
        <div className="font-medium">
          <BotHandle name={bot.name} id={bot.id} />
        </div>
        <div className="text-xs text-muted-foreground">
          {t("token …{{hint}}", { hint: bot.hint })}
        </div>
      </TableCell>
      <TableCell>
        <div className="flex flex-wrap items-center gap-2">
          <BotStatus bot={bot} />
          {needsAdmin && (
            <Button
              size="sm"
              variant="outline"
              disabled={busy !== null}
              loading={busy === "admin"}
              onClick={() => {
                start("admin", makeAdmin);
              }}
            >
              {t("Make admin")}
            </Button>
          )}
        </div>
      </TableCell>
      <TableCell>
        <ModeCell bot={bot} mode="bot_talk" label={t("Bot-to-bot")} />
      </TableCell>
      <TableCell>
        <ModeCell bot={bot} mode="inline" label={t("Inline search")} />
      </TableCell>
      <TableCell className="text-end">
        <Button
          size="sm"
          variant="ghost"
          disabled={isLast || busy !== null}
          loading={busy === "remove"}
          title={isLast ? t("Keep at least one bot") : undefined}
          onClick={() => {
            start("remove", remove);
          }}
        >
          {t("Remove")}
        </Button>
      </TableCell>
    </TableRow>
  );
};

export const BotTable = ({ bots }: { bots: Bot[] }) => (
  <Table>
    <TableHeader>
      <TableRow>
        <TableHead>{t("Bot")}</TableHead>
        <TableHead>{t("Main channel")}</TableHead>
        <TableHead>{t("Bot-to-bot")}</TableHead>
        <TableHead>{t("Inline search")}</TableHead>
        <TableHead />
      </TableRow>
    </TableHeader>
    <TableBody>
      {bots.map((bot) => (
        <BotRow key={bot.id} bot={bot} isLast={bots.length < 2} />
      ))}
    </TableBody>
  </Table>
);
