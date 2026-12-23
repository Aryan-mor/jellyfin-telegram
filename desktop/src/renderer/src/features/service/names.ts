import { handle } from "@/lib/format";
import { isolated, t } from "@/lib/i18n";
import type { Bot, TelegramAccount } from "./schema";

export const accountName = ({ username, phone, userId }: TelegramAccount) => {
  if (username !== "") {
    return handle(username);
  }
  return phone === "" ? t("user {{id}}", { id: userId }) : isolated(phone);
};

export const botName = ({ name, id }: Bot) =>
  name === "" ? t("bot {{id}}", { id }) : handle(name);
