import { useState } from "react";
import { Notice } from "@/components/notice";
import { Section } from "@/components/page";
import { ProgressSteps } from "@/components/progress-steps";
import { SelectField, type Choice } from "@/components/select-field";
import { Button } from "@/components/ui/button";
import { SignInFirst } from "@/features/accounts/sign-in-first";
import { useJob } from "@/features/service/queries";
import { ADD_BOT_JOB } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { ReuseBots } from "./reuse-bots";

/** How many bots BotFather is asked for at once. */
const botAmounts = (): Choice[] => [
  { value: "1", label: t("1 bot") },
  { value: "2", label: t("2 bots") },
  { value: "3", label: t("3 bots") },
];

const CreateForm = () => {
  const { data: job, refetch } = useJob();
  const [amount, setAmount] = useState("1");
  const [started, setStarted] = useState(false);
  const { busy, start } = useAction<"create">();
  const running = job?.running === true && job.kind !== ADD_BOT_JOB;

  const create = async () => {
    await write("/panel/bots/create", { count: Number(amount) });
    setStarted(true);
    await refetch();
  };

  return (
    <>
      <div className="flex gap-2">
        <SelectField
          label={t("How many bots")}
          className="w-32"
          value={amount}
          choices={botAmounts()}
          onChange={setAmount}
        />
        <Button
          disabled={running}
          loading={busy !== null}
          onClick={() => {
            start("create", create);
          }}
        >
          {running ? t("Working…") : t("Create")}
        </Button>
      </div>
      {job && job.kind !== ADD_BOT_JOB && (started || running) && (
        <ProgressSteps lines={job.progress} />
      )}
      {job && job.kind !== ADD_BOT_JOB && started && job.error !== "" && (
        <Notice tone="bad">{job.error}</Notice>
      )}
      {job && started && job.owned.length > 0 && (
        <ReuseBots
          path="/panel/bots/reuse"
          owned={job.owned}
          disabled={running}
          onStarted={refetch}
        />
      )}
    </>
  );
};

/** Lets @BotFather make new bots with the signed-in account. */
export const CreateBots = ({ signedIn }: { signedIn: boolean }) => (
  <Section
    title={t("Create bots automatically")}
    text={t(
      "Makes new bots with @BotFather using your Telegram account and adds them as admins of the main channel. They connect after a restart.",
    )}
  >
    {signedIn ? <CreateForm /> : <SignInFirst />}
  </Section>
);
