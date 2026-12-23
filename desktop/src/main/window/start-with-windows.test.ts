import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { beforeEach, expect, it, vi } from "vitest";
import {
  setStartWithWindows,
  startsWithWindows,
  startWithWindowsAtFirst,
} from "./start-with-windows";

const system = vi.hoisted(() => ({ folder: "", isOn: false }));

vi.mock("electron", () => ({
  app: {
    getPath: () => system.folder,
    getLoginItemSettings: () => ({ openAtLogin: system.isOn }),
    setLoginItemSettings: ({ openAtLogin }: { openAtLogin: boolean }) => {
      system.isOn = openAtLogin;
    },
  },
}));

beforeEach(() => {
  system.folder = fs.mkdtempSync(path.join(os.tmpdir(), "jftg-"));
  system.isOn = false;
});

it("is on after the first start", () => {
  startWithWindowsAtFirst();
  expect(startsWithWindows()).toBe(true);
});

it("stays off when a person turned it off", () => {
  startWithWindowsAtFirst();
  setStartWithWindows(false);
  startWithWindowsAtFirst();
  expect(startsWithWindows()).toBe(false);
});
