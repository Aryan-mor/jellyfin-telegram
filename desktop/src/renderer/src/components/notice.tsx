import type { ReactNode } from "react";
import type { Tone } from "@/components/status-badge";
import { cn } from "@/lib/utils";

const TONES: Record<Tone, string> = {
  bad: "border-destructive/30 bg-destructive/10",
  info: "bg-muted/50",
  ok: "border-emerald-500/30 bg-emerald-500/10",
  warn: "border-amber-500/30 bg-amber-500/10",
};

interface NoticeProps {
  tone?: Tone;
  children: ReactNode;
  action?: ReactNode;
}

/** A message with an optional button, shown between other cards. */
export const Notice = ({ tone = "info", children, action }: NoticeProps) => (
  <div
    role={tone === "bad" ? "alert" : "status"}
    className={cn(
      "flex flex-wrap items-center justify-between gap-3 rounded-lg border px-4 py-3 text-sm",
      TONES[tone],
    )}
  >
    <div className="min-w-0 flex-1">{children}</div>
    {action}
  </div>
);
