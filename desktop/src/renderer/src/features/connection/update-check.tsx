import { isUnreleased } from "@shared/release";
import type { UpdateState } from "@shared/update-state";
import { useState } from "react";
import { Row } from "@/components/page";
import { Button } from "@/components/ui/button";
import { useAppInfo } from "@/features/connect/queries";
import { useDesktopUpdate } from "@/features/service/desktop-update";
import { useUpdate } from "@/features/service/queries";
import type { Update } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";

const serviceResult = (update: Update | undefined, failed: boolean) => {
  if (update !== undefined && isUnreleased(update.current)) {
    return t("The service was built from source, so it does not look for updates.");
  }
  // The service leaves the newest version out when it could not reach the releases.
  if (failed || update === undefined || update.latest === "") {
    return t("Could not check for a newer service. Check the internet connection and try again.");
  }
  if (update.available) {
    return t("Version {{latest}} of the service is out. This one is {{current}}.", {
      latest: update.latest,
      current: update.current,
    });
  }
  return t("The service is up to date (version {{version}}).", { version: update.current });
};

const appResult = ({ status, version = "" }: UpdateState, appVersion: string) => {
  switch (status) {
    case "not-available":
      return t("This app is up to date (version {{version}}).", { version: appVersion });
    case "available":
    case "progress":
    case "downloaded":
      return t("Version {{version}} of this app is out.", { version });
    case "error":
      return t(
        "Could not check for a newer version of this app. Check the internet connection and try again.",
      );
    case "idle":
    case "checking":
    case "unsupported":
      return null;
  }
};

/** Looks for a newer service and app now. The banners above every screen install what it finds. */
export const UpdateCheck = () => {
  const service = useUpdate();
  const app = useDesktopUpdate();
  const appVersion = useAppInfo().data?.version ?? "";
  const { busy, start } = useAction<"check">();
  const [checked, setChecked] = useState(false);
  const appLine = appResult(app, appVersion);

  const check = async () => {
    await Promise.all([service.refetch(), window.desktop.checkForUpdates()]);
    setChecked(true);
  };

  return (
    <div>
      <Row
        title={t("Check for updates")}
        text={t("Look for a newer version of the service and this app.")}
      >
        <Button
          variant="outline"
          loading={busy !== null}
          onClick={() => {
            start("check", check);
          }}
        >
          {busy === null ? t("Check now") : t("Checking now")}
        </Button>
      </Row>
      <div role="status" className="text-sm">
        {checked && busy === null && (
          <div className="pt-2">
            <p>{serviceResult(service.data, service.isError)}</p>
            {appLine !== null && <p>{appLine}</p>}
          </div>
        )}
      </div>
    </div>
  );
};
