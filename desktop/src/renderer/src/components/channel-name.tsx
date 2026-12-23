import { TelegramLink } from "@/components/telegram-link";
import { channelNumber } from "@/lib/format";
import { t } from "@/lib/i18n";

interface ChannelNameProps {
  name: string;
  id: number;
  username?: string;
}

/** The name of a channel, with its number when the mouse is over it and a link to open it in Telegram. */
export const ChannelName = ({ name, id, username }: ChannelNameProps) => {
  const number = channelNumber(id);
  const shown = [name.trim(), number].find((part) => part !== "") ?? t("Channel");
  return (
    <div className="flex min-w-0 items-center gap-1 font-medium">
      <span className="truncate" title={number}>
        {shown}
      </span>
      <TelegramLink username={username} channelId={id} />
    </div>
  );
};
