import path from "node:path";
import { describe, expect, it, vi } from "vitest";
import { fileFor } from "./app-protocol";

vi.mock("electron", () => ({ net: {}, protocol: {} }));

const FOLDER = path.resolve("/app/renderer");

describe("fileFor", () => {
  it("opens the page for the bare address", () => {
    expect(fileFor(FOLDER, "/")).toBe(path.join(FOLDER, "index.html"));
  });

  it("finds a file with a space in its name", () => {
    expect(fileFor(FOLDER, "/assets/a%20b.js")).toBe(path.join(FOLDER, "assets", "a b.js"));
  });

  it.each(["/../secret.txt", "/assets/../../secret.txt", "/%2e%2e%2fsecret.txt", "/..%5csecret"])(
    "refuses %s, which is outside the folder",
    (pathname) => {
      const file = fileFor(FOLDER, pathname);
      expect(file === null || file.startsWith(FOLDER + path.sep)).toBe(true);
    },
  );
});
