import { useEffect, useState } from "react";
import { CopyField } from "@/components/copy-field";
import { Notice } from "@/components/notice";
import { ErrorNote, Field, Row, Section } from "@/components/page";
import { ProgressSteps } from "@/components/progress-steps";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { useJob, useRefreshState } from "@/features/service/queries";
import { ADD_BOT_JOB } from "@/features/service/schema";
import type { MirrorKind } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { KindPicks } from "./kind-picks";
import { cleanUsername, isUsernameAllowed } from "./username";

interface FormProps {
  needsBot: boolean;
  onClose: () => void;
  onCreated: () => Promise<unknown>;
}

const CreateForm = ({ needsBot, onClose, onCreated }: FormProps) => {
  const { busy, start } = useAction<"create">();
  const [title, setTitle] = useState("");
  const [isPublic, setPublic] = useState(true);
  const [typedName, setTypedName] = useState("");
  const [kinds, setKinds] = useState<MirrorKind[]>(["movie", "series"]);
  const [wantsBot, setWantsBot] = useState(false);
  const username = cleanUsername(typedName);
  const badName = isPublic && !isUsernameAllowed(username);
  const withBot = wantsBot || needsBot;

  const create = () => {
    start("create", async () => {
      await write("/panel/mirrors/create", {
        title: title.trim(),
        public: isPublic,
        username,
        kinds,
        bot: withBot ? "new" : "",
      });
      await onCreated();
      onClose();
    });
  };

  return (
    <div className="space-y-4">
      <Field label={t("Channel name")}>
        <Input
          value={title}
          placeholder={t("Films")}
          onChange={(event) => {
            setTitle(event.target.value);
          }}
        />
      </Field>
      <Row
        title={t("Public")}
        text={
          isPublic
            ? t("Anyone with the link can join. A random username is chosen unless you type one.")
            : t("Only people you invite can join.")
        }
      >
        <Switch aria-label={t("Public")} checked={isPublic} onCheckedChange={setPublic} />
      </Row>
      {isPublic && (
        <Field label={t("Username, optional")}>
          <Input
            dir="ltr"
            value={typedName}
            aria-invalid={badName}
            placeholder={t("Leave empty for a random one")}
            onChange={(event) => {
              setTypedName(event.target.value);
            }}
          />
        </Field>
      )}
      {badName && (
        <ErrorNote>{t("Use 5 to 32 letters, digits or _, starting with a letter.")}</ErrorNote>
      )}
      <div className="space-y-1.5">
        <div className="text-sm font-medium">{t("Parts to copy")}</div>
        <KindPicks value={kinds} onChange={setKinds} />
      </div>
      <Row
        title={t("Create a new bot too")}
        text={t(
          "Every connected bot is made an admin of the mirror. A new bot joins the pool after a restart.",
        )}
      >
        <Switch
          aria-label={t("Create a new bot too")}
          checked={withBot}
          disabled={needsBot}
          onCheckedChange={setWantsBot}
        />
      </Row>
      <div className="flex justify-end gap-2">
        <Button size="sm" variant="ghost" onClick={onClose}>
          {t("Cancel")}
        </Button>
        <Button
          size="sm"
          disabled={title.trim() === "" || kinds.length === 0 || badName}
          loading={busy !== null}
          onClick={create}
        >
          {t("Create")}
        </Button>
      </div>
    </div>
  );
};

/** Makes a new channel that gets a copy of a part of the library. */
export const CreateMirror = ({ needsBot }: { needsBot: boolean }) => {
  const refresh = useRefreshState();
  const { data: job, refetch } = useJob();
  const [open, setOpen] = useState(false);
  const [started, setStarted] = useState(false);
  const running = job?.running === true && job.kind !== ADD_BOT_JOB;
  const finished = started && !running;

  useEffect(() => {
    if (finished) {
      void refresh();
    }
  }, [finished, refresh]);

  return (
    <Section
      title={t("Create mirror")}
      text={t(
        "Makes a new channel with your Telegram account, makes every bot an admin, and starts copying. Nothing to do in Telegram.",
      )}
      actions={
        !open && (
          <Button
            size="sm"
            disabled={running}
            onClick={() => {
              setOpen(true);
            }}
          >
            {t("Create mirror")}
          </Button>
        )
      }
    >
      {open && (
        <CreateForm
          needsBot={needsBot}
          onClose={() => {
            setOpen(false);
          }}
          onCreated={() => {
            setStarted(true);
            return refetch();
          }}
        />
      )}
      {job && job.kind !== ADD_BOT_JOB && (started || running) && (
        <>
          <ProgressSteps lines={job.progress} />
          {job.error !== "" && <Notice tone="bad">{job.error}</Notice>}
          {job.result && job.result.link !== "" && (
            <CopyField label={t("Public link")} value={job.result.link} />
          )}
        </>
      )}
    </Section>
  );
};
