import { toast } from "sonner";
import { Notice } from "@/components/notice";
import { Field, Page, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useRefreshState } from "@/features/service/queries";
import type { UploadPace } from "@/features/service/schema";
import { useService } from "@/features/service/use-service";
import { useAction } from "@/hooks/use-action";
import { useDraft } from "@/hooks/use-draft";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

const numberFields = () =>
  [
    { name: "mbPerSec", label: t("Megabytes per second") },
    { name: "restMinutes", label: t("Minutes between files") },
    { name: "longEveryGb", label: t("Long rest after this many GB") },
    { name: "longRestMinutes", label: t("Long rest, minutes") },
    { name: "dailyGb", label: t("Daily GB per account") },
  ] as const;

const PaceForm = ({ pace }: { pace: UploadPace }) => {
  const refresh = useRefreshState();
  const { value, dirty, set, reset } = useDraft(pace);
  const { busy, start } = useAction<"save">();
  const save = async () => {
    await write("/panel/accounts/pace", value);
    await refresh();
    reset();
    toast(t("Pace saved"));
  };
  return (
    <Section title={t("Pace")}>
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {numberFields().map(({ name, label }) => (
          <Field key={name} label={label}>
            <Input
              type="number"
              min={0}
              step="any"
              value={value[name]}
              onChange={(event) => {
                set({ ...value, [name]: Number(event.target.value) });
              }}
            />
          </Field>
        ))}
        <Field label={t("Hours")}>
          <Input
            dir="ltr"
            value={value.hours}
            placeholder="01-08"
            onChange={(event) => {
              set({ ...value, hours: event.target.value });
            }}
          />
        </Field>
      </div>
      <div className="flex justify-end">
        <Button
          size="sm"
          disabled={!dirty}
          loading={busy !== null}
          onClick={() => {
            start("save", save);
          }}
        >
          {t("Save pace")}
        </Button>
      </div>
    </Section>
  );
};

export const UploadPacePage = () => {
  const { pace } = useService();
  return (
    <Page
      title={t("Upload pace")}
      text={t("How fast and when files go to Telegram, so the account is not flagged.")}
    >
      {pace ? (
        <PaceForm pace={pace} />
      ) : (
        <Notice>{t("The upload pace is not available in this run.")}</Notice>
      )}
    </Page>
  );
};
