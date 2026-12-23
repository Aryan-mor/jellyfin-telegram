import { useState } from "react";
import { CheckOption } from "@/components/check-option";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { LoginForm } from "@/features/accounts/login-form";
import { ApiKeyHelp } from "@/features/telegram-api/api-key-help";
import { t } from "@/lib/i18n";
import { Step, StepActions } from "./step";

interface SignInStepProps {
  onBack: () => void;
  onDone: () => void;
}

/** Signs in to Telegram, with an own API ID for people who have one. */
export const SignInStep = ({ onBack, onDone }: SignInStepProps) => {
  const [ownApi, setOwnApi] = useState(false);
  const [apiId, setApiId] = useState("");
  const [apiHash, setApiHash] = useState("");
  const isTyped = ownApi && apiId.trim() !== "" && apiHash.trim() !== "";
  return (
    <Step title={t("Sign in")}>
      <LoginForm
        canResend
        path="/setup/auto/login"
        api={isTyped ? { apiId: apiId.trim(), apiHash: apiHash.trim() } : undefined}
        onDone={onDone}
      />
      <CheckOption label={t("Advanced: use my own api_id")} checked={ownApi} onChange={setOwnApi} />
      {ownApi && (
        <>
          <ApiKeyHelp />
          <div className="grid grid-cols-2 gap-2">
            <Input
              dir="ltr"
              aria-label={t("API ID")}
              placeholder={t("API ID")}
              value={apiId}
              onChange={(event) => {
                setApiId(event.target.value);
              }}
            />
            <Input
              dir="ltr"
              type="password"
              autoComplete="off"
              aria-label={t("API hash")}
              placeholder={t("API hash")}
              value={apiHash}
              onChange={(event) => {
                setApiHash(event.target.value);
              }}
            />
          </div>
        </>
      )}
      <StepActions>
        <Button variant="ghost" onClick={onBack}>
          {t("Back")}
        </Button>
      </StepActions>
    </Step>
  );
};
