import { accountName, botName } from "@/features/service/names";
import type { ServiceState } from "@/features/service/schema";
import type { Point } from "./queries";

/** How many seconds the chart shows. */
export const SHOWN_SECONDS = 5 * 60;

export const CHART = { width: 1000, height: 220, top: 14, bottom: 210 };

export interface ChartLine {
  key: string;
  label: string;
  color: string;
  isBot: boolean;
  isOff: boolean;
  points: Point[];
}

const HUES = [210, 20, 150, 285, 45, 340, 180, 100, 245, 0];

const colorAt = (index: number) => `hsl(${HUES[index % HUES.length] ?? 0} 72% 56%)`;

/** One line for each bot and account, in a color that stays the same. */
export const chartLines = (
  { bots, telegram }: Pick<ServiceState, "bots" | "telegram">,
  series: { key: string; points: Point[] }[],
  from: number,
): ChartLine[] => {
  const who = [
    ...bots.map((bot) => ({
      key: `bot:${bot.id}`,
      label: botName(bot),
      isBot: true,
      isOff: !bot.connected,
    })),
    ...telegram.map((account) => ({
      key: `account:${account.userId}`,
      label: accountName(account),
      isBot: false,
      isOff: !account.connected,
    })),
  ];
  return who.map((one, index) => ({
    ...one,
    color: colorAt(index),
    points: (series.find(({ key }) => key === one.key)?.points ?? []).filter(({ t }) => t >= from),
  }));
};

interface Spot {
  x: number;
  y: number;
}

/** The places of a line in the drawing. Every line is scaled to its own busiest moment. */
export const spotsOf = (points: Point[], from: number): Spot[] => {
  const { width, top, bottom } = CHART;
  const [only] = points;
  if (!only) {
    return [
      { x: 0, y: bottom },
      { x: width, y: bottom },
    ];
  }
  const peak = Math.max(1, ...points.map(({ work }) => work));
  const spots = points.map(({ t, work }) => ({
    x: ((t - from) / SHOWN_SECONDS) * width,
    y: bottom - (work / peak) * (bottom - top),
  }));
  return points.length === 1 ? [{ x: 0, y: bottom }, ...spots] : spots;
};

/** Joins the spots with a curve that stays between them, so a quiet stretch does not bulge. */
export const curveThrough = (spots: Spot[]) =>
  spots
    .map(({ x, y }, index) => {
      const before = spots[index - 1];
      if (!before) {
        return `M${x} ${y}`;
      }
      const middle = (before.x + x) / 2;
      return `C${middle} ${before.y} ${middle} ${y} ${x} ${y}`;
    })
    .join(" ");

/** The same curve, closed at the bottom so it can be filled. */
export const areaUnder = (spots: Spot[]) => {
  const first = spots[0];
  const last = spots.at(-1);
  return first && last
    ? `${curveThrough(spots)} L${last.x} ${CHART.bottom} L${first.x} ${CHART.bottom} Z`
    : "";
};

/** The point closest to a moment, when there is one close enough. */
export const pointNear = (points: Point[], at: number, within: number) => {
  const near = points.filter(({ t }) => Math.abs(t - at) <= within);
  return near.reduce<Point | undefined>(
    (best, point) => (best && Math.abs(best.t - at) <= Math.abs(point.t - at) ? best : point),
    undefined,
  );
};
