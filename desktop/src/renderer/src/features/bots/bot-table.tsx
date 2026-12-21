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
import { botName } from "@/features/service/names";
import { useRefreshState } from "@/features/service/queries";
import type { Bot } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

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
  const { busy, start } = useAction<"remove">();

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
        <div className="font-medium">{botName(bot)}</div>
        <div className="text-xs text-muted-foreground">
          {t("token …{{hint}}", { hint: bot.hint })}
        </div>
      </TableCell>
      <TableCell>
        <BotStatus bot={bot} />
      </TableCell>
      <TableCell className="text-end">
        <Button
          size="sm"
          variant="ghost"
          disabled={isLast}
          loading={busy !== null}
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
        <TableHead>{t("Status")}</TableHead>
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
