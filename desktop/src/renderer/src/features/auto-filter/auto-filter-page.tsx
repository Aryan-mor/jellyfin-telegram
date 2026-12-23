import { toast } from "sonner";
import { Page, Section } from "@/components/page";
import { IndexQuality } from "@/features/channel/index-quality";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";
import { AutoFilterForm } from "./auto-filter-form";

export const AutoFilterPage = () => {
  const { indexQualities, indexSkipCam } = useService();
  return (
    <Page
      title={t("Auto-add filter")}
      text={t("Choose which trending titles are added to the library by themselves.")}
    >
      <IndexQuality picked={indexQualities} skipCam={indexSkipCam} />
      <Section>
        <AutoFilterForm
          path="/panel/auto-filter"
          saveLabel={t("Save")}
          onSaved={() => {
            toast(t("Saved"));
          }}
        />
      </Section>
    </Page>
  );
};
