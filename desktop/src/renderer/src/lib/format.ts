import { isolated, t } from "./i18n";

const KB = 1024;
const MB = KB * 1024;
const GB = MB * 1024;

/** A file size as people see it in a file manager: "700 MB" or "1.4 GB". */
export const fileSize = (bytes: number) =>
  isolated(bytes >= 1e9 ? `${(bytes / 1e9).toFixed(1)} GB` : `${Math.round(bytes / 1e6)} MB`);

/** An amount of traffic in binary units, small amounts included. */
export const traffic = (bytes: number) => {
  if (bytes >= GB) {
    return isolated(`${(bytes / GB).toFixed(1)} GiB`);
  }
  return isolated(
    bytes >= MB ? `${(bytes / MB).toFixed(1)} MiB` : `${(bytes / KB).toFixed(0)} KiB`,
  );
};

const WORDS = {
  episode: () => ({ one: t("episode"), many: t("episodes") }),
  file: () => ({ one: t("file"), many: t("files") }),
  mirror: () => ({ one: t("mirror"), many: t("mirrors") }),
  movie: () => ({ one: t("movie"), many: t("movies") }),
  show: () => ({ one: t("show"), many: t("shows") }),
  video: () => ({ one: t("video"), many: t("videos") }),
};

/** "1 file" or "3 files", in the chosen language. */
export const count = (amount: number, word: keyof typeof WORDS) => {
  const { one, many } = WORDS[word]();
  return `${amount} ${amount === 1 ? one : many}`;
};

/** A short distance in time, such as "5 min ago". Zero means it never happened. */
export const ago = (unix: number) => {
  if (unix === 0) {
    return t("not checked yet");
  }
  const seconds = Math.max(0, Math.round(Date.now() / 1000 - unix));
  if (seconds < 90) {
    return t("just now");
  }
  if (seconds < 5400) {
    return t("{{n}} min ago", { n: Math.round(seconds / 60) });
  }
  if (seconds < 172_800) {
    return t("{{n}} h ago", { n: Math.round(seconds / 3600) });
  }
  return t("{{n}} days ago", { n: Math.round(seconds / 86_400) });
};

export const dateTime = (unix: number) => new Date(unix * 1000).toLocaleString();

/** The day of a time such as "2026-01-31T12:00:00Z". */
export const day = (iso: string) => new Date(iso).toLocaleDateString();

export const clockTime = (unix: number) =>
  new Date(unix * 1000).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });

/** Telegram shows a channel id with this prefix. An empty text means there is no channel. */
export const channelNumber = (id: number) => isolated(id === 0 ? "" : `-100${id}`);

/** A user name with one leading @, whether the service sent it or not. */
export const handle = (name: string) => isolated(`@${name.replace(/^@/, "")}`);

/** Joins the parts that hold something. */
export const joined = (parts: (string | undefined)[], separator = " · ") =>
  parts.filter((part) => part !== undefined && part !== "").join(separator);
