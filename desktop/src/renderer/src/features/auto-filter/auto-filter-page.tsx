import { toast } from "sonner";
import { Page, Section } from "@/components/page";
import { t } from "@/lib/i18n";
import { AutoFilterForm } from "./auto-filter-form";

export const AutoFilterPage = () => (
  <Page
    title={t("Auto-add filter")}
    text={t("Choose which trending titles are added to the library by themselves.")}
  >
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
