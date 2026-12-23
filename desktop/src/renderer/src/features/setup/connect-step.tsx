import { z } from "zod";
import { Button } from "@/components/ui/button";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { ask } from "@/lib/service";
import { flag } from "@/lib/service-schema";
import { foundSchema, type Found } from "./schema";
import { Step } from "./step";

const resumedSchema = z.object({ signedIn: flag, found: foundSchema.nullish() });

interface ConnectStepProps {
  available: boolean;
  onAutomatic: (signedIn: boolean, found: Found | undefined) => void;
  onManual: () => void;
}

/** Chooses between signing in, and typing the Telegram details. */
export const ConnectStep = ({ available, onAutomatic, onManual }: ConnectStepProps) => {
  const { busy, start } = useAction<"resume">();
  // A session from an earlier try is used again, so nobody has to ask for a second code.
  const resume = async () => {
    const { signedIn, found } = await ask("/setup/auto/resume", {}, resumedSchema);
    onAutomatic(signedIn, found ?? undefined);
  };
  return (
    <Step
      title={t("Connect Telegram")}
      text={t("Your videos live in a private Telegram channel, and bots read them for playback.")}
    >
      <Button
        className="w-full"
        disabled={!available}
        loading={busy !== null}
        onClick={() => {
          start("resume", resume);
        }}
      >
        {t("Automatic")}
      </Button>
      <Button className="w-full" variant="outline" disabled={busy !== null} onClick={onManual}>
        {t("Manual")}
      </Button>
      {!available && (
        <p className="text-sm">
          {t("The automatic setup is not available in this run. Use the manual way.")}
        </p>
      )}
    </Step>
  );
};
