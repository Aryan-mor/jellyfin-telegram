import { useState } from "react";
import { CopyField } from "@/components/copy-field";
import { Page, Row, Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { useConnection } from "@/features/connect/queries";
import { RemoteForm } from "@/features/connect/remote-form";
import { UseThisComputer } from "@/features/connect/use-this-computer";
import { useRefreshState } from "@/features/service/queries";
import { useService } from "@/features/service/use-service";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { SignInDetails } from "./sign-in-details";
import { UpdateCheck } from "./update-check";

const ServiceCard = () => {
  const connection = useConnection().data;
  const [switching, setSwitching] = useState(false);
  if (connection?.kind !== "running") {
    return null;
  }
  const { address, local, version } = connection;
  return (
    <Section
      title={t("The service this app shows")}
      text={t("Version {{version}}", { version })}
      actions={
        <StatusBadge tone="ok">{local ? t("This computer") : t("Another computer")}</StatusBadge>
      }
    >
      <CopyField label={t("Address")} value={address} />
      {!local && <UseThisComputer />}
      {switching ? (
        <RemoteForm />
      ) : (
        <Button
          variant="outline"
          className="w-full"
          onClick={() => {
            setSwitching(true);
          }}
        >
          {t("Connect to another computer")}
        </Button>
      )}
    </Section>
  );
};

const UpdatesCard = () => {
  const { autoUpdate } = useService();
  const refresh = useRefreshState();
  const { busy, start } = useAction<"save">();
  return (
    <Section>
      <Row
        title={t("Automatically update the service")}
        text={t("Install a newer service by itself when nothing is playing.")}
      >
        <Switch
          aria-label={t("Automatically update the service")}
          checked={autoUpdate}
          disabled={busy !== null}
          onCheckedChange={(checked) => {
            start("save", async () => {
              await write("/panel/auto-update", { on: checked });
              await refresh();
            });
          }}
        />
      </Row>
      <UpdateCheck />
    </Section>
  );
};

export const ConnectionPage = () => (
  <Page
    title={t("Connection")}
    text={t("Which service this app works with, and the account for your players.")}
  >
    <ServiceCard />
    <UpdatesCard />
    <SignInDetails logins={useService().accounts} />
  </Page>
);
