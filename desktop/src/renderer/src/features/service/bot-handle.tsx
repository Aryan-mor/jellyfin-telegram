import { TelegramLink } from "@/components/telegram-link";
import { handle } from "@/lib/format";
import { t } from "@/lib/i18n";

interface BotHandleProps {
  name: string;
  id: number;
}

/** A bot username with an icon that opens it in Telegram. A bot with no username is only named by id. */
export const BotHandle = ({ name, id }: BotHandleProps) => {
  const username = name.replace(/^@/, "").trim();
  if (username === "") {
    return t("bot {{id}}", { id });
  }
  return (
    <span className="inline-flex items-center gap-1">
      <span>{handle(username)}</span>
      <TelegramLink username={username} />
    </span>
  );
};
