import type { ReactNode } from "react";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { cn } from "@/lib/utils";

interface PageProps {
  title: string;
  text?: string;
  children?: ReactNode;
}

/** One screen: a heading, a line about it, and its cards. */
export const Page = ({ title, text, children }: PageProps) => (
  <div className="mx-auto w-full max-w-5xl space-y-4">
    <div>
      <h1 className="font-heading text-2xl font-semibold tracking-tight">{title}</h1>
      {text !== undefined && <p className="max-w-3xl text-sm text-muted-foreground">{text}</p>}
    </div>
    {children}
  </div>
);

interface SectionProps {
  title?: ReactNode;
  text?: ReactNode;
  actions?: ReactNode;
  children?: ReactNode;
  className?: string;
}

/** One card with a heading, a line under it, and buttons beside it. */
export const Section = ({ title, text, actions, children, className }: SectionProps) => (
  <Card className="gap-4 py-4">
    {title !== undefined && (
      <CardHeader className="px-4">
        <CardTitle>{title}</CardTitle>
        {text !== undefined && <CardDescription>{text}</CardDescription>}
        {actions !== undefined && (
          <CardAction className="flex flex-wrap justify-end gap-2">{actions}</CardAction>
        )}
      </CardHeader>
    )}
    {children !== undefined && (
      <CardContent className={cn("space-y-4 px-4 empty:hidden", className)}>{children}</CardContent>
    )}
  </Card>
);

interface RowProps {
  title: ReactNode;
  text?: ReactNode;
  children: ReactNode;
}

/** A name on one side and its control on the other. */
export const Row = ({ title, text, children }: RowProps) => (
  <div className="flex items-center justify-between gap-4">
    <div className="min-w-0">
      <div className="text-sm font-medium">{title}</div>
      {text !== undefined && <div className="text-sm text-muted-foreground">{text}</div>}
    </div>
    <div className="shrink-0">{children}</div>
  </div>
);

interface FieldProps {
  label: string;
  children: ReactNode;
  hint?: ReactNode;
  className?: string;
}

/** A control with its name above it. The label wraps the control, so a click on it works. */
export const Field = ({ label, children, hint, className }: FieldProps) => (
  <div className={cn("space-y-1.5", className)}>
    <label className="block space-y-1.5 text-sm font-medium">
      <span className="block">{label}</span>
      {children}
    </label>
    {hint !== undefined && <p className="text-xs text-muted-foreground">{hint}</p>}
  </div>
);

export const EmptyNote = ({ children }: { children: ReactNode }) => (
  <p className="py-6 text-center text-sm text-muted-foreground">{children}</p>
);

export const ErrorNote = ({ children }: { children: ReactNode }) => (
  <p role="alert" className="text-sm text-destructive">
    {children}
  </p>
);
