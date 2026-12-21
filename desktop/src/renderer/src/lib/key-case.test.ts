import { describe, expect, it } from "vitest";
import { camelKeys, snakeKeys } from "./key-case";

const SERVICE: unknown = JSON.parse(
  '{ "channel_id": 1, "mirrors": [{ "max_gb": 2, "title": "snake_value" }], "api_id": null }',
);
const WINDOW = { channelId: 1, mirrors: [{ maxGb: 2, title: "snake_value" }], apiId: null };

describe("key case", () => {
  it("renames the keys of an answer at every level, and leaves the values", () => {
    expect(camelKeys(SERVICE)).toEqual(WINDOW);
  });

  it("renames the keys of a request the same way back", () => {
    expect(snakeKeys(WINDOW)).toEqual(SERVICE);
  });
});
