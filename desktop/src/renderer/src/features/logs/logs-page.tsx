import { Page } from "@/components/page";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";
import { AccountTable } from "./account-table";
import { ActivityChart } from "./activity-chart";
import { BotTable } from "./bot-table";
import { LiveLog } from "./live-log";
import { LogTabs } from "./log-tabs";

export const LogsPage = () => {
  const { bots, telegram } = useService();
  return (
    <Page
      title={t("Logs")}
      text={t(
        "What each bot did since the service started, and everything the bots and accounts do as it happens.",
      )}
    >
      <LogTabs />
      <ActivityChart />
      <AccountTable accounts={telegram} />
      <BotTable bots={bots} />
      <LiveLog accounts={telegram} />
    </Page>
  );
};
