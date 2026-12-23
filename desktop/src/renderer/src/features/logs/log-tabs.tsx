import { LinkTabs } from "@/components/link-tabs";
import { t } from "@/lib/i18n";

/** Switches between everything together and one account or bot. */
export const LogTabs = () => (
  <LinkTabs
    tabs={[
      { path: "/logs", label: t("Overview") },
      { path: "/logs/details", label: t("Details") },
    ]}
  />
);
