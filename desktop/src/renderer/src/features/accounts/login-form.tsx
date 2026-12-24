import { useState, type ComponentProps } from "react";
import { toast } from "sonner";
import { z } from "zod";
import { ErrorNote, Field } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { messageOf, useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { ask, write } from "@/lib/service";
import { flag, number, text } from "@/lib/service-schema";

type Step = "code" | "password" | "phone";

const answerSchema = z.object({
  step: text,
  note: text,
  warning: text,
  userId: number,
  owner: flag,
});

/** The last answer of a sign-in. The owner is known only where the service lets an account in. */
export type SignedIn = Pick<z.infer<typeof answerSchema>, "warning" | "userId" | "owner">;

const isNextStep = (step: string): step is "code" | "password" =>
  step === "code" || step === "password";

const copyFor = (step: Step) => {
  switch (step) {
    case "phone":
      return {
        title: t("Your Telegram phone number"),
        help: t(
          "Use the account that is an admin of the channel, with the country code. Telegram sends nothing until you press the button.",
        ),
        button: t("Send code"),
      };
    case "code":
      return {
        title: t("Enter the code"),
        help: t(
          "Telegram sent a code to the Telegram app on that account, or by text message. It stays valid for a few minutes.",
        ),
        button: t("Confirm code"),
      };
    case "password":
      return {
        title: t("Two-step verification"),
        help: t("This account has a password. It goes to Telegram only and is not saved here."),
        button: t("Sign in"),
      };
  }
};

const INPUTS: Record<Step, ComponentProps<"input">> = {
  phone: { type: "tel", autoComplete: "off", placeholder: "+15551212" },
  code: { inputMode: "numeric", autoComplete: "one-time-code", placeholder: "12345" },
  password: { type: "password", autoComplete: "off" },
};

interface LoginFormProps {
  path: "/panel/accounts/login" | "/panel/share/login" | "/setup/auto/login";
  /** The person's own Telegram app, sent with the phone number. */
  api?: { apiId: string; apiHash: string };
  /** The service can send the code again by text message. */
  canResend?: boolean;
  /** The warning says why a signed-in account cannot use the channel yet. Mostly it is empty. */
  onDone: (answer: SignedIn) => void;
}

/** Signs in to Telegram: the phone number, the code, and the password when there is one. */
export const LoginForm = ({ path, api, canResend = false, onDone }: LoginFormProps) => {
  const [step, setStep] = useState<Step>("phone");
  const [value, setValue] = useState("");
  const [note, setNote] = useState("");
  const [problem, setProblem] = useState("");
  const { busy, start } = useAction<"next" | "resend">();
  const copy = copyFor(step);

  const goTo = (next: Step) => {
    setStep(next);
    setValue("");
  };

  const bodies = {
    phone: { phone: value.trim(), ...api },
    code: { code: value.trim() },
    password: { password: value },
  };

  const next = async () => {
    setProblem("");
    try {
      const answer = await ask(path, bodies[step], answerSchema);
      setNote(answer.note);
      if (isNextStep(answer.step)) {
        goTo(answer.step);
        setProblem(answer.warning);
        return;
      }
      onDone(answer);
    } catch (error) {
      setProblem(messageOf(error));
    }
  };

  const resend = async () => {
    const answer = await ask(path, { resend: true }, answerSchema);
    setNote(answer.note);
    toast(t("Asked Telegram to send it another way"));
  };

  const changeNumber = () => {
    goTo("phone");
    setNote("");
    // The service forgets the old number by itself when this does not arrive.
    write(path, { cancel: true }).catch(() => undefined);
  };

  return (
    <form
      className="space-y-3"
      onSubmit={(event) => {
        event.preventDefault();
        start("next", next);
      }}
    >
      <Field label={copy.title} hint={note === "" ? copy.help : note}>
        <Input
          key={step}
          autoFocus
          dir="ltr"
          disabled={busy !== null}
          value={value}
          onChange={(event) => {
            setValue(event.target.value);
          }}
          {...INPUTS[step]}
        />
      </Field>
      {problem !== "" && <ErrorNote>{problem}</ErrorNote>}
      <div className="flex flex-wrap justify-end gap-2">
        {canResend && step === "code" && (
          <Button
            size="sm"
            variant="ghost"
            disabled={busy !== null}
            loading={busy === "resend"}
            onClick={() => {
              start("resend", resend);
            }}
          >
            {t("Send by text message")}
          </Button>
        )}
        {step !== "phone" && (
          <Button size="sm" variant="ghost" disabled={busy !== null} onClick={changeNumber}>
            {t("Change number")}
          </Button>
        )}
        <Button
          type="submit"
          size="sm"
          disabled={value.trim() === "" || busy !== null}
          loading={busy === "next"}
        >
          {copy.button}
        </Button>
      </div>
    </form>
  );
};
