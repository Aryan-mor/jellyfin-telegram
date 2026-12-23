import { Bot, Film, HardDrive, Inbox } from "lucide-react";
import { StatCard } from "@/components/stat-card";
import type { BuiltInInfo } from "@/features/service/kino-info";
import type { ServiceState } from "@/features/service/schema";
import { count, fileSize, joined } from "@/lib/format";
import { t } from "@/lib/i18n";

const UNKNOWN = { value: "–", note: "" };

const libraryStat = ({ movies, shows, episodes }: BuiltInInfo["library"]) => ({
  value: count(movies, "movie"),
  note: joined([count(shows, "show"), count(episodes, "episode")]),
});

const requestStat = ({ pending, searching, available, failed }: BuiltInInfo["requests"]) => ({
  value: t("{{n}} active", { n: pending + searching }),
  note: joined([
    t("{{n}} available", { n: available }),
    failed > 0 ? t("{{n}} failed", { n: failed }) : "",
  ]),
});

const storageStat = ({ usedBytes, limitBytes }: BuiltInInfo["cache"]) => ({
  value: fileSize(usedBytes),
  note: t("of {{limit}} for the video cache", { limit: fileSize(limitBytes) }),
});

const poolStat = (bots: ServiceState["bots"]) => {
  const ready = bots.filter(({ ok, admin, connected }) => ok && admin && connected).length;
  return {
    value: t("{{ready}} of {{all}} bots", { ready, all: bots.length }),
    note: ready === bots.length ? t("All connected") : t("Some need a look"),
  };
};

interface StatsProps {
  state: ServiceState;
  /** Undefined until it is known, and for a service without the built-in server. */
  info?: BuiltInInfo;
}

/** The four numbers at the top of the overview. */
export const Stats = ({ state, info }: StatsProps) => (
  <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
    <StatCard label={t("Library")} icon={Film} {...(info ? libraryStat(info.library) : UNKNOWN)} />
    <StatCard to="/bots" label={t("Telegram pool")} icon={Bot} {...poolStat(state.bots)} />
    <StatCard
      to="/requests"
      label={t("Requests")}
      icon={Inbox}
      {...(info ? requestStat(info.requests) : UNKNOWN)}
    />
    <StatCard
      label={t("Storage and cache")}
      icon={HardDrive}
      {...(info ? storageStat(info.cache) : UNKNOWN)}
    />
  </div>
);
