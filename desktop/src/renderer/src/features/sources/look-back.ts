import type { Choice } from "@/components/select-field";
import { t } from "@/lib/i18n";

/** Stands for a channel that follows the rule for all channels. */
export const FOLLOWS_RULE = "-1";

const usualChoices = (): Choice[] => [
  { value: "1", label: t("1 day") },
  { value: "3", label: t("3 days") },
  { value: "7", label: t("1 week") },
  { value: "14", label: t("2 weeks") },
  { value: "30", label: t("1 month") },
  { value: "90", label: t("3 months") },
  { value: "180", label: t("6 months") },
  { value: "365", label: t("1 year") },
  { value: "0", label: t("No limit, all history") },
];

/** How far back to look, with the saved number of days added when it is not a usual one. */
export const lookBackChoices = (days: number): Choice[] => {
  const usual = usualChoices();
  return usual.some(({ value }) => value === String(days))
    ? usual
    : [...usual, { value: String(days), label: t("{{days}} days", { days }) }];
};

/** The same for one channel, which may also follow the rule for all of them. */
export const channelLookBackChoices = (days: number | null | undefined): Choice[] => [
  { value: FOLLOWS_RULE, label: t("Same as the rule") },
  ...(days === null || days === undefined || days < 0 ? usualChoices() : lookBackChoices(days)),
];
