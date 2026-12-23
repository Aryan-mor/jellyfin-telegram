import { describe, expect, it } from "vitest";
import { remoteServerSchema } from "./connection";
import { serviceRequestSchema } from "./desktop-api";

const CODE = "0123456789abcdef".repeat(2);

describe("remoteServerSchema", () => {
  it.each([
    ["192.168.1.20:8097", "http://192.168.1.20:8097"],
    ["https://sample.example.ts.net/panel?x=1", "https://sample.example.ts.net"],
  ])("cleans %s", (address, origin) => {
    expect(remoteServerSchema.parse({ address, code: ` ${CODE} ` })).toEqual({
      address: origin,
      code: CODE,
    });
  });

  it.each([
    { address: "file:///etc/passwd", code: CODE },
    { address: "", code: CODE },
    { address: "192.168.1.20:8097", code: "short" },
  ])("refuses $address with $code", (server) => {
    expect(remoteServerSchema.safeParse(server).success).toBe(false);
  });
});

describe("serviceRequestSchema", () => {
  const isAllowed = (path: string) =>
    serviceRequestSchema.safeParse({ method: "GET", path }).success;

  it("lets the window reach the settings and the setup", () => {
    expect(isAllowed("/panel/activity?kind=bot&id=1&page=2")).toBe(true);
    expect(isAllowed("/setup/auto/info")).toBe(true);
  });

  it.each(["/Users", "//other.example/panel/x", "http://other.example/panel/x", "/panel/../Users"])(
    "refuses %s",
    (path) => {
      expect(isAllowed(path)).toBe(false);
    },
  );
});
