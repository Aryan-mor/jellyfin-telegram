import type { ReactNode } from "react";
import { ErrorNote } from "@/components/page";
import { Card, CardContent } from "@/components/ui/card";
import { WaitingScreen } from "@/components/waiting-screen";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { InstallProgress } from "./install-progress";
import { useSetupInfo, useSetupStatus } from "./queries";
import { Questions } from "./questions";

const Frame = ({ children }: { children: ReactNode }) => (
  <main className="mx-auto max-w-xl space-y-4 p-6">
    <p className="text-sm text-muted-foreground">
      <span className="font-semibold text-foreground">Jellyfin Telegram</span>{" "}
      {t("First-time setup")}
    </p>
    <Card className="py-6">
      <CardContent>{children}</CardContent>
    </Card>
  </main>
);

const FirstQuestions = () => {
  const { data: info, error } = useSetupInfo();
  if (error) {
    return <ErrorNote>{messageOf(error)}</ErrorNote>;
  }
  return info ? <Questions info={info} /> : null;
};

/** The first start of a service: the questions, then the installation. */
export const SetupScreen = () => {
  const { data: status } = useSetupStatus();
  if (!status) {
    return <WaitingScreen text={t("Loading")} />;
  }
  return <Frame>{status.waiting ? <FirstQuestions /> : <InstallProgress status={status} />}</Frame>;
};
