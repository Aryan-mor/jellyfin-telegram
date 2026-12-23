import { RELEASES } from "@shared/release";
import { Notice } from "@/components/notice";
import { Button } from "@/components/ui/button";
import { WebLink } from "@/components/web-link";
import { useAppInfo } from "@/features/connect/queries";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { restartNeeded } from "@/lib/service";
import { useStore } from "@/lib/store";
import { useAutomation } from "./automation";
import { useUpdate } from "./queries";
import { useInstallUpdate, useRestart } from "./restart";
import type { ServiceState } from "./schema";

const UNRELEASED = ["0.0.0", "dev", ""];

const PausedBanner = () => {
  const { busy, setPaused } = useAutomation();
  return (
    <Notice
      tone="warn"
      action={
        <Button
          size="sm"
          loading={busy}
          onClick={() => {
            setPaused(false);
          }}
        >
          {t("Start again")}
        </Button>
      }
    >
      {t(
        "Automatic work is paused. Playback and this app keep working. Bots and accounts do not start new work until you resume.",
      )}
    </Notice>
  );
};

const UpdateBanner = () => {
  const update = useUpdate().data;
  const install = useInstallUpdate();
  const { busy, start } = useAction<"install">();
  if (!update?.available) {
    return null;
  }
  return (
    <Notice
      action={
        <div className="flex items-center gap-3 text-sm">
          <Button
            size="sm"
            loading={busy !== null}
            onClick={() => {
              start("install", install);
            }}
          >
            {t("Install update")}
          </Button>
          {update.url !== "" && <WebLink url={update.url}>{t("Release page")}</WebLink>}
        </div>
      }
    >
      {t("Version {{latest}} of the service is out. This one is {{current}}.", {
        latest: update.latest,
        current: update.current,
      })}
    </Notice>
  );
};

// The service updates itself. The app does not, so it asks to be replaced when the two differ.
const AppVersionBanner = ({ serviceVersion }: { serviceVersion: string }) => {
  const appVersion = useAppInfo().data?.version ?? "";
  if (
    UNRELEASED.includes(appVersion) ||
    UNRELEASED.includes(serviceVersion) ||
    appVersion === serviceVersion
  ) {
    return null;
  }
  return (
    <Notice action={<WebLink url={RELEASES}>{t("Release page")}</WebLink>}>
      {t("This app is version {{app}} and the service is {{service}}. Install the same version.", {
        app: appVersion,
        service: serviceVersion,
      })}
    </Notice>
  );
};

const RestartBanner = ({ botWaits }: { botWaits: boolean }) => {
  const restart = useRestart();
  const { busy, start } = useAction<"restart">();
  return (
    <Notice
      tone="warn"
      action={
        <Button
          size="sm"
          loading={busy !== null}
          onClick={() => {
            start("restart", restart);
          }}
        >
          {t("Restart")}
        </Button>
      }
    >
      {botWaits
        ? t("A saved bot is not connected yet. Restart so it starts working.")
        : t("Restart needed. New settings apply the next time the program starts.")}
    </Notice>
  );
};

interface BannersProps {
  state: ServiceState;
  serviceVersion: string;
}

/** What needs attention on every screen. */
export const Banners = ({ state, serviceVersion }: BannersProps) => {
  const changed = useStore(restartNeeded);
  const botWaits = state.bots.some((bot) => !bot.connected);
  return (
    <div className="mx-auto w-full max-w-5xl space-y-2 empty:hidden">
      {state.paused && <PausedBanner />}
      <UpdateBanner />
      <AppVersionBanner serviceVersion={serviceVersion} />
      {(changed || botWaits) && <RestartBanner botWaits={botWaits} />}
    </div>
  );
};
