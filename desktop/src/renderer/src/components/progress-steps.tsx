import { Check, Loader2, X } from "lucide-react";
import { z } from "zod";
import { cn } from "@/lib/utils";

export const progressLineSchema = z.object({
  text: z.string(),
  state: z.enum(["wait", "ok", "bad"]).catch("wait"),
});

type ProgressLine = z.infer<typeof progressLineSchema>;

const ICONS = {
  ok: <Check className="mt-0.5 size-4 shrink-0 text-emerald-600" />,
  bad: <X className="mt-0.5 size-4 shrink-0" />,
  wait: <Loader2 className="mt-0.5 size-4 shrink-0 animate-spin" />,
};

/** What a longer job did so far, one line for each step. */
export const ProgressSteps = ({ lines }: { lines: ProgressLine[] }) => {
  if (lines.length === 0) {
    return null;
  }
  return (
    <ul className="space-y-1.5 rounded-md border bg-muted/40 p-3 text-sm">
      {lines.map((line, index) => (
        <li
          key={index}
          className={cn(
            "flex items-start gap-2",
            line.state === "bad" && "text-destructive",
            line.state === "wait" && "text-muted-foreground",
          )}
        >
          {ICONS[line.state]}
          <span>{line.text}</span>
        </li>
      ))}
    </ul>
  );
};
