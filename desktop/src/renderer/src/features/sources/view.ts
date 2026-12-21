import { ago, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import type { RecentFile, Source, Sources, SourceSettings, SourcesKind } from "./schema";

/** One of the two source screens: channels with files, or channels that post bot links. */
export interface SourcesView {
  kind: SourcesKind;
  settings: SourceSettings;
  running: boolean;
  note: string;
  channels: Source[];
  recent: RecentFile[];
  /** What the switch says under its name. */
  summary: string;
  noAccountCanRead: boolean;
}

const nextCheck = (running: boolean, { enabled, everyMinutes }: SourceSettings) => {
  if (!enabled) {
    return "";
  }
  return running
    ? t("Checking now")
    : t("Next check within {{minutes}} minutes", { minutes: everyMinutes });
};

const copiedToday = (count: number, max: number) =>
  max > 0
    ? t("{{count}} copied today of {{max}}", { count, max })
    : t("{{count}} copied today", { count });

/** Picks the half of the answer that belongs to one screen. Undefined when the service has none. */
export const viewOf = (kind: SourcesKind, data: Sources): SourcesView | undefined => {
  if (kind === "news") {
    const { news } = data;
    if (!news?.settings) {
      return undefined;
    }
    const { settings, running, note, channels, recent } = news;
    const summary = nextCheck(running, settings);
    return { kind, settings, running, note, channels, recent, summary, noAccountCanRead: false };
  }
  const { settings, running, note, sources, recent, today, lastPass, accounts } = data;
  if (!settings) {
    return undefined;
  }
  const summary = joined([
    nextCheck(running, settings),
    copiedToday(today, settings.maxPerDay),
    lastPass > 0 ? t("Last check {{when}}", { when: ago(lastPass) }) : "",
  ]);
  const noAccountCanRead = (accounts?.healthy ?? 0) === 0;
  return { kind, settings, running, note, channels: sources, recent, summary, noAccountCanRead };
};
