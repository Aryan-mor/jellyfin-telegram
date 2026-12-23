import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { useRefreshState } from "./queries";

/** Pauses or resumes what bots and accounts do on their own. */
export const useAutomation = () => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"pause">();

  const setPaused = async (paused: boolean) => {
    const agreed =
      !paused ||
      (await confirm({
        title: t("Pause automatic work?"),
        text: t(
          "Bots and accounts stop searching, copying and uploading on their own. Watching and this app keep working.",
        ),
        button: t("Pause automatic work"),
      }));
    if (!agreed) {
      return;
    }
    await write("/panel/automation", { paused });
    await refresh();
    toast(paused ? t("Automatic work is paused") : t("Automatic work resumed"));
  };

  return {
    busy: busy !== null,
    setPaused: (paused: boolean) => {
      start("pause", () => setPaused(paused));
    },
  };
};
