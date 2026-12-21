import { Page, Section } from "@/components/page";
import { StatCard } from "@/components/stat-card";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { AppLink } from "@/components/web-link";
import { SignInFirst } from "@/features/accounts/sign-in-first";
import { useAutomation } from "@/features/service/automation";
import type { ServiceState, SharedLibrary } from "@/features/service/schema";
import { useService } from "@/features/service/use-service";
import { channelNumber, count, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { appsOf } from "./apps";

const AutomationCard = ({ paused }: { paused: boolean }) => {
  const { busy, setPaused } = useAutomation();
  return (
    <Section
      title={t("Automatic work")}
      text={t(
        "Bots and signed-in accounts stop searching, copying and uploading on their own. Playback, Jellyfin and anything you start here keep working.",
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

const sharedLibraryStat = (shared: SharedLibrary | null | undefined) => {
  if (shared && shared.error !== "") {
    return { value: t("Problem"), note: t("Open Shared library") };
  }
  if (shared && shared.fingerprint !== "") {
    return { value: t("On"), note: t("Key {{fingerprint}}", { fingerprint: shared.fingerprint }) };
  }
  return shared?.group === true
    ? { value: t("Waiting"), note: t("Restart to start it") }
    : { value: t("Off"), note: t("Plain channel") };
};

const Stats = ({ state }: { state: ServiceState }) => {
  const { bots, mirrors, language, channelId, channelTitle } = state;
  const readyBots = bots.filter(({ ok, admin }) => ok && admin).length;
  const number = channelNumber(channelId);
  return (
    <div className="grid gap-4 sm:grid-cols-3">
      <StatCard
        to="/bots"
        label={t("Bots")}
        value={`${readyBots} / ${bots.length}`}
        note={readyBots === bots.length ? t("All ready") : t("Some need a look")}
      />
      <StatCard
        to="/channel"
        label={t("Channel")}
        value={channelTitle === "" ? number : channelTitle}
        tip={number}
        note={joined([
          language === "" ? t("No subtitles") : t("Subtitles {{language}}", { language }),
          mirrors.length > 0 ? count(mirrors.length, "mirror") : "",
        ])}
      />
      <StatCard
        to="/shared-library"
        label={t("Shared library")}
        {...sharedLibraryStat(state.forum)}
      />
    </div>
  );
};

export const OverviewPage = () => {
  const state = useService();
  return (
    <Page title={t("Overview")} text={t("Everything this server runs, and where to open it.")}>
      {state.telegram.length === 0 && <SignInFirst />}
      <Stats state={state} />
      <Section title={t("Apps")} text={t("The name opens the app in your browser.")}>
        <div className="grid gap-3 sm:grid-cols-2">
          {appsOf(state).map(({ app, path, note }) => (
            <div key={app} className="rounded-lg border p-3">
              <AppLink path={path}>{app}</AppLink>
              <p className="text-sm text-muted-foreground">{note}</p>
            </div>
          ))}
        </div>
      </Section>
      <AutomationCard paused={state.paused} />
    </Page>
  );
};
