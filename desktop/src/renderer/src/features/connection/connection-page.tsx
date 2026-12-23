import { useState } from "react";
import { CopyField } from "@/components/copy-field";
import { Page, Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { useConnection } from "@/features/connect/queries";
import { RemoteForm } from "@/features/connect/remote-form";
import { UseThisComputer } from "@/features/connect/use-this-computer";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";
import { SignInDetails } from "./sign-in-details";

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

export const ConnectionPage = () => (
  <Page
    title={t("Connection")}
    text={t("Which service this app works with, and the account for your players.")}
  >
    <ServiceCard />
    <SignInDetails logins={useService().accounts} />
  </Page>
);
