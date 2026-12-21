import { describe, expect, it, vi } from "vitest";
import { portFrom } from "./install-folder";

vi.mock("electron", () => ({ app: { getPath: () => "/home/sample" } }));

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
      expect(portFrom(settings)).toBe("8097");
    },
  );
});
