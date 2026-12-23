import { Field } from "@/components/page";
import { Input } from "@/components/ui/input";
import { t } from "@/lib/i18n";

/** The service refuses a shorter one. */
export const MIN_PASSWORD = 4;

interface NewPasswordProps {
  value: string;
  onChange: (value: string) => void;
}

export const NewPassword = ({ value, onChange }: NewPasswordProps) => (
  <Field label={t("New password")} hint={t("At least {{n}} characters.", { n: MIN_PASSWORD })}>
    <Input
      dir="ltr"
      type="password"
      autoComplete="new-password"
      value={value}
      onChange={(event) => {
        onChange(event.target.value);
      }}
    />
  </Field>
);
