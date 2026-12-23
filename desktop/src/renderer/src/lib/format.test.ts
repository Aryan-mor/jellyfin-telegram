import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ago, count, fileSize, handle, joined, traffic } from "./format";
import { setUiLanguage } from "./i18n";

const NOW = 1_800_000_000;

beforeEach(() => {
  vi.useFakeTimers({ now: NOW * 1000 });
});

afterEach(() => {
  vi.useRealTimers();
  setUiLanguage("en");
});

describe("format", () => {
  it.each([
    [0, "not checked yet"],
    [NOW - 20, "just now"],
    [NOW + 60, "just now"],
    [NOW - 600, "10 min ago"],
    [NOW - 7200, "2 h ago"],
    [NOW - 5 * 86_400, "5 days ago"],
  ])("says how long ago %i was", (unix, text) => {
    expect(ago(unix)).toBe(text);
  });

  it("keeps sizes and names in order inside a right-to-left text", () => {
    setUiLanguage("fa");
    expect(fileSize(700_000_000)).toBe("\u2068700 MB\u2069");
    expect(handle("@sample")).toBe("\u2068@sample\u2069");
  });

  it("writes sizes the way people read them", () => {
    expect(fileSize(700_000_000)).toBe("700 MB");
    expect(fileSize(1_440_000_000)).toBe("1.4 GB");
    expect(traffic(2048)).toBe("2 KiB");
    expect(traffic(3 * 1024 ** 3)).toBe("3.0 GiB");
  });

  it("counts one and many", () => {
    expect(count(1, "file")).toBe("1 file");
    expect(count(0, "episode")).toBe("0 episodes");
  });

  it("writes one @ and leaves out empty parts", () => {
    expect(handle("@sample")).toBe("@sample");
    expect(handle("sample")).toBe("@sample");
    expect(joined(["a", "", undefined, "b"])).toBe("a · b");
  });
});
