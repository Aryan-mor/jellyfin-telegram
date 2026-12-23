import { useState } from "react";
import { confirm } from "@/components/confirm";
import { Notice } from "@/components/notice";
import { Field, Row, Section } from "@/components/page";
import { ProgressSteps } from "@/components/progress-steps";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { AddAccount } from "@/features/accounts/add-account";
import { accountName } from "@/features/service/names";
import { useJob } from "@/features/service/queries";
import { useRestart } from "@/features/service/restart";
import type { TelegramAccount } from "@/features/service/schema";
import { useService } from "@/features/service/use-service";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

const FEWEST = 2;
const MOST = 10;
const USUAL = 6;

const stateOf = ({ connected, admin, error }: TelegramAccount) => {
  if (error !== "") {
    return error;
  }
  if (!connected) {
    return t("not connected");
  }
  return admin ? t("admin") : t("not an admin");
};

const Finished = () => {
  const restart = useRestart();
  const { busy, start } = useAction<"restart">();
  return (
    <Notice
      tone="ok"
      action={
        <Button
          size="sm"
          loading={busy !== null}
          onClick={() => {
            start("restart", restart);
          }}
        >
          {t("Restart")}
        </Button>
      }
    >
      {t("The new bots are ready. Restart, then sign out the old account under Accounts.")}
    </Notice>
  );
};

/** Moves this installation to another Telegram account, with bots of its own. */
export const SwitchAccount = () => {
  const { telegram } = useService();
  const { data: job, refetch } = useJob();
  const [bots, setBots] = useState(USUAL);
  const [started, setStarted] = useState(false);
  const { busy, start } = useAction<"switch">();
  const running = job?.running === true;
  const canStart = !running && busy === null && bots >= FEWEST && bots <= MOST;

  const switchTo = async (account: TelegramAccount) => {
    const agreed = await confirm({
      title: t("Switch to {{name}}?", { name: accountName(account) }),
      text: t("Its bots replace the ones in use now. This takes a few minutes."),
      button: t("Switch"),
    });
    if (agreed) {
      await write("/panel/share/switch", { userId: account.userId, bots });
      await refetch();
      setStarted(true);
    }
  };

  return (
    <Section
      title={t("Switch this Kino to another account")}
      text={t(
        "The channel, the library, the users and the watched state stay. Only the bots are made again. Do not sign out first: the present account lets the new one in and makes its bots admins. It stays the owner of the channel.",
      )}
      actions={<AddAccount label={t("Sign in the other account")} path="/panel/share/login" />}
    >
      {telegram.length > 1 && (
        <>
          <Field label={t("Number of bots")}>
            <Input
              type="number"
              className="w-32"
              min={FEWEST}
              max={MOST}
              value={bots}
              onChange={(event) => {
                setBots(Number(event.target.value));
              }}
            />
          </Field>
          {telegram.map((account) => (
            <Row key={account.userId} title={accountName(account)} text={stateOf(account)}>
              <Button
                size="sm"
                variant="outline"
                disabled={!canStart || !account.connected || !account.admin}
                onClick={() => {
                  start("switch", () => switchTo(account));
                }}
              >
                {t("Switch to this account")}
              </Button>
            </Row>
          ))}
        </>
      )}
      {job && started && <ProgressSteps lines={job.progress} />}
      {job && started && job.error !== "" && <Notice tone="bad">{job.error}</Notice>}
      {job && started && !running && job.error === "" && <Finished />}
    </Section>
  );
};
