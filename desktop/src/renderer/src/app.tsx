import { WaitingScreen } from "@/components/waiting-screen";
import { ConnectScreen } from "@/features/connect/connect-screen";
import { useConnection } from "@/features/connect/queries";
import { Panel } from "@/features/service/panel";
import { useRestarting } from "@/features/service/restart";
import { SetupScreen } from "@/features/setup/setup-screen";
import { t, useUiLanguage } from "@/lib/i18n";

/** Picks what to show from the state of the connection. */
export const App = () => {
  useUiLanguage();
  const connection = useConnection().data;
  const restarting = useRestarting();
  if (restarting) {
    return <WaitingScreen text={t("The server is getting ready.")} />;
  }
  if (!connection) {
    return <WaitingScreen text={t("Loading")} />;
  }
  switch (connection.kind) {
    case "running":
      return <Panel key={connection.address} serviceVersion={connection.version} />;
    case "setup":
      return <SetupScreen />;
    case "denied":
    case "missing":
    case "offline":
    case "outdated":
      return <ConnectScreen key={connection.kind} connection={connection} />;
  }
};
