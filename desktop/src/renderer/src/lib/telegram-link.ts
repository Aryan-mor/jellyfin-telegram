/** What is known about a Telegram chat: its public username and its numeric id. */
export interface TelegramChat {
  /** A public username, with or without a leading @. An invite code such as "+AbCd" also works. */
  username?: string | null;
  /** A Bot API chat id, such as -1001234567890 for a channel or group. */
  id?: number | string | null;
  /** The bare channel number the service keeps, without the -100 in front. */
  channelId?: number | null;
}

const USERNAME = /^(?:\+[\w-]{4,}|[a-z]\w{2,31})$/i;
const CHAT_ID = /^-100(\d+)$/;

/** The t.me address that opens a channel, group or bot in Telegram, or null when there is none. */
export const telegramLink = ({ username, id, channelId }: TelegramChat): string | null => {
  const name = (username ?? "")
    .trim()
    .replace(/^@/, "")
    .replace(/^(?:https?:\/\/)?t\.me\//i, "");
  if (USERNAME.test(name)) {
    return `https://t.me/${name}`;
  }
  const chat = CHAT_ID.exec(String(id ?? "").trim());
  if (chat?.[1] !== undefined && Number(chat[1]) > 0) {
    return `https://t.me/c/${chat[1]}/1`;
  }
  if (typeof channelId === "number" && Number.isSafeInteger(channelId) && channelId > 0) {
    return `https://t.me/c/${channelId}/1`;
  }
  return null;
};
