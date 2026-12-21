import { EmptyNote, ErrorNote, Section } from "@/components/page";
import { TableCell, TableRow } from "@/components/ui/table";
import { accountName } from "@/features/service/names";
import type { TelegramAccount } from "@/features/service/schema";
import { messageOf } from "@/hooks/use-action";
import { handle } from "@/lib/format";
import { isolated, t } from "@/lib/i18n";
import { EventCells } from "./event-cells";
import { LogTable } from "./log-table";
import { useFeed, type FeedEvent } from "./queries";

const whoDid = ({ kind, name, actorId }: FeedEvent, accounts: TelegramAccount[]) => {
  if (kind === "bot") {
    return name === "" ? t("bot {{id}}", { id: actorId }) : handle(name);
  }
  if (name !== "") {
    return isolated(name);
  }
  const account = accounts.find(({ userId }) => userId === actorId);
  return account ? accountName(account) : t("user {{id}}", { id: actorId });
};

/** What every account and bot does, the newest first. */
export const LiveLog = ({ accounts }: { accounts: TelegramAccount[] }) => {
  const { data, error } = useFeed();
  return (
    <Section title={t("Live log")}>
      {error && <ErrorNote>{messageOf(error)}</ErrorNote>}
      {data && data.items.length > 0 && (
        <LogTable columns={[t("Who"), t("When"), t("Action"), t("Detail"), t("Result")]}>
          {data.items.map((event) => (
            <TableRow key={event.id}>
              <TableCell className="font-medium">{whoDid(event, accounts)}</TableCell>
              <EventCells event={event} />
            </TableRow>
          ))}
        </LogTable>
      )}
      {data?.items.length === 0 && <EmptyNote>{t("Nothing here yet.")}</EmptyNote>}
    </Section>
  );
};
