import { useEffect, useState } from "react";
import { Notice } from "@/components/notice";
import { Field } from "@/components/page";
import { ProgressSteps } from "@/components/progress-steps";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ReuseBots } from "@/features/bots/reuse-bots";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { useSetupJob } from "./queries";
import type { Found } from "./schema";
import { Step, StepActions } from "./step";

const FEWEST = 2;
const MOST = 10;
const USUAL = 6;

interface CreateFormProps {
  channel: string;
  disabled: boolean;
  onStarted: () => Promise<unknown>;
}

const CreateForm = ({ channel, disabled, onStarted }: CreateFormProps) => {
  const { busy, start } = useAction<"create">();
  const [title, setTitle] = useState(() => t("Jellyfin library"));
  const [bots, setBots] = useState(USUAL);
  const create = async () => {
    await write("/setup/auto/create", { title, channel, bots });
    await onStarted();
  };
  return (
    <>
      {channel === "" && (
        <Field label={t("Channel name")}>
          <Input
            value={title}
            onChange={(event) => {
              setTitle(event.target.value);
            }}
          />
        </Field>
      )}
      <Field
        label={t("Number of bots")}
        hint={t(
          "Five is the usual number. Two or more is enough if Telegram will not make all of them.",
        )}
      >
        <Input
          type="number"
          min={FEWEST}
          max={MOST}
          value={bots}
          onChange={(event) => {
            setBots(Number(event.target.value));
          }}
        />
      </Field>
      <StepActions>
        <Button
          disabled={disabled || bots < FEWEST || bots > MOST}
          loading={busy !== null}
          onClick={() => {
            start("create", create);
          }}
        >
          {channel === "" ? t("Create channel and bots") : t("Create bots")}
        </Button>
      </StepActions>
    </>
  );
};

interface BotsStepProps {
  /** A channel that is there already. Empty makes a new one. */
  channel: string;
  onFound: (found: Found) => void;
}

/** Makes the bots, and the channel when there is none, then goes on by itself. */
export const BotsStep = ({ channel, onFound }: BotsStepProps) => {
  const { data: job, refetch } = useSetupJob();
  const running = job?.running === true;
  const owned = job?.owned ?? [];
  const found = running ? undefined : job?.found;

  useEffect(() => {
    if (found) {
      onFound(found);
    }
  }, [found, onFound]);

  return (
    <Step title={t("Bots")}>
      {owned.length > 0 ? (
        <ReuseBots path="/setup/auto/reuse" owned={owned} disabled={running} onStarted={refetch} />
      ) : (
        !running && <CreateForm channel={channel} disabled={!job} onStarted={refetch} />
      )}
      <ProgressSteps lines={job?.progress ?? []} />
      {job && job.error !== "" && <Notice tone="bad">{job.error}</Notice>}
    </Step>
  );
};
