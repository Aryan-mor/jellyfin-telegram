import { useState } from "react";
import { toast } from "sonner";
import { Disclosure } from "@/components/disclosure";
import { Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useRefreshState } from "@/features/service/queries";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

/** Adds a bot that already has a token. */
export const AddBot = () => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"add">();
  const [token, setToken] = useState("");
  const add = async () => {
    await write("/panel/bots", { add: token.trim() });
    setToken("");
    toast(t("Saved. Restart to connect it."));
    await refresh();
  };
  return (
    <Section title={t("Add a bot")} text={t("Already have a token? Paste it here.")}>
      <Disclosure title={t("How to create a bot by hand")}>
        <ol className="list-decimal space-y-1 ps-4">
          <li>{t("Open @BotFather in Telegram.")}</li>
          <li>{t("Send /newbot.")}</li>
          <li>{t("Choose a display name, then a username that ends in bot.")}</li>
          <li>{t("Make the bot an admin of the library channel.")}</li>
          <li>{t("Paste the token below. Do not post it in the channel.")}</li>
        </ol>
      </Disclosure>
      <div className="flex gap-2">
        <Input
          dir="ltr"
          type="password"
          autoComplete="off"
          aria-label={t("Bot token")}
          value={token}
          placeholder="123456789:AAE..."
          onChange={(event) => {
            setToken(event.target.value);
          }}
        />
        <Button
          disabled={token.trim() === ""}
          loading={busy !== null}
          onClick={() => {
            start("add", add);
          }}
        >
          {t("Add")}
        </Button>
      </div>
    </Section>
  );
};
