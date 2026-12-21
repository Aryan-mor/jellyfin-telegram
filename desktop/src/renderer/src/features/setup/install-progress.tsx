import { useEffect, useRef } from "react";
import { Notice } from "@/components/notice";
import { Progress } from "@/components/progress";
import { t } from "@/lib/i18n";
import type { SetupStatus } from "./schema";
import { Step } from "./step";

/** The log of the installation, always at its newest line. */
const InstallLog = ({ lines }: { lines: string[] }) => {
  const box = useRef<HTMLPreElement>(null);
  useEffect(() => {
    box.current?.scrollTo({ top: box.current.scrollHeight });
  }, [lines.length]);
  return (
    <pre
      ref={box}
      dir="ltr"
      className="max-h-56 overflow-auto rounded-md border bg-muted/40 p-2 text-xs leading-5 wrap-break-word whitespace-pre-wrap"
    >
      {lines.join("\n")}
    </pre>
  );
};

/** What the service does between the last question and the finished library. */
export const InstallProgress = ({ status }: { status: SetupStatus }) => {
  const { stage, percent, detail, error, log, ready } = status;
  if (ready) {
    return <Step title={t("Installed")}>{t("Setup finished. The app opens in a moment.")}</Step>;
  }
  const title = stage === "" ? t("Installing") : stage;
  return (
    <Step title={title}>
      <Progress percent={percent} label={title} />
      <div className="flex justify-between gap-3 text-xs text-muted-foreground">
        <span>{detail}</span>
        <span>{percent}%</span>
      </div>
      {error === "" ? (
        <p className="text-sm text-muted-foreground">
          {t(
            "The first install downloads a few hundred MB and can take several minutes. It goes on when this window is closed.",
          )}
        </p>
      ) : (
        <Notice tone="bad">{error}</Notice>
      )}
      {log.length > 0 && <InstallLog lines={log} />}
    </Step>
  );
};
