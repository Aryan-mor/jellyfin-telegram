import { useCallback, useState } from "react";
import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { Button } from "@/components/ui/button";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { cn } from "@/lib/utils";
import { firstAnswers, toSave, type Answers } from "./answers";
import { BotsStep } from "./bots-step";
import { ChannelStep } from "./channel-step";
import { ConnectStep } from "./connect-step";
import { FilterStep } from "./filter-step";
import { LanguageStep } from "./language-step";
import { LibraryStep } from "./library-step";
import { ManualStep } from "./manual-step";
import { useSetupStatus } from "./queries";
import type { Found, SetupInfo } from "./schema";
import { SignInStep } from "./sign-in-step";
import { SourcesStep } from "./sources-step";

type StepName =
  | "bots"
  | "channel"
  | "connect"
  | "filter"
  | "language"
  | "library"
  | "manual"
  | "signIn"
  | "sources";

const parts = (): { name: string; steps: StepName[] }[] => [
  { name: t("Sign in"), steps: ["connect", "signIn", "manual"] },
  { name: t("Channel"), steps: ["channel"] },
  { name: t("Bots"), steps: ["bots"] },
  { name: t("Library"), steps: ["library"] },
  { name: t("Channels"), steps: ["sources"] },
  { name: t("Filter"), steps: ["filter"] },
];

const Trail = ({ step }: { step: StepName }) => (
  <ol className="flex flex-wrap gap-x-3 text-xs text-muted-foreground">
    {parts().map(({ name, steps }, index) => {
      const isHere = steps.includes(step);
      return (
        <li
          key={name}
          aria-current={isHere ? "step" : undefined}
          className={cn(isHere && "font-medium text-foreground")}
        >
          {index + 1}. {name}
        </li>
      );
    })}
  </ol>
);

const SignOut = ({ onDone }: { onDone: () => void }) => {
  const { busy, start } = useAction<"sign-out">();
  const signOut = async () => {
    const agreed = await confirm({
      title: t("Sign out of Telegram?"),
      text: t("The session on this computer ends. Sign in again to continue setup."),
      button: t("Sign out"),
      danger: true,
    });
    if (agreed) {
      await write("/setup/auto/logout");
      toast(t("Signed out"));
      onDone();
    }
  };
  return (
    <Button
      size="sm"
      variant="ghost"
      loading={busy !== null}
      onClick={() => {
        start("sign-out", signOut);
      }}
    >
      {t("Sign out")}
    </Button>
  );
};

/** Asks everything the service needs to know, one step at a time. */
export const Questions = ({ info }: { info: SetupInfo }) => {
  const { refetch } = useSetupStatus();
  const afterLanguage: StepName = info.found ? "library" : "connect";
  // Always asked first. A language saved on this computer is only preselected.
  const [step, setStep] = useState<StepName>("language");
  const [signedIn, setSignedIn] = useState(info.signedIn);
  const [found, setFound] = useState<Found | undefined>(info.found ?? undefined);
  const [channel, setChannel] = useState("");
  const [answers, setAnswers] = useState(firstAnswers);

  const change = (part: Partial<Answers>) => {
    setAnswers((current) => ({ ...current, ...part }));
  };
  const goOnWith = useCallback((ready: Found) => {
    setFound(ready);
    setStep("library");
  }, []);
  const goToStart = () => {
    setStep("connect");
  };
  const finish = async () => {
    await write("/setup/save", toSave(answers));
    await refetch();
  };

  const screens: Record<StepName, () => React.JSX.Element> = {
    language: () => (
      <LanguageStep
        onNext={() => {
          setStep(afterLanguage);
        }}
      />
    ),
    connect: () => (
      <ConnectStep
        available={info.available}
        onAutomatic={(isSignedIn, ready) => {
          change({ manual: null });
          setSignedIn(isSignedIn);
          if (ready) {
            goOnWith(ready);
            return;
          }
          setStep(isSignedIn ? "channel" : "signIn");
        }}
        onManual={() => {
          setStep("manual");
        }}
      />
    ),
    signIn: () => (
      <SignInStep
        onBack={goToStart}
        onDone={() => {
          setSignedIn(true);
          setStep("channel");
        }}
      />
    ),
    channel: () => (
      <ChannelStep
        onExisting={(ready, typed) => {
          setChannel(typed);
          if (ready.bots.length > 0) {
            goOnWith(ready);
            return;
          }
          setStep("bots");
        }}
        onNew={() => {
          setChannel("");
          setStep("bots");
        }}
      />
    ),
    bots: () => <BotsStep channel={channel} onFound={goOnWith} />,
    manual: () => (
      <ManualStep
        onBack={goToStart}
        onDone={(manual) => {
          change({ manual });
          setStep("library");
        }}
      />
    ),
    library: () => (
      <LibraryStep
        answers={answers}
        found={answers.manual ? undefined : found}
        onChange={change}
        onNext={() => {
          setStep("sources");
        }}
      />
    ),
    sources: () => (
      <SourcesStep
        answers={answers}
        auto={answers.manual === null}
        onChange={change}
        onBack={() => {
          setStep("library");
        }}
        onNext={() => {
          setStep("filter");
        }}
      />
    ),
    filter: () => (
      <FilterStep
        answers={answers}
        onChange={change}
        onBack={() => {
          setStep("sources");
        }}
        onFinish={finish}
      />
    ),
  };

  return (
    <div className="space-y-4">
      {step !== "language" && (
        <div className="flex items-center justify-between gap-2">
          <Trail step={step} />
          {signedIn && (
            <SignOut
              onDone={() => {
                setSignedIn(false);
                setFound(undefined);
                setStep("connect");
              }}
            />
          )}
        </div>
      )}
      {screens[step]()}
    </div>
  );
};
