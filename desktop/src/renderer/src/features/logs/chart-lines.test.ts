import { describe, expect, it } from "vitest";
import { CHART, curveThrough, pointNear, SHOWN_SECONDS, spotsOf } from "./chart-lines";

const point = (t: number, work: number) => ({ t, work, bytes: 0 });

describe("spotsOf", () => {
  it("draws a quiet line at the bottom", () => {
    expect(spotsOf([], 0).map(({ y }) => y)).toEqual([CHART.bottom, CHART.bottom]);
  });

  it("puts the busiest moment at the top and the end at the right", () => {
    const [start, end] = spotsOf([point(0, 0), point(SHOWN_SECONDS, 7)], 0);
    expect(start).toEqual({ x: 0, y: CHART.bottom });
    expect(end).toEqual({ x: CHART.width, y: CHART.top });
  });

  it("starts at the left when there is only one point", () => {
    expect(spotsOf([point(150, 2)], 0)).toHaveLength(2);
  });
});

it("joins the spots without a jump", () => {
  expect(
    curveThrough([
      { x: 0, y: 10 },
      { x: 10, y: 20 },
    ]),
  ).toBe("M0 10 C5 10 5 20 10 20");
});

it("finds the closest point, but none that is far away", () => {
  const points = [point(0, 1), point(5, 2), point(10, 3)];
  expect(pointNear(points, 6, 7)?.work).toBe(2);
  expect(pointNear(points, 60, 7)).toBeUndefined();
});
