import type { TelegramAccount } from "@/features/service/schema";
import { t } from "@/lib/i18n";

/** Whether an account can take over, or what is in the way. */
export const accountState = ({ connected, admin, error }: TelegramAccount) => {
  if (error !== "") {
    return error;
  }
  if (!connected) {
    return t("not connected");
  }
  return admin ? t("admin") : t("not an admin");
};
