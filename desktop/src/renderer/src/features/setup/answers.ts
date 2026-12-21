import { cleanUsername, isUsernameAllowed } from "@/features/mirrors/username";
import { uiLanguage } from "@/lib/i18n";

/** The Telegram details typed by hand. */
export interface ManualDetails {
  apiId: string;
  apiHash: string;
  channel: string;
  bots: string;
}

export interface MirrorAnswer {
  kind: "existing" | "new" | "none";
  title: string;
  username: string;
  channel: string;
}

/** Everything the setup asks, apart from the automatic Telegram part. */
export interface Answers {
  languages: string[];
  mirror: MirrorAnswer;
  group: boolean;
  telegramSearch: boolean;
  seerr: boolean;
  folder: string;
  /** Null lets the service install its own Jellyfin. */
  jellyfin: { url: string; key: string } | null;
  /** Null after the automatic setup. */
  manual: ManualDetails | null;
}

const LETTERS = "abcdefghijklmnopqrstuvwxyz0123456789";

const randomSuffix = () =>
  Array.from(
    crypto.getRandomValues(new Uint8Array(6)),
    (byte) => LETTERS[byte % LETTERS.length],
  ).join("");

/** The answers a person starts with. The mirror needs a name nobody else has. */
export const firstAnswers = (): Answers => {
  const suffix = randomSuffix();
  return {
    languages: [],
    mirror: {
      kind: "new",
      title: `Films ${suffix}`,
      username: `films_${suffix}`,
      channel: "",
    },
    group: true,
    telegramSearch: true,
    seerr: true,
    folder: "",
    jellyfin: null,
    manual: null,
  };
};

export const isMirrorComplete = ({ kind, title, username, channel }: MirrorAnswer) => {
  switch (kind) {
    case "none":
      return true;
    case "existing":
      return channel.trim() !== "";
    case "new":
      return title.trim() !== "" && isUsernameAllowed(cleanUsername(username));
  }
};

export const isJellyfinComplete = (jellyfin: Answers["jellyfin"]) =>
  jellyfin === null || (jellyfin.url.trim() !== "" && jellyfin.key.trim() !== "");

const NO_DETAILS: ManualDetails = { apiId: "", apiHash: "", channel: "", bots: "" };

/** The answers in the form `/setup/save` takes. */
export const toSave = ({ languages, mirror, jellyfin, manual, ...rest }: Answers) => ({
  ...rest,
  ...(manual ?? NO_DETAILS),
  auto: manual === null,
  language: languages.join(","),
  uiLanguage: uiLanguage(),
  folder: rest.folder.trim(),
  jellyfinUrl: jellyfin?.url.trim() ?? "",
  jellyfinKey: jellyfin?.key.trim() ?? "",
  mirror: mirror.kind !== "none",
  mirrorTitle: mirror.kind === "new" ? mirror.title.trim() : "",
  mirrorUsername: mirror.kind === "new" ? cleanUsername(mirror.username) : "",
  mirrorChannel: mirror.kind === "existing" ? mirror.channel.trim() : "",
});
