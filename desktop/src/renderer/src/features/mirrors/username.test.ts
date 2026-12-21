import { expect, it } from "vitest";
import { cleanUsername, isUsernameAllowed } from "./username";

it("takes a name with or without its @", () => {
  expect(cleanUsername(" @sample_films ")).toBe("sample_films");
});

it.each(["", "films", "Sample_Films_2"])("allows %j", (name) => {
  expect(isUsernameAllowed(name)).toBe(true);
});

it.each(["film", "1films", "films_", "sample__films", "sample-films", "a".repeat(33)])(
  "refuses %j",
  (name) => {
    expect(isUsernameAllowed(name)).toBe(false);
  },
);
