import { ChevronRight } from "lucide-react";
import type { ReactNode } from "react";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { cn } from "@/lib/utils";

interface DisclosureProps {
  title: string;
  meta?: string;
  actions?: ReactNode;
  defaultOpen?: boolean;
  /** Part of another list, so it is drawn lighter. */
  nested?: boolean;
  children: ReactNode;
}

/** A heading that shows or hides what is under it. */
export const Disclosure = ({
  title,
  meta,
  actions,
  defaultOpen = false,
  nested = false,
  children,
}: DisclosureProps) => (
  <Collapsible
    defaultOpen={defaultOpen}
    className={cn("rounded-lg border", nested && "bg-muted/30")}
  >
    <div className="flex flex-wrap items-center gap-2 px-3 py-2">
      <CollapsibleTrigger className="group flex min-w-0 flex-1 items-center gap-2 text-start text-sm">
        <ChevronRight className="size-4 shrink-0 transition-transform group-data-[state=open]:rotate-90 rtl:rotate-180" />
        <span className="truncate font-medium">{title}</span>
        {meta !== undefined && (
          <span className="shrink-0 text-xs text-muted-foreground">{meta}</span>
        )}
      </CollapsibleTrigger>
      {actions}
    </div>
    <CollapsibleContent className="space-y-2 border-t px-3 py-2 text-sm">
      {children}
    </CollapsibleContent>
  </Collapsible>
);
