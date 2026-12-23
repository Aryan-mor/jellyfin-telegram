import { Button } from "@/components/ui/button";
import { AutoFilterForm } from "@/features/auto-filter/auto-filter-form";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { Step } from "./step";

interface FilterStepProps {
  onBack: () => void;
  onFinish: () => Promise<void>;
}

/** The last question. Finishing it starts the installation. */
export const FilterStep = ({ onBack, onFinish }: FilterStepProps) => {
  const { busy, start } = useAction<"skip">();
  return (
    <Step
      title={t("Auto-add filter")}
      text={t(
        "Choose which trending titles are added to the library by themselves. Skip to set this later.",
      )}
    >
      <AutoFilterForm
        alwaysSaves
        path="/setup/auto-filter"
        saveLabel={t("Save and install")}
        onSaved={onFinish}
        actions={
          <>
            <Button variant="ghost" disabled={busy !== null} onClick={onBack}>
              {t("Back")}
            </Button>
            <Button
              variant="outline"
              loading={busy !== null}
              onClick={() => {
                start("skip", onFinish);
              }}
            >
              {t("Skip")}
            </Button>
          </>
        }
      />
    </Step>
  );
};
