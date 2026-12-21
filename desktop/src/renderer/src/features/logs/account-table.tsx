import { EmptyNote, Section } from "@/components/page";
import { TableCell, TableRow } from "@/components/ui/table";
import { accountName } from "@/features/service/names";
import type { TelegramAccount } from "@/features/service/schema";
import { fileSize } from "@/lib/format";
import { t } from "@/lib/i18n";
import { WhenCell } from "./event-cells";
import { LogTable } from "./log-table";
import { useFeed } from "./queries";

const stateOf = ({ error, connected, busy }: TelegramAccount) => {
  if (error !== "") {
    return t("Problem");
  }
  if (!connected) {
    return t("Offline");
  }
  return busy ? t("Working now") : t("Free");
};

/** Every signed-in account. They have no counters, so their last work comes from the log. */
export const AccountTable = ({ accounts }: { accounts: TelegramAccount[] }) => {
  const events = useFeed().data?.items ?? [];
  return (
    <Section title={t("Accounts")}>
      {accounts.length === 0 ? (
        <EmptyNote>{t("No Telegram account is signed in.")}</EmptyNote>
      ) : (
        <LogTable
          columns={[
            t("Account"),
            t("State"),
            t("Last work"),
            t("Last action"),
            t("Plan"),
            t("Largest file"),
          ]}
        >
          {accounts.map((account) => {
            const last = events.find(
              ({ kind, actorId }) => kind === "account" && actorId === account.userId,
            );
            return (
              <TableRow key={account.userId}>
                <TableCell className="font-medium">{accountName(account)}</TableCell>
                <TableCell
                  title={account.error}
                  className={account.error === "" ? "text-muted-foreground" : "text-destructive"}
                >
                  {stateOf(account)}
                </TableCell>
                <WhenCell at={last?.at ?? 0} />
                <TableCell title={last?.detail}>{last ? last.action : "–"}</TableCell>
                <TableCell>{account.premium ? t("Premium") : t("Standard")}</TableCell>
                <TableCell>{account.maxBytes > 0 ? fileSize(account.maxBytes) : "–"}</TableCell>
              </TableRow>
            );
          })}
        </LogTable>
      )}
    </Section>
  );
};
