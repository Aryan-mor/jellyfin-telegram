import { Page, Section } from "@/components/page";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";
import { AddBot } from "./add-bot";
import { BotTable } from "./bot-table";
import { CreateBots } from "./create-bots";
import { Senders } from "./senders";

export const BotsPage = () => {
  const { bots, senders, telegram } = useService();
  return (
    <Page
      title={t("Bots")}
      text={t(
        "A bot is an account that reads the videos. The token is its password. This program never shows the full token again.",
      )}
    >
      <Section>
        <BotTable bots={bots} />
      </Section>
      <Senders senders={senders} />
      <CreateBots signedIn={telegram.length > 0} />
      <AddBot />
    </Page>
  );
};
