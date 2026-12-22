import { WebLink } from "@/components/web-link";
import { handle } from "@/lib/format";
import { t } from "@/lib/i18n";

interface BotHandleProps {
  name: string;
  id: number;
}

/** A bot username that opens t.me in the browser. A bot with no username is only named by id. */
export const BotHandle = ({ name, id }: BotHandleProps) => {
  const username = name.replace(/^@/, "");
  if (username === "") {
    return t("bot {{id}}", { id });
  }
  return <WebLink url={`https://t.me/${username}`}>{handle(username)}</WebLink>;
};
