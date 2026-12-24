import { toast } from "sonner";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { botName } from "@/features/service/names";
import { useRefreshState } from "@/features/service/queries";
import type { Bot } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

interface ModeCellProps {
  bot: Bot;
  mode: "bot_talk" | "inline";
  label: string;
}

const ModeStatus = ({ state }: { state: string }) => {
  if (state === "on") {
    return <StatusBadge tone="ok">{t("on")}</StatusBadge>;
  }
  if (state === "not_owner") {
    return <StatusBadge tone="bad">{t("not your bot")}</StatusBadge>;
  }
  return <StatusBadge tone="warn">{t("not confirmed")}</StatusBadge>;
};

/** One @BotFather switch of a bot, and the button that turns it on. */
export const ModeCell = ({ bot, mode, label }: ModeCellProps) => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"on">();
  const state = mode === "bot_talk" ? bot.botTalk : bot.inline;

  // A token saved since the last restart has no bot to change yet.
  if (!bot.connected) {
    return <span className="text-muted-foreground">—</span>;
  }

  const turnOn = async () => {
    try {
      await write("/panel/bots/mode", { id: bot.id, mode });
      toast(t("{{name}}: {{setting}} is on.", { name: botName(bot), setting: label }));
    } finally {
      // A refusal is noted too, so the row can change even when this fails.
      await refresh();
    }
  };

  return (
    <div className="flex flex-wrap items-center gap-2">
      <ModeStatus state={state} />
      {state !== "on" && (
        <Button
          size="sm"
          variant="outline"
          disabled={busy !== null}
          loading={busy !== null}
          title={state === "not_owner" ? t("Sign in the account that made this bot.") : undefined}
          onClick={() => {
            start("on", turnOn);
          }}
        >
          {t("Turn on")}
        </Button>
      )}
    </div>
  );
};
