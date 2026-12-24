import { useQuery } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useState } from "react";
import { z } from "zod";
import { CheckOption } from "@/components/check-option";
import { Notice } from "@/components/notice";
import { ErrorNote, Field } from "@/components/page";
import { ProgressSteps } from "@/components/progress-steps";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { accountName } from "@/features/service/names";
import { useJob } from "@/features/service/queries";
import { useRestart } from "@/features/service/restart";
import type { TelegramAccount } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { handle, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { ask, write } from "@/lib/service";
import { flag, list, text } from "@/lib/service-schema";
import { accountState } from "./account-state";

const FEWEST = 2;
const MOST = 10;
const USUAL = 6;

const ownBotsSchema = z.object({
  bots: list(z.object({ username: z.string(), name: text, inChannel: flag })),
});

const useOwnBots = ({ userId, connected }: TelegramAccount) =>
  useQuery({
    queryKey: ["share", "own-bots", userId],
    queryFn: () => ask("/panel/share/own-bots", { userId }, ownBotsSchema),
    enabled: connected,
    // Each read is a chat with @BotFather, so it happens once each time the dialog opens.
    staleTime: Infinity,
    gcTime: 0,
    retry: false,
  });

interface OwnBotsProps {
  bots: z.infer<typeof ownBotsSchema>["bots"];
  picked: string[];
  onPick: (picked: string[]) => void;
}

const OwnBots = ({ bots, picked, onPick }: OwnBotsProps) => (
  <div className="space-y-2">
    <p className="text-sm font-medium">{t("Bots this account already has")}</p>
    <div className="max-h-48 space-y-2 overflow-y-auto pb-1">
      {bots.map(({ username, name, inChannel }) => (
        <CheckOption
          key={username}
          label={joined([handle(username), name, inChannel ? t("already in the channel") : ""])}
          disabled={inChannel}
          checked={inChannel || picked.includes(username)}
          onChange={(on) => {
            onPick(on ? [...picked, username] : picked.filter((item) => item !== username));
          }}
        />
      ))}
    </div>
    <p className="text-xs text-muted-foreground">
      {t(
        "Pick only bots that nothing else uses. A bot you pick gets a new token, and the old one stops working.",
      )}
    </p>
  </div>
);

const Working = ({ children }: { children: string }) => (
  <p className="flex items-center gap-2 text-sm text-muted-foreground">
    <Loader2 className="size-4 animate-spin" />
    {children}
  </p>
);

interface ChooseBotsProps {
  account: TelegramAccount;
  onStarted: () => Promise<unknown>;
}

const ChooseBots = ({ account, onStarted }: ChooseBotsProps) => {
  const own = useOwnBots(account);
  const [picked, setPicked] = useState<string[]>([]);
  const [total, setTotal] = useState(USUAL);
  const { busy, start } = useAction<"switch">();
  const bots = own.data?.bots ?? [];
  const taken = picked.length + bots.filter(({ inChannel }) => inChannel).length;
  const missing = Math.max(0, total - taken);
  const isReady = account.connected && account.admin;
  // An account that just signed in needs a moment to connect.
  const isConnecting = !account.connected && account.error === "";
  const canStart = isReady && !own.isLoading && total >= FEWEST && total <= MOST && taken <= MOST;

  const switchNow = async () => {
    await write("/panel/share/switch", { userId: account.userId, bots: total, reuse: picked });
    await onStarted();
  };

  return (
    <form
      className="space-y-4"
      onSubmit={(event) => {
        event.preventDefault();
        start("switch", switchNow);
      }}
    >
      <p className="text-sm">
        {t(
          "One step is left: this account needs its own bots. They replace the ones in use now. Do not sign out the other account before this is done.",
        )}
      </p>
      {!isReady && !isConnecting && <ErrorNote>{accountState(account)}</ErrorNote>}
      {isConnecting && <Working>{t("Connecting the account")}</Working>}
      {own.isLoading && <Working>{t("Asking @BotFather for the bots of this account")}</Working>}
      {own.isError && (
        <Notice tone="warn">
          {t("The bots of this account could not be listed. New ones can still be made.")}
        </Notice>
      )}
      {bots.length > 0 && <OwnBots bots={bots} picked={picked} onPick={setPicked} />}
      <Field
        label={t("Number of bots")}
        hint={
          missing === 0
            ? t("No new bot will be made.")
            : t("New bots to make: {{count}}", { count: missing })
        }
      >
        <Input
          type="number"
          className="w-32"
          min={FEWEST}
          max={MOST}
          value={total}
          onChange={(event) => {
            setTotal(Number(event.target.value));
          }}
        />
      </Field>
      <div className="flex justify-end">
        <Button type="submit" size="sm" disabled={!canStart} loading={busy !== null}>
          {t("Switch to this account")}
        </Button>
      </div>
    </form>
  );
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

interface SwitchDialogProps {
  account: TelegramAccount;
  onClose: () => void;
}

/** The short setup of an account that takes over: its bots, the work, and the restart. */
export const SwitchDialog = ({ account, onClose }: SwitchDialogProps) => {
  const { data: job, refetch } = useJob();
  const [isStarted, setIsStarted] = useState(false);
  const isRunning = job?.running === true;
  const hasFailed = !isRunning && job !== undefined && job.error !== "";

  return (
    <Dialog
      open
      onOpenChange={() => {
        // The progress is only shown here, so the dialog stays until the work is over.
        if (!(isStarted && isRunning)) {
          onClose();
        }
      }}
    >
      <DialogContent aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{t("Switch to {{name}}", { name: accountName(account) })}</DialogTitle>
        </DialogHeader>
        {isStarted && job ? (
          <>
            {/* The reversed column keeps the newest line in view, and the buttons below stay on screen. */}
            <div className="flex max-h-60 flex-col-reverse overflow-y-auto">
              <ProgressSteps lines={job.progress} />
            </div>
            {hasFailed && (
              <Notice
                tone="bad"
                action={
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => {
                      setIsStarted(false);
                    }}
                  >
                    {t("Try again")}
                  </Button>
                }
              >
                {job.error}
              </Notice>
            )}
            {!isRunning && !hasFailed && <Finished />}
          </>
        ) : (
          <ChooseBots
            account={account}
            onStarted={async () => {
              await refetch();
              setIsStarted(true);
            }}
          />
        )}
      </DialogContent>
    </Dialog>
  );
};
