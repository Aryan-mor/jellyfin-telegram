import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

interface BigChoiceProps {
  title: string;
  text?: string;
  selected?: boolean;
  disabled?: boolean;
  onSelect: () => void;
  /** Shown inside the card while it is selected. */
  children?: ReactNode;
}

/** One of a few ways to go on, with room for its own fields. */
export const BigChoice = ({
  title,
  text,
  selected = false,
  disabled,
  onSelect,
  children,
}: BigChoiceProps) => (
  <div
    className={cn(
      "rounded-lg border bg-card",
      !selected && "softkey",
      selected && "border-primary bg-accent/40",
    )}
  >
    <button
      type="button"
      aria-pressed={selected}
      disabled={disabled}
      className="w-full rounded-lg p-4 text-start hover:bg-accent disabled:opacity-50"
      onClick={onSelect}
    >
      <span className="block text-sm font-medium">{title}</span>
      {text !== undefined && (
        <span className="mt-1 block text-sm text-muted-foreground">{text}</span>
      )}
    </button>
    {selected && children !== undefined && <div className="space-y-3 px-4 pb-4">{children}</div>}
  </div>
);
