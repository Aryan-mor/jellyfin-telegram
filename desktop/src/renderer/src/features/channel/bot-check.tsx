import { useState } from "react";
import { z } from "zod";
import { ErrorNote } from "@/components/page";
import { StatusBadge, type Tone } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { useRefreshState } from "@/features/service/queries";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { ask } from "@/lib/service";
import { flag, list, number, text } from "@/lib/service-schema";

const checkSchema = z.object({
  ok: flag,
  fixed: number,
  error: text,
  bots: list(z.object({ id: z.number(), name: text, state: z.string(), detail: text })),
});

type Check = z.infer<typeof checkSchema>;

const stateOf = (state: string): { label: string; tone: Tone } => {
  switch (state) {
    case "ok":
      return { label: t("ok"), tone: "ok" };
    case "no_post":
      return { label: t("may not post"), tone: "bad" };
    case "offline":
      return { label: t("not connected"), tone: "warn" };
    default:
      return { label: t("not an admin"), tone: "bad" };
  }
};

const CheckResult = ({ check }: { check: Check }) => (
  <div className="space-y-1 text-sm">
    {check.bots.map(({ id, name, state, detail }) => {
      const { label, tone } = stateOf(state);
      return (
        <div key={id} className="flex flex-wrap items-center gap-2">
          <span className="font-medium">{name === "" ? t("bot {{id}}", { id }) : name}</span>
          <StatusBadge tone={tone}>{label}</StatusBadge>
          {state !== "ok" && <span className="text-muted-foreground">{detail}</span>}
        </div>
      );
    })}
    {check.fixed > 0 && (
      <p className="text-muted-foreground">{t("{{count}} bots added.", { count: check.fixed })}</p>
    )}
    {check.error !== "" && <ErrorNote>{check.error}</ErrorNote>}
  </div>
);

/** The mirror id that stands for the main channel. */
export const MAIN_CHANNEL = 0;

/** Makes every connected bot that is missing an admin of the main channel. */
export const promoteMissingBots = () =>
  ask("/panel/mirrors/check", { id: MAIN_CHANNEL, fix: true }, checkSchema);

/** Asks Telegram what each bot can do in one channel, and can add the bots that are missing. */
export const BotCheck = ({ mirrorId }: { mirrorId: number }) => {
  const [check, setCheck] = useState<Check | null>(null);
  const { busy, start } = useAction<"check" | "fix">();
  const refresh = useRefreshState();

  const run = async (fix: boolean) => {
    setCheck(await ask("/panel/mirrors/check", { id: mirrorId, fix }, checkSchema));
    if (fix) {
      await refresh();
    }
  };

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap gap-2">
        <Button
          size="sm"
          variant="outline"
          disabled={busy !== null}
          loading={busy === "check"}
          onClick={() => {
            start("check", () => run(false));
          }}
        >
          {t("Check bots in channel")}
        </Button>
        {check && !check.ok && (
          <Button
            size="sm"
            disabled={busy !== null}
            loading={busy === "fix"}
            onClick={() => {
              start("fix", () => run(true));
            }}
          >
            {t("Add the missing bots")}
          </Button>
        )}
      </div>
      {check && <CheckResult check={check} />}
    </div>
  );
};
