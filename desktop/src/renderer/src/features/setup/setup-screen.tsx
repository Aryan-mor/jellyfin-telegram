import type { ReactNode } from "react";
import { KinoLogo } from "@/components/kino-logo";
import { LanguageMenu } from "@/components/layout/language-menu";
import { ErrorNote } from "@/components/page";
import { Card, CardContent } from "@/components/ui/card";
import { WaitingScreen } from "@/components/waiting-screen";
import { WindowFrame } from "@/components/window-frame";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { InstallProgress } from "./install-progress";
import { useSetupInfo, useSetupStatus } from "./queries";
import { Questions } from "./questions";

const Frame = ({ children }: { children: ReactNode }) => (
  <WindowFrame>
    <main className="mx-auto max-w-xl space-y-4 p-6 pt-0">
      <div className="flex items-center gap-2 text-sm text-muted-foreground">
        <KinoLogo className="size-6" />
        <p>
          <span className="font-semibold text-foreground">Kino</span> {t("First-time setup")}
        </p>
        <LanguageMenu inSetup />
      </div>
      <Card className="py-6">
        <CardContent>{children}</CardContent>
      </Card>
    </main>
  </WindowFrame>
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
