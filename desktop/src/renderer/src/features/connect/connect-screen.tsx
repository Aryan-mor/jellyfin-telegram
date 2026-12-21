import type { Connection } from "@shared/connection";
import { linuxInstallCommand } from "@shared/release";
import { useState, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { useAppInfo, useConnection, useSetConnection } from "./queries";
import { RemoteForm } from "./remote-form";

/** A connection that has nothing to show yet. */
type BrokenConnection = Exclude<Connection, { kind: "running" | "setup" }>;

const copyFor = (connection: BrokenConnection) => {
  switch (connection.kind) {
    case "missing":
      return {
        title: t("The service is not installed here"),
        text: t(
          "This app shows and changes the settings of a service. The service runs Jellyfin and talks to Telegram, also while this app is closed.",
        ),
      };
    case "outdated":
      return {
        title: t("The service needs an update"),
        text: t("This app needs a newer service. Settings and library are kept."),
      };
    case "denied":
      return {
        title: t("The code is not right any more"),
        text: t("The service at {{address}} does not accept the saved code.", {
          address: connection.address,
        }),
      };
    case "offline":
      return {
        title: t("The service does not answer."),
        text: connection.local
          ? t("It is installed on this computer, but it is not running.")
          : t("The computer at {{address}} is off, or it is not on this network.", {
              address: connection.address,
            }),
      };
  }
};

const LocalActions = ({ kind }: { kind: "install" | "start" | "update" }) => {
  const { refetch } = useConnection();
  const app = useAppInfo().data;
  const { busy, start } = useAction<"run">();
  const [started, setStarted] = useState(false);

  const act = () => {
    start("run", async () => {
      await (kind === "start" ? window.desktop.startService() : window.desktop.installService());
      setStarted(true);
      await refetch();
    });
  };

  const label = {
    install: t("Install the service"),
    start: t("Start the service"),
    update: t("Update the service"),
  };
  return (
    <>
      <Button className="w-full" loading={busy !== null} onClick={act}>
        {label[kind]}
      </Button>
      {app?.isLinux && kind !== "start" && (
        <p className="text-sm text-muted-foreground">
          {t("On Linux, run this command, then come back here:")}
          <code dir="ltr" className="mt-1 block rounded-md bg-muted p-2 text-xs break-all">
            {linuxInstallCommand(app.version)}
          </code>
        </p>
      )}
      {started && (
        <p role="status" className="text-sm text-muted-foreground">
          {t("Waiting for the service. This screen goes away by itself.")}
        </p>
      )}
    </>
  );
};

const localAction = (connection: BrokenConnection) => {
  switch (connection.kind) {
    case "missing":
      return "install";
    case "outdated":
      return "update";
    case "offline":
      return connection.local ? "start" : null;
    case "denied":
      return null;
  }
};

const UseThisComputer = () => {
  const setConnection = useSetConnection();
  const { busy, start } = useAction<"local">();
  return (
    <Button
      className="w-full"
      variant="outline"
      loading={busy !== null}
      onClick={() => {
        start("local", async () => {
          await setConnection(await window.desktop.useLocal());
        });
      }}
    >
      {t("Use the service on this computer")}
    </Button>
  );
};

/** What to do when no service can be shown. */
export const ConnectScreen = ({ connection }: { connection: BrokenConnection }) => {
  const action = localAction(connection);
  const [elsewhere, setElsewhere] = useState(connection.kind === "denied");
  const { title, text } = copyFor(connection);
  let other: ReactNode = (
    <Button
      className="w-full"
      variant="outline"
      onClick={() => {
        setElsewhere(true);
      }}
    >
      {t("Connect to another computer")}
    </Button>
  );
  if (elsewhere) {
    other = <RemoteForm />;
  }
  return (
    <main className="flex min-h-svh items-center justify-center p-6">
      <Card className="w-full max-w-md">
        <CardHeader>
          <CardTitle>{title}</CardTitle>
          <CardDescription>{text}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          {action === null ? <UseThisComputer /> : <LocalActions kind={action} />}
          {other}
        </CardContent>
      </Card>
    </main>
  );
};
