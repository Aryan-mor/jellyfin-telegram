import { appNewerThanService } from "@shared/release";
import { useEffect } from "react";
import { useAppInfo, useConnection } from "@/features/connect/queries";

let synced = false;

/** Once per session, brings a local service up to this app's version. */
export const useSyncLocalService = (serviceVersion: string) => {
  const appVersion = useAppInfo().data?.version ?? "";
  const connection = useConnection().data;
  useEffect(() => {
    if (synced || connection?.kind !== "running" || !connection.local) {
      return;
    }
    if (!appNewerThanService(appVersion, serviceVersion)) {
      return;
    }
    synced = true;
    void window.desktop.request({ method: "POST", path: "/panel/update" });
  }, [appVersion, connection, serviceVersion]);
};
