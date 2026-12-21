import { describe, expect, it } from "vitest";
import { channelSetting, installScript, linuxInstallCommand } from "./release";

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
