import type { LucideIcon } from "lucide-react";
import { Link } from "react-router";
import { Card } from "@/components/ui/card";
import { cn } from "@/lib/utils";

interface StatCardProps {
  label: string;
  value: string;
  note: string;
  icon?: LucideIcon;
  to?: string;
}

/** One number of an overview. With `to` it opens the screen the number comes from. */
export const StatCard = ({ label, value, note, icon, to }: StatCardProps) => {
  const Icon = icon;
  const card = (
    <Card
      className={cn("h-full gap-1 px-4 py-3", to !== undefined && "softkey hover:bg-secondary/50")}
    >
      <div className="flex items-center justify-between gap-2 text-xs font-medium text-muted-foreground">
        {label}
        {Icon && <Icon className="size-4 shrink-0" />}
      </div>
      <div className="truncate font-heading text-2xl font-semibold tabular-nums">{value}</div>
      <div className="truncate text-xs text-muted-foreground">{note}</div>
    </Card>
  );
  return to === undefined ? (
    card
  ) : (
    <Link to={to} className="rounded-xl outline-none focus-visible:ring-[3px]">
      {card}
    </Link>
  );
};
