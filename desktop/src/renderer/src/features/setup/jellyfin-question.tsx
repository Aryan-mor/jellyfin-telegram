import { BigChoice } from "@/components/big-choice";
import { Field } from "@/components/page";
import { Input } from "@/components/ui/input";
import { t } from "@/lib/i18n";
import type { Answers } from "./answers";

interface JellyfinQuestionProps {
  value: Answers["jellyfin"];
  onChange: (jellyfin: Answers["jellyfin"]) => void;
}

/** Lets the service install Jellyfin, or takes the address of one that is there. */
export const JellyfinQuestion = ({ value, onChange }: JellyfinQuestionProps) => (
  <div className="space-y-2">
    <h2 className="text-sm font-medium">Jellyfin</h2>
    <BigChoice
      title={t("Install Jellyfin for me")}
      text={t("A Jellyfin server is created for you.")}
      selected={value === null}
      onSelect={() => {
        onChange(null);
      }}
    />
    <BigChoice
      title={t("I already run Jellyfin")}
      text={t("Its address and an API key are used instead of a new server.")}
      selected={value !== null}
      onSelect={() => {
        onChange(value ?? { url: "", key: "" });
      }}
    >
      {value && (
        <>
          <Field label={t("Address")}>
            <Input
              dir="ltr"
              placeholder="http://127.0.0.1:8096"
              value={value.url}
              onChange={(event) => {
                onChange({ ...value, url: event.target.value });
              }}
            />
          </Field>
          <Field label={t("API key")}>
            <Input
              dir="ltr"
              type="password"
              autoComplete="off"
              value={value.key}
              onChange={(event) => {
                onChange({ ...value, key: event.target.value });
              }}
            />
          </Field>
        </>
      )}
    </BigChoice>
  </div>
);
