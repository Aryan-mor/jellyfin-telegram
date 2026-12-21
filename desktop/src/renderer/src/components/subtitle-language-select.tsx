import { MultiSelect } from "@/components/multi-select";
import { t } from "@/lib/i18n";
import { SUBTITLE_LANGUAGES } from "@/lib/subtitle-languages";

interface Props {
  value: string[];
  onChange: (value: string[]) => void;
}

/** Picks the subtitle languages to keep, the preferred one first. */
export const SubtitleLanguageSelect = ({ value, onChange }: Props) => (
  <MultiSelect
    ordered
    label={t("Subtitles")}
    options={SUBTITLE_LANGUAGES}
    value={value}
    onChange={onChange}
    placeholder={t("No subtitle languages")}
    search={t("Search languages")}
    empty={t("No language")}
  />
);
