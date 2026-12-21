/** How far something is, from 0 to 100. */
export const Progress = ({ percent, label }: { percent: number; label: string }) => (
  <div
    role="progressbar"
    aria-label={label}
    aria-valuenow={Math.round(percent)}
    aria-valuemin={0}
    aria-valuemax={100}
    className="h-2 overflow-hidden rounded-full bg-muted"
  >
    <div className="h-full bg-primary transition-all" style={{ width: `${percent}%` }} />
  </div>
);
