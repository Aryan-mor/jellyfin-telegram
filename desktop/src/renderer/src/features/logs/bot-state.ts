import type { Bot, BotCounters } from "@/features/service/schema";
import { t } from "@/lib/i18n";

/** How long Telegram still makes this bot wait. */
export const secondsToWait = ({ waitUntil }: BotCounters) =>
  Math.max(0, Math.ceil(waitUntil - Date.now() / 1000));

export const botState = ({ connected, counters }: Bot) => {
  if (!connected) {
    return t("Offline");
  }
  if (counters && secondsToWait(counters) > 0) {
    return t("Resting");
  }
  return counters && counters.running > 0 ? t("Working now") : t("Free");
};
