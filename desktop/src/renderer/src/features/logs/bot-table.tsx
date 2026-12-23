import { EmptyNote, Section } from "@/components/page";
import { TableCell, TableRow } from "@/components/ui/table";
import { BotHandle } from "@/features/service/bot-handle";
import type { Bot } from "@/features/service/schema";
import { traffic } from "@/lib/format";
import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";
import { botState } from "./bot-state";
import { WhenCell } from "./event-cells";
import { LogTable } from "./log-table";

const BotRow = ({ bot }: { bot: Bot }) => {
  const failures = bot.counters?.failures ?? 0;
  return (
    <TableRow className="tabular-nums">
      <TableCell className="font-medium">
        <BotHandle name={bot.name} id={bot.id} />
      </TableCell>
      <TableCell className="text-muted-foreground">{botState(bot)}</TableCell>
      <WhenCell at={bot.counters?.last ?? 0} />
      <TableCell>{bot.counters?.reads ?? 0}</TableCell>
      <TableCell>{traffic(bot.counters?.readBytes ?? 0)}</TableCell>
      <TableCell>{bot.counters?.writes ?? 0}</TableCell>
      <TableCell className={cn(failures > 0 && "text-destructive")}>{failures}</TableCell>
    </TableRow>
  );
};

/** Every bot with what it did since the service started. */
export const BotTable = ({ bots }: { bots: Bot[] }) => (
  <Section title={t("Bots")} text={t("Counted since the service started.")}>
    {bots.length === 0 ? (
      <EmptyNote>{t("No bots yet.")}</EmptyNote>
    ) : (
      <LogTable
        columns={[
          t("Bot"),
          t("State"),
          t("Last work"),
          t("Blocks read"),
          t("Data read"),
          t("Channel calls"),
          t("Refused"),
        ]}
      >
        {bots.map((bot) => (
          <BotRow key={bot.id} bot={bot} />
        ))}
      </LogTable>
    )}
  </Section>
);
