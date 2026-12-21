import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

export type Tone = "bad" | "info" | "ok" | "warn";

const TONES: Record<Tone, string> = {
  bad: "bg-destructive/15 text-destructive",
  info: "bg-muted text-muted-foreground",
  ok: "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300",
  warn: "bg-amber-500/15 text-amber-700 dark:text-amber-300",
};

/** A small pill that says how something is. */
export const StatusBadge = ({ tone = "info", children }: { tone?: Tone; children: ReactNode }) => (
  <span
    className={cn(
      "inline-flex h-5 shrink-0 items-center rounded-full px-2 text-[11px] font-medium whitespace-nowrap",
      TONES[tone],
    )}
  >
    {children}
  </span>
);
