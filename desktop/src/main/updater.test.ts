import { updateChannel, type UpdateState } from "@shared/update-state";
import { EventEmitter } from "node:events";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

describe("updateChannel", () => {
  it("follows nightly when the version says so", () => {
    expect(updateChannel("1.0.45-nightly.2")).toBe("nightly");
  });

  it("follows latest for a stable version", () => {
    expect(updateChannel("1.0.44")).toBe("latest");
  });
});

class FakeUpdater extends EventEmitter {
  autoDownload = false;
  autoInstallOnAppQuit = false;
  allowPrerelease = false;
  allowDowngrade = true;
  channel: string | null = null;
  checkForUpdates = vi.fn(() => Promise.resolve(null));
  quitAndInstall = vi.fn();
}

const electron = { isPackaged: true, version: "1.0.44", sent: [] as UpdateState[] };
let fake = new FakeUpdater();

vi.mock("electron", () => ({
  app: {
    get isPackaged() {
      return electron.isPackaged;
    },
    getVersion: () => electron.version,
  },
  BrowserWindow: {
    getAllWindows: () => [
      { webContents: { send: (_: string, state: UpdateState) => electron.sent.push(state) } },
    ],
  },
}));

vi.mock("electron-updater", () => ({
  get autoUpdater() {
    return fake;
  },
}));

const setPlatform = (platform: NodeJS.Platform) => {
  Object.defineProperty(process, "platform", { value: platform, configurable: true });
};

const realPlatform = process.platform;

const load = async () => {
  vi.resetModules();
  return import("./updater");
};

describe("updater", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    fake = new FakeUpdater();
    electron.isPackaged = true;
    electron.version = "1.0.44";
    electron.sent = [];
    setPlatform("win32");
  });

  afterEach(() => {
    vi.useRealTimers();
    setPlatform(realPlatform);
  });

  it("stays off in an unpackaged app", async () => {
    electron.isPackaged = false;
    const updater = await load();
    updater.startUpdater();
    await vi.advanceTimersByTimeAsync(10_000);
    expect(fake.checkForUpdates).not.toHaveBeenCalled();
    expect(updater.getUpdateState()).toEqual({ status: "unsupported", supported: false });
  });

  it("follows the stable channel for a stable version", async () => {
    const updater = await load();
    updater.startUpdater();
    expect(fake.channel).toBe("latest");
    expect(fake.allowPrerelease).toBe(false);
    expect(fake.autoDownload).toBe(true);
    expect(fake.allowDowngrade).toBe(false);
    updater.stopUpdater();
  });

  it("follows the nightly channel for a nightly version", async () => {
    electron.version = "1.0.45-nightly.2";
    const updater = await load();
    updater.startUpdater();
    expect(fake.channel).toBe("nightly");
    expect(fake.allowPrerelease).toBe(true);
    expect(fake.allowDowngrade).toBe(false);
    updater.stopUpdater();
  });

  it("only reports updates on macOS, where the build is unsigned", async () => {
    setPlatform("darwin");
    const updater = await load();
    updater.startUpdater();
    expect(fake.autoDownload).toBe(false);
    expect(fake.autoInstallOnAppQuit).toBe(false);
    fake.emit("update-available", { version: "1.0.50" });
    expect(updater.getUpdateState()).toEqual({
      status: "available",
      version: "1.0.50",
      supported: false,
    });
    updater.installUpdate();
    expect(fake.quitAndInstall).not.toHaveBeenCalled();
    updater.stopUpdater();
  });

  it("checks after the start delay, then every 6 hours, until stopped", async () => {
    const updater = await load();
    updater.startUpdater();
    expect(fake.checkForUpdates).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(5000);
    expect(fake.checkForUpdates).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(6 * 60 * 60 * 1000);
    expect(fake.checkForUpdates).toHaveBeenCalledTimes(2);
    updater.stopUpdater();
    await vi.advanceTimersByTimeAsync(12 * 60 * 60 * 1000);
    expect(fake.checkForUpdates).toHaveBeenCalledTimes(2);
  });

  it("passes every updater event on to the window", async () => {
    const updater = await load();
    updater.startUpdater();
    fake.emit("checking-for-update");
    fake.emit("update-available", { version: "1.0.50" });
    fake.emit("download-progress", { percent: 42 });
    fake.emit("update-downloaded", { version: "1.0.50" });
    fake.emit("update-not-available", {});
    fake.emit("error", new Error("offline"));
    expect(electron.sent.map((state) => state.status)).toEqual([
      "checking",
      "available",
      "progress",
      "downloaded",
      "not-available",
      "error",
    ]);
    expect(electron.sent[2]).toMatchObject({ version: "1.0.50", percent: 42, supported: true });
    expect(electron.sent[5]).toMatchObject({ error: "offline" });
    updater.stopUpdater();
  });

  it("installs only once an update has downloaded", async () => {
    const updater = await load();
    updater.startUpdater();
    updater.installUpdate();
    expect(fake.quitAndInstall).not.toHaveBeenCalled();
    fake.emit("update-downloaded", { version: "1.0.50" });
    updater.installUpdate();
    expect(fake.quitAndInstall).toHaveBeenCalledTimes(1);
    updater.stopUpdater();
  });

  it("turns a failed check into an error state", async () => {
    const updater = await load();
    updater.startUpdater();
    fake.checkForUpdates.mockRejectedValueOnce(new Error("no network"));
    const state = await updater.checkForUpdates();
    expect(state).toMatchObject({ status: "error", error: "no network" });
    updater.stopUpdater();
  });

  it("keeps a downloaded update when a person checks again", async () => {
    const updater = await load();
    updater.startUpdater();
    fake.emit("update-downloaded", { version: "1.0.50" });
    const state = await updater.checkForUpdates();
    expect(state).toMatchObject({ status: "downloaded", version: "1.0.50" });
    expect(fake.checkForUpdates).not.toHaveBeenCalled();
    updater.stopUpdater();
  });

  it("checks again on macOS, where a found update is not on its way", async () => {
    setPlatform("darwin");
    const updater = await load();
    updater.startUpdater();
    fake.emit("update-available", { version: "1.0.50" });
    await updater.checkForUpdates();
    expect(fake.checkForUpdates).toHaveBeenCalledTimes(1);
    updater.stopUpdater();
  });
});
