import { ErrorNote, Page, Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { SignInFirst } from "@/features/accounts/sign-in-first";
import { useAutomation } from "@/features/service/automation";
import { useKinoInfo } from "@/features/service/kino-info";
import { useService } from "@/features/service/use-service";
import { QuickConnectCard } from "@/features/users/quick-connect-card";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { ConnectCard } from "./connect-card";
import { Stats } from "./stats";

const AutomationCard = ({ paused }: { paused: boolean }) => {
  const { busy, setPaused } = useAutomation();
  return (
    <Section
      title={t("Automatic work")}
      text={t(
        "Bots and signed-in accounts stop searching, copying and uploading on their own. Playback, requests from players and anything you start here keep working.",
      )}
      actions={
        <Button
          variant={paused ? "default" : "outline"}
          loading={busy}
          onClick={() => {
            setPaused(!paused);
          }}
        >
          {paused ? t("Start again") : t("Pause automatic work")}
        </Button>
      }
    >
      <StatusBadge tone={paused ? "warn" : "ok"}>{paused ? t("Paused") : t("Running")}</StatusBadge>
    </Section>
  );
};

export const OverviewPage = () => {
  const state = useService();
  const { data, error } = useKinoInfo();
  const info = data?.standalone === true ? data : undefined;
  return (
    <Page title={t("Overview")} text={t("Your library, and how to watch it.")}>
      {state.telegram.length === 0 && <SignInFirst />}
      <Stats state={state} info={info} />
      {error && <ErrorNote>{messageOf(error)}</ErrorNote>}
      {info && <QuickConnectCard />}
      {info && <ConnectCard info={info} />}
      <AutomationCard paused={state.paused} />
    </Page>
  );
};
