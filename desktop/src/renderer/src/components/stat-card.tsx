import { Link } from "react-router";
import { Card } from "@/components/ui/card";
import { cn } from "@/lib/utils";

interface StatCardProps {
  label: string;
  value: string;
  note: string;
  to?: string;
  tip?: string;
}

/** One number of an overview. With `to` it opens the screen the number comes from. */
export const StatCard = ({ label, value, note, to, tip }: StatCardProps) => {
  const card = (
    <Card
      className={cn("gap-0 px-4 py-3", to !== undefined && "transition-colors hover:bg-accent")}
    >
      <div className="text-xs text-muted-foreground">{label}</div>
      <div className="truncate text-xl font-bold" title={tip}>
        {value}
      </div>
      <div className="truncate text-xs text-muted-foreground">{note}</div>
    </Card>
  );
  return to === undefined ? card : <Link to={to}>{card}</Link>;
};
