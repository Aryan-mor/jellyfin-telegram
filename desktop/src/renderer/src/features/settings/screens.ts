import { Cable, DatabaseBackup, Globe, PlugZap } from "lucide-react";
import { t } from "@/lib/i18n";

/** The screens under Settings. */
export const settingsScreens = () => [
  { path: "/settings/connection", label: t("Connection"), icon: PlugZap },
  { path: "/settings/addresses", label: t("Addresses"), icon: Globe },
  { path: "/settings/telegram-api", label: t("Telegram API"), icon: Cable },
  { path: "/settings/backup", label: t("Backup"), icon: DatabaseBackup },
];
