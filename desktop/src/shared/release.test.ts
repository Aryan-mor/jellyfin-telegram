import { describe, expect, it } from "vitest";
import {
  appNewerThanService,
  channelSetting,
  installScript,
  linuxInstallCommand,
  newerVersion,
} from "./release";

describe("installScript", () => {
  it("comes from the release the app belongs to", () => {
    expect(installScript("install.ps1", "1.0.50")).toMatch(/\/download\/v1\.0\.50\/install\.ps1$/);
  });

  it("is the newest stable one for an app built from source", () => {
    expect(installScript("install.ps1", "0.0.0")).toMatch(/\/latest\/download\/install\.ps1$/);
  });
});

describe("linuxInstallCommand", () => {
  it("stays on the nightly channel", () => {
    expect(channelSetting("1.0.50-nightly.03")).toEqual({ JFTG_CHANNEL: "nightly" });
    expect(linuxInstallCommand("1.0.50-nightly.03")).toMatch(
      /v1\.0\.50-nightly\.03\/install\.sh \| JFTG_NO_APP=1 JFTG_CHANNEL=nightly sh$/,
    );
  });

  it("names no channel for a stable app", () => {
    expect(linuxInstallCommand("1.0.50")).toMatch(/ \| JFTG_NO_APP=1 sh$/);
  });
});

describe("newerVersion", () => {
  it("compares dotted versions and nightlies", () => {
    expect(newerVersion("1.0.10", "1.0.9")).toBe(true);
    expect(newerVersion("1.0.9", "1.0.10")).toBe(false);
    expect(newerVersion("1.0.10-nightly.3", "1.0.10-nightly.2")).toBe(true);
    expect(newerVersion("1.0.10", "1.0.10")).toBe(false);
  });

  it("ranks a stable release above its own nightlies", () => {
    expect(newerVersion("1.0.10", "1.0.10-nightly.4")).toBe(true);
    expect(newerVersion("1.0.10-nightly.4", "1.0.10")).toBe(false);
    expect(newerVersion("1.0.11-nightly.1", "1.0.10")).toBe(true);
    expect(newerVersion("1.0.10-beta", "1.0.9")).toBe(false);
  });

  it("treats a released app as newer than an older released service", () => {
    expect(appNewerThanService("1.0.50", "1.0.49")).toBe(true);
    expect(appNewerThanService("0.0.0", "1.0.49")).toBe(false);
    expect(appNewerThanService("1.0.50", "dev")).toBe(false);
  });
});
