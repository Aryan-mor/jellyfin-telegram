import { Page } from "@/components/page";
import { t } from "@/lib/i18n";
import { BackupCard } from "./backup-card";

export const BackupPage = () => (
  <Page title={t("Backup")} text={t("Keep what is not a video safe, too.")}>
    <BackupCard />
  </Page>
);
