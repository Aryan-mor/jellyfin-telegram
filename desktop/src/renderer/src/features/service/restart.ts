import { useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { t } from "@/lib/i18n";
import { restartNeeded, ServiceOfflineError, write } from "@/lib/service";
import { createStore, useStore } from "@/lib/store";
import { waitForReturn } from "./queries";

const restarting = createStore(false);

/** True while the service is expected to be away for a moment. */
export const useRestarting = () => useStore(restarting);

// The answer is often lost, because the service stops while it is still being read.
const tell = async (path: string) => {
  try {
    await write(path);
  } catch (error) {
    if (!(error instanceof ServiceOfflineError)) {
      throw error;
    }
  }
};

const useGoAway = () => {
  const client = useQueryClient();
  return async (path: string) => {
    restarting.set(true);
    try {
      await tell(path);
      const outcome = await waitForReturn();
      if (outcome === "gone") {
        throw new Error(t("The program did not come back. Start it again from this computer."));
      }
      if (outcome === "never-left") {
        throw new Error(t("The program did not restart."));
      }
      restartNeeded.set(false);
      await client.resetQueries({ queryKey: ["service"] });
    } finally {
      restarting.set(false);
    }
  };
};

/** Restarts the service after asking. */
export const useRestart = () => {
  const goAway = useGoAway();
  return async () => {
    const agreed = await confirm({
      title: t("Restart now?"),
      text: t("Playback stops until the program is back. This usually takes under a minute."),
      button: t("Restart"),
    });
    if (agreed) {
      await goAway("/panel/restart");
    }
  };
};

/** Installs the newest service after asking. */
export const useInstallUpdate = () => {
  const goAway = useGoAway();
  return async () => {
    const agreed = await confirm({
      title: t("Install this update?"),
      text: t(
        "Playback stops while the new version is installed. This usually takes under a minute.",
      ),
      button: t("Install update"),
    });
    if (agreed) {
      await goAway("/panel/update");
      toast(t("Updated successfully"));
    }
  };
};
