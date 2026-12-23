import { useState } from "react";
import { Field } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { ApiKeyHelp } from "@/features/telegram-api/api-key-help";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import type { ManualDetails } from "./answers";
import { Step, StepActions } from "./step";

interface ManualStepProps {
  onBack: () => void;
  onDone: (details: ManualDetails) => void;
}

/** Takes the Telegram details as text, and tries them before going on. */
export const ManualStep = ({ onBack, onDone }: ManualStepProps) => {
  const { busy, start } = useAction<"check">();
  const [details, setDetails] = useState<ManualDetails>({
    apiId: "",
    apiHash: "",
    channel: "",
    bots: "",
  });
  const change = (part: Partial<ManualDetails>) => {
    setDetails({ ...details, ...part });
  };
  const check = async () => {
    await write("/setup/verify", { ...details, auto: false });
    onDone(details);
  };
  return (
    <Step title={t("Telegram details")}>
      <ApiKeyHelp />
      <div className="grid grid-cols-2 gap-2">
        <Field label={t("API ID")}>
          <Input
            dir="ltr"
            value={details.apiId}
            onChange={(event) => {
              change({ apiId: event.target.value });
            }}
          />
        </Field>
        <Field label={t("API hash")}>
          <Input
            dir="ltr"
            type="password"
            autoComplete="off"
            value={details.apiHash}
            onChange={(event) => {
              change({ apiHash: event.target.value });
            }}
          />
        </Field>
      </div>
      <Field label={t("Your channel")}>
        <Input
          dir="ltr"
          value={details.channel}
          placeholder="https://t.me/c/1234567890/5"
          onChange={(event) => {
            change({ channel: event.target.value });
          }}
        />
      </Field>
      <Field label={t("Bot tokens")}>
        <Textarea
          dir="ltr"
          value={details.bots}
          placeholder={t("One token per line")}
          onChange={(event) => {
            change({ bots: event.target.value });
          }}
        />
      </Field>
      <StepActions>
        <Button variant="ghost" disabled={busy !== null} onClick={onBack}>
          {t("Back")}
        </Button>
        <Button
          loading={busy !== null}
          onClick={() => {
            start("check", check);
          }}
        >
          {t("Check with Telegram")}
        </Button>
      </StepActions>
    </Step>
  );
};
