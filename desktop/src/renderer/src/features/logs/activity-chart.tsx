import { useEffect, useState, type PointerEvent } from "react";
import { EmptyNote, Section } from "@/components/page";
import { useService } from "@/features/service/use-service";
import { clockTime, joined, traffic } from "@/lib/format";
import { t } from "@/lib/i18n";
import {
  areaUnder,
  CHART,
  chartLines,
  curveThrough,
  pointNear,
  SHOWN_SECONDS,
  spotsOf,
  type ChartLine,
} from "./chart-lines";
import { useSeries, type Point } from "./queries";

/** The time of the service, counted on between two answers, so the lines keep moving. */
const useServiceClock = (now: number | undefined, readAt: number) => {
  const [local, setLocal] = useState(() => Date.now());
  useEffect(() => {
    const timer = setInterval(() => {
      setLocal(Date.now());
    }, 1000);
    return () => {
      clearInterval(timer);
    };
  }, []);
  return now === undefined ? local / 1000 : now + Math.max(0, local - readAt) / 1000;
};

const GridLines = () => {
  const { width, top, bottom } = CHART;
  return [0, 1, 2, 3].map((row) => {
    const y = top + (row / 3) * (bottom - top);
    const isFloor = row === 3;
    return (
      <line
        key={row}
        x1={0}
        x2={width}
        y1={y}
        y2={y}
        stroke="currentColor"
        strokeOpacity={isFloor ? 0.25 : 0.1}
        strokeDasharray={isFloor ? undefined : "4 6"}
        vectorEffect="non-scaling-stroke"
      />
    );
  });
};

const Line = ({ line, from }: { line: ChartLine; from: number }) => {
  const spots = spotsOf(line.points, from);
  return (
    <g opacity={line.isOff ? 0.55 : 1}>
      <path d={areaUnder(spots)} fill={line.color} fillOpacity={0.08} />
      <path
        d={curveThrough(spots)}
        fill="none"
        stroke={line.color}
        strokeWidth={2.25}
        strokeLinecap="round"
        strokeLinejoin="round"
        strokeDasharray={line.isOff ? "5 5" : undefined}
        vectorEffect="non-scaling-stroke"
      />
    </g>
  );
};

const workText = ({ isBot, isOff }: ChartLine, point: Point | undefined) => {
  if (isOff) {
    return t("Off");
  }
  if (!point) {
    return "–";
  }
  return isBot
    ? joined([`${point.work} ${t("blocks")}`, traffic(point.bytes)])
    : `${point.work} ${t("events")}`;
};

const Dot = ({ color }: { color: string }) => (
  <span className="size-2.5 shrink-0 rounded-full" style={{ background: color }} />
);

interface ReadingProps {
  lines: ChartLine[];
  share: number;
  at: number;
  within: number;
}

/** What every line says at the place of the mouse. */
const Reading = ({ lines, share, at, within }: ReadingProps) => (
  <>
    <div
      className="pointer-events-none absolute inset-y-0 w-px bg-foreground/30"
      style={{ left: `${share * 100}%` }}
    />
    <div
      className="pointer-events-none absolute top-1 z-10 min-w-40 space-y-1 rounded-lg border bg-popover px-3 py-2 text-xs shadow-lg"
      style={
        share > 0.6 ? { right: `${(1 - share) * 100 + 1.5}%` } : { left: `${share * 100 + 1.5}%` }
      }
    >
      <div className="font-medium">{clockTime(at)}</div>
      {lines.map((line) => (
        <div key={line.key} className="flex items-center gap-2">
          <Dot color={line.color} />
          <span className="flex-1 truncate">{line.label}</span>
          <span className="text-muted-foreground tabular-nums">
            {workText(line, pointNear(line.points, at, within))}
          </span>
        </div>
      ))}
    </div>
  </>
);

interface LegendProps {
  lines: ChartLine[];
  hidden: string[];
  onToggle: (key: string) => void;
}

const Legend = ({ lines, hidden, onToggle }: LegendProps) => (
  <div className="flex flex-wrap gap-2">
    {lines.map((line) => (
      <button
        key={line.key}
        type="button"
        aria-pressed={!hidden.includes(line.key)}
        title={t("Show or hide this line")}
        className="flex items-center gap-2 rounded-full border px-2.5 py-1 text-xs hover:bg-accent/50 aria-[pressed=false]:opacity-40"
        onClick={() => {
          onToggle(line.key);
        }}
      >
        <Dot color={line.color} />
        <span className="font-medium">{line.label}</span>
      </button>
    ))}
  </div>
);

/** The work of every bot and account in the last minutes. */
export const ActivityChart = () => {
  const state = useService();
  const { data, dataUpdatedAt } = useSeries();
  const to = useServiceClock(data?.now, dataUpdatedAt);
  const [hidden, setHidden] = useState<string[]>([]);
  const [mouse, setMouse] = useState<number | null>(null);
  const from = to - SHOWN_SECONDS;
  const lines = chartLines(state, data?.series ?? [], from);
  const shown = lines.filter(({ key }) => !hidden.includes(key));

  const follow = ({ clientX, currentTarget }: PointerEvent) => {
    const { left, width } = currentTarget.getBoundingClientRect();
    setMouse(Math.min(1, Math.max(0, (clientX - left) / width)));
  };

  return (
    <Section
      title={t("Activity")}
      text={t(
        "Last 5 minutes. A line drops to the bottom when it is off or idle, and rises as it works more.",
      )}
    >
      {lines.length === 0 ? (
        <EmptyNote>{t("No bots or accounts yet.")}</EmptyNote>
      ) : (
        // Time runs from left to right in every language, like the numbers on a clock.
        <div dir="ltr" className="space-y-3">
          <div
            className="relative touch-none"
            onPointerMove={follow}
            onPointerLeave={() => {
              setMouse(null);
            }}
          >
            <svg
              viewBox={`0 0 ${CHART.width} ${CHART.height}`}
              preserveAspectRatio="none"
              className="block h-56 w-full overflow-hidden"
              role="img"
              aria-label={t("Activity of every bot and account")}
            >
              <GridLines />
              {shown.map((line) => (
                <Line key={line.key} line={line} from={from} />
              ))}
            </svg>
            {mouse !== null && (
              <Reading
                lines={shown}
                share={mouse}
                at={from + mouse * SHOWN_SECONDS}
                within={(data?.step ?? 5) * 1.5}
              />
            )}
          </div>
          <div className="flex justify-between text-[10px] text-muted-foreground">
            <span>{clockTime(from)}</span>
            <span>{clockTime(from + SHOWN_SECONDS / 2)}</span>
            <span>{t("Now")}</span>
          </div>
          <Legend
            lines={lines}
            hidden={hidden}
            onToggle={(key) => {
              setHidden(
                hidden.includes(key) ? hidden.filter((item) => item !== key) : [...hidden, key],
              );
            }}
          />
        </div>
      )}
    </Section>
  );
};
