import type { ReactNode } from "react";

interface StepProps {
  title: string;
  text?: string;
  children: ReactNode;
}

/** One question of the setup. */
export const Step = ({ title, text, children }: StepProps) => (
  <div className="space-y-4">
    <div>
      <h1 className="text-lg font-semibold">{title}</h1>
      {text !== undefined && <p className="text-sm text-muted-foreground">{text}</p>}
    </div>
    {children}
  </div>
);

/** The buttons at the end of a step. */
export const StepActions = ({ children }: { children: ReactNode }) => (
  <div className="flex justify-end gap-2">{children}</div>
);
