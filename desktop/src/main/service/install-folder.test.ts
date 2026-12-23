import path from "node:path";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  environmentAddress,
  installFolder,
  localAddress,
  portFrom,
  serviceProgram,
} from "./install-folder";

const electron = vi.hoisted(() => ({ isPackaged: true }));

vi.mock("electron", () => ({
  app: {
    getPath: () => "/home/sample",
    getAppPath: () => "/repo/desktop",
    get isPackaged() {
      return electron.isPackaged;
    },
  },
}));

afterEach(() => {
  electron.isPackaged = true;
  vi.unstubAllEnvs();
});

describe("portFrom", () => {
  it.each([
    ["GATEWAY_LISTEN=0.0.0.0:9000", "9000"],
    ['API_ID=1\r\nGATEWAY_LISTEN=":8200"\r\nDATA_DIR=x', "8200"],
    ["GATEWAY_LISTEN=[::1]:8300", "8300"],
  ])("reads the port of %j", (settings, port) => {
    expect(portFrom(settings)).toBe(port);
  });

  it.each(["", "DATA_DIR=x", "# GATEWAY_LISTEN=0.0.0.0:9000", "GATEWAY_LISTEN=nonsense"])(
    "uses the usual port for %j",
    (settings) => {
      expect(portFrom(settings)).toBe("8099");
    },
  );
});

describe("localAddress", () => {
  const KINO = "http://127.0.0.1:8099";
  const OLDER = "http://127.0.0.1:8098";

  it.each([
    [KINO, OLDER, KINO],
    [KINO, undefined, KINO],
    [undefined, OLDER, OLDER],
    ["", OLDER, OLDER],
    ["not an address", OLDER, OLDER],
    ["127.0.0.1:8099/", undefined, KINO],
  ])("takes KINO_SERVICE_URL=%j before JFTG_SERVICE_URL=%j", (kino, older, wanted) => {
    vi.stubEnv("KINO_SERVICE_URL", kino);
    vi.stubEnv("JFTG_SERVICE_URL", older);
    expect(localAddress()).toBe(wanted);
  });

  it("uses the port of the installed service without either", () => {
    vi.stubEnv("KINO_SERVICE_URL", undefined);
    vi.stubEnv("JFTG_SERVICE_URL", undefined);
    vi.stubEnv("LOCALAPPDATA", "/nowhere");
    vi.stubEnv("JFTG_DIR", "/nowhere");
    expect(environmentAddress()).toBeUndefined();
    expect(localAddress()).toBe("http://127.0.0.1:8099");
  });
});

describe("the dev copy", () => {
  it("stays away from the installed service", () => {
    vi.stubEnv("KINO_SERVICE_URL", undefined);
    vi.stubEnv("JFTG_SERVICE_URL", undefined);
    vi.stubEnv("LOCALAPPDATA", "/installed");
    vi.stubEnv("JFTG_DIR", "/installed");
    electron.isPackaged = false;
    expect(installFolder()).toBe(path.join("/repo", ".dev"));
    expect(path.basename(serviceProgram())).toMatch(/^kino-dev(\.exe)?$/);
    expect(localAddress()).toBe("http://127.0.0.1:8100");
  });
});
