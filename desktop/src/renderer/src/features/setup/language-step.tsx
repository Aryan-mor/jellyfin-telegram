import { BigChoice } from "@/components/big-choice";
import { Button } from "@/components/ui/button";
import { setUiLanguage, t, UI_LANGUAGES, uiLanguage } from "@/lib/i18n";
import { Step, StepActions } from "./step";

export const LanguageStep = ({ onNext }: { onNext: () => void }) => (
  <Step title={t("Language")} text={t("The app uses this language. You can change it later.")}>
    <div className="grid grid-cols-2 gap-2">
      {UI_LANGUAGES.map(({ code, native }) => (
        <BigChoice
          key={code}
          title={native}
          selected={code === uiLanguage()}
          onSelect={() => {
            setUiLanguage(code);
          }}
        />
      ))}
    </div>
    <StepActions>
      <Button
        onClick={() => {
          // Also saves a language that was only guessed from the system.
          setUiLanguage(uiLanguage());
          onNext();
        }}
      >
        {t("Continue")}
      </Button>
    </StepActions>
  </Step>
);
