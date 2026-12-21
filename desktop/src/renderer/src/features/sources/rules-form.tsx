import { toast } from "sonner";
import { Disclosure } from "@/components/disclosure";
import { Field, Row, Section } from "@/components/page";
import { SelectField } from "@/components/select-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { useAction } from "@/hooks/use-action";
import { useDraft } from "@/hooks/use-draft";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { lookBackChoices } from "./look-back";
import { sourceActionPath, useSources } from "./queries";
import type { SourceRules, SourceSettings, SourcesKind } from "./schema";

// The two switches save themselves, so saving the rules must not send an old value of them.
const rulesOf = ({ enabled: _enabled, autoAdd: _autoAdd, ...rules }: SourceSettings): SourceRules =>
  rules;

const numberFields = () =>
  [
    { name: "everyMinutes", label: t("Check every, minutes") },
    { name: "minMinutes", label: t("Shortest video, minutes") },
    { name: "minMb", label: t("Smallest file, MB") },
    { name: "maxGb", label: t("Largest file, GB") },
    { name: "maxPerDay", label: t("Most videos per day") },
    { name: "pauseSeconds", label: t("Longest rest between bursts of 4-8 files, seconds") },
  ] as const;

interface RulesFormProps {
  kind: SourcesKind;
  settings: SourceSettings;
}

/** What is worth copying, for all channels of this kind. */
export const RulesForm = ({ kind, settings }: RulesFormProps) => {
  const { refetch } = useSources();
  const { busy, start } = useAction<"save">();
  const { value, dirty, set, reset } = useDraft(rulesOf(settings));
  const change = (part: Partial<SourceRules>) => {
    set({ ...value, ...part });
  };
  const save = async () => {
    await write(sourceActionPath(kind, "settings"), value);
    await refetch();
    reset();
    toast(t("Rules saved"));
  };
  return (
    <Section title={t("What to copy")}>
      <Disclosure title={t("How do I get a channel id?")}>
        <p>
          {t(
            "A public channel is @name. For a private one, forward a message to @id_bot or @getidsbot. An invite link does not work.",
          )}
        </p>
      </Disclosure>
      <div className="grid items-end gap-3 sm:grid-cols-2 lg:grid-cols-3">
        <div className="space-y-1.5">
          <div className="text-sm font-medium">{t("Default look back")}</div>
          <SelectField
            label={t("Default look back")}
            value={String(value.lookBackDays)}
            choices={lookBackChoices(settings.lookBackDays)}
            onChange={(days) => {
              change({ lookBackDays: Number(days) });
            }}
          />
        </div>
        {numberFields().map(({ name, label }) => (
          <Field key={name} label={label}>
            <Input
              type="number"
              min={0}
              value={value[name]}
              onChange={(event) => {
                change({ [name]: Number(event.target.value) });
              }}
            />
          </Field>
        ))}
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label={t("Skip words")}>
          <Input
            value={value.skipWords}
            placeholder={t("trailer, sample")}
            onChange={(event) => {
              change({ skipWords: event.target.value });
            }}
          />
        </Field>
        <Field label={t("Only words")}>
          <Input
            value={value.onlyWords}
            onChange={(event) => {
              change({ onlyWords: event.target.value });
            }}
          />
        </Field>
      </div>
      <Row title={t("Only files that look like a film or an episode")}>
        <Switch
          aria-label={t("Only files that look like a film or an episode")}
          checked={value.needTitle}
          onCheckedChange={(needTitle) => {
            change({ needTitle });
          }}
        />
      </Row>
      <div className="flex justify-end gap-2">
        {dirty && (
          <Button size="sm" variant="ghost" onClick={reset}>
            {t("Discard")}
          </Button>
        )}
        <Button
          size="sm"
          disabled={!dirty}
          loading={busy !== null}
          onClick={() => {
            start("save", save);
          }}
        >
          {t("Save rules")}
        </Button>
      </div>
    </Section>
  );
};
