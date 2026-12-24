import { useState } from "react";
import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { Disclosure } from "@/components/disclosure";
import { Notice } from "@/components/notice";
import { Section } from "@/components/page";
import { ProgressSteps } from "@/components/progress-steps";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useJob, useRefreshState } from "@/features/service/queries";
import { ADD_BOT_JOB } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { isolated, t } from "@/lib/i18n";
import { write } from "@/lib/service";

const POLL_MS = 1000;

const pause = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

const askToMakeAdmin = (bot: string) =>
  confirm({
    title: t("Add the bot to the channel?"),
    text: t(
      "The token works, but {{name}} is not an admin of the library channel. Make it an admin with your Telegram account and add it?",
      { name: isolated(bot) },
    ),
    button: t("Make admin and add"),
  });

/** Adds a bot that already has a token. */
export const AddBot = () => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"add">();
  const [token, setToken] = useState("");
  const [sent, setSent] = useState(false);
  const { data: job, refetch } = useJob();
  const own = job?.kind === ADD_BOT_JOB ? job : undefined;
  const running = own?.running === true;

  // The token stays in the field until the bot is saved, so a failed try needs no second paste.
  const send = async (body: { add: string; makeAdmin?: boolean }) => {
    await write("/panel/bots", body);
    let latest = await refetch();
    setSent(true);
    while (!latest.isError && latest.data?.running === true) {
      await pause(POLL_MS);
      latest = await refetch();
    }
    return latest.isError ? undefined : latest.data;
  };

  const add = async () => {
    const value = token.trim();
    let done = await send({ add: value });
    const bot = done?.result?.needsAdmin ?? "";
    if (bot !== "" && (await askToMakeAdmin(bot))) {
      done = await send({ add: value, makeAdmin: true });
    }
    if (done?.error === "") {
      setToken("");
      toast(t("Saved. Restart to connect it."));
      await refresh();
    }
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
          loading={busy !== null || running}
          onClick={() => {
            start("add", add);
          }}
        >
          {t("Add")}
        </Button>
      </div>
      {own && (sent || running) && <ProgressSteps lines={own.progress} />}
      {own && sent && own.error !== "" && <Notice tone="bad">{own.error}</Notice>}
    </Section>
  );
};
