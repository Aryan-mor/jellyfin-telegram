import { channelNumber } from "@/lib/format";
import { t } from "@/lib/i18n";

/** The name of a channel, with its number when the mouse is over it. */
export const ChannelName = ({ name, id }: { name: string; id: number }) => {
  const number = channelNumber(id);
  const shown = [name.trim(), number].find((part) => part !== "") ?? t("Channel");
  return (
    <div className="font-medium" title={number}>
      {shown}
    </div>
  );
};
