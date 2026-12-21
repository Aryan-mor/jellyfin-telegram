import type { ServiceState } from "@/features/service/schema";
import { t } from "@/lib/i18n";

/** The apps to open. A Jellyfin that was here before has no login the service knows. */
export const appsOf = ({ accounts, seerr }: ServiceState): ServiceState["accounts"] => {
  if (accounts.length > 0) {
    return accounts;
  }
  const own = { user: "", password: "" };
  const jellyfin = { app: "Jellyfin", path: "/", note: t("Watch your library"), ...own };
  const requests = { app: "Seerr", path: "/seerr/", note: t("Request films and series"), ...own };
  return seerr ? [jellyfin, requests] : [jellyfin];
};
