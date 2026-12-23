import { useRef, useState } from "react";
import { toast } from "sonner";
import { t } from "@/lib/i18n";

export const messageOf = (error: unknown) =>
  error instanceof Error ? error.message : t("Something went wrong");

/**
 * Runs one action at a time and shows a failure as a message. `busy` is the name of the action that
 * runs now, so a screen can disable its button.
 */
export const useAction = <Name extends string>() => {
  const [busy, setBusy] = useState<Name | null>(null);
  const running = useRef(false);

  const run = async (name: Name, action: () => Promise<unknown>) => {
    if (running.current) {
      return;
    }
    running.current = true;
    setBusy(name);
    try {
      await action();
    } catch (error) {
      toast.error(messageOf(error));
    } finally {
      running.current = false;
      setBusy(null);
    }
  };

  const start = (name: Name, action: () => Promise<unknown>) => {
    void run(name, action);
  };

  return { busy, start };
};
