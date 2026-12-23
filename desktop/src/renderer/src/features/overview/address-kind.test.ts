import { expect, it } from "vitest";
import { addressKind, sortAddresses } from "./address-kind";

it.each([
  ["http://100.122.54.9:8099", "tailscale"],
  ["http://100.64.0.1:8099", "tailscale"],
  ["http://100.128.0.1:8099", "global"],
  ["http://kino.tail1234.ts.net:8099", "tailscale"],
  ["http://8.8.8.8:8099", "global"],
  ["https://kino.example.com", "global"],
  ["http://192.168.2.75:8099", "local"],
  ["http://10.0.0.5:8099", "local"],
  ["http://172.16.4.2:8099", "local"],
  ["http://172.32.4.2:8099", "global"],
  ["http://kino.local:8099", "local"],
  ["http://[fe80::1]:8099", "local"],
  ["http://localhost:8099", "this-pc"],
  ["http://127.0.0.1:8099", "this-pc"],
  ["http://[::1]:8099", "this-pc"],
])("%s is %s", (url, kind) => {
  expect(addressKind(url)).toBe(kind);
});

it("puts the addresses that work from anywhere first", () => {
  expect(
    sortAddresses([
      "http://localhost:8099",
      "http://192.168.2.75:8099",
      "http://100.122.54.9:8099",
      "",
    ]),
  ).toEqual(["http://100.122.54.9:8099", "http://192.168.2.75:8099", "http://localhost:8099"]);
});
