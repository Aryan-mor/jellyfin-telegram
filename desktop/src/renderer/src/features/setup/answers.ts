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
  folder: string;
  /** Null after the automatic setup. */
  manual: ManualDetails | null;
  directOn: boolean;
  directAutoAdd: boolean;
  directAutoAddTouched: boolean;
  directChannels: string[];
  newsOn: boolean;
  newsAutoAdd: boolean;
  newsAutoAddTouched: boolean;
  newsChannels: string[];
  indexQualities: string[];
  indexSkipCam: boolean;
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
    folder: "",
    manual: null,
    directOn: false,
    directAutoAdd: true,
    directAutoAddTouched: false,
    directChannels: [],
    newsOn: false,
    newsAutoAdd: true,
    newsAutoAddTouched: false,
    newsChannels: [],
    indexQualities: [],
    indexSkipCam: false,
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

const NO_DETAILS: ManualDetails = { apiId: "", apiHash: "", channel: "", bots: "" };

/** The answers in the form `/setup/save` takes. */
export const toSave = ({
  languages,
  mirror,
  manual,
  directOn,
  directAutoAdd,
  directChannels,
  newsOn,
  newsAutoAdd,
  newsChannels,
  indexQualities,
  indexSkipCam,
  folder,
  group,
  telegramSearch,
}: Answers) => ({
  ...(manual ?? NO_DETAILS),
  auto: manual === null,
  language: languages.join(","),
  uiLanguage: uiLanguage(),
  folder: folder.trim(),
  group,
  telegramSearch,
  mirror: mirror.kind !== "none",
  mirrorTitle: mirror.kind === "new" ? mirror.title.trim() : "",
  mirrorUsername: mirror.kind === "new" ? cleanUsername(mirror.username) : "",
  mirrorChannel: mirror.kind === "existing" ? mirror.channel.trim() : "",
  directEnabled: directOn,
  directAutoAdd: directOn ? directAutoAdd : false,
  directChannels: directOn ? directChannels : [],
  newsEnabled: newsOn,
  newsAutoAdd: newsOn ? newsAutoAdd : false,
  newsChannels: newsOn ? newsChannels : [],
  indexQualities,
  indexSkipCam,
});
