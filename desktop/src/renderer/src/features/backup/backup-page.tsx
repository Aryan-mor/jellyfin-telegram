import { Page } from "@/components/page";
import { BuiltInOnly } from "@/features/service/built-in-only";
import { t } from "@/lib/i18n";
import { BackupCard } from "./backup-card";
import { RestoreCard } from "./restore-card";

export const BackupPage = () => (
  <Page title={t("Backup")} text={t("Keep what is not a video safe, too.")}>
    <BuiltInOnly>
      {() => (
        <>
          <BackupCard />
          <RestoreCard />
        </>
      )}
    </BuiltInOnly>
  </Page>
);
