import { Button } from "@/components/ui/button";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { useSetConnection } from "./queries";

/** Leaves the other computer and goes back to the service here. */
export const UseThisComputer = () => {
  const setConnection = useSetConnection();
  const { busy, start } = useAction<"local">();
  return (
    <Button
      className="w-full"
      variant="outline"
      loading={busy !== null}
      onClick={() => {
        start("local", async () => {
          await setConnection(await window.desktop.useLocal());
        });
      }}
    >
      {t("Use the service on this computer")}
    </Button>
  );
};
