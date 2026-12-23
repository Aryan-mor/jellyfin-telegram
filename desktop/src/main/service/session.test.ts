import http from "node:http";
import type { AddressInfo } from "node:net";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { connect, connectLocal, connectRemote, request, restore, serviceAddress } from "./session";

const saved = vi.hoisted(() => ({ load: vi.fn(), save: vi.fn(), forget: vi.fn() }));

vi.mock("electron", () => ({ app: { getPath: () => "/nowhere", isPackaged: true } }));
vi.mock("./saved-server", () => ({
  loadServer: saved.load,
  saveServer: saved.save,
  forgetServer: saved.forget,
}));

const OLD_CODE = "a".repeat(32);
const NEW_CODE = "b".repeat(32);

/** A service that only knows its session and one page behind the code. */
const service = { code: OLD_CODE, setup: false, status: 200, sessions: 0 };

const server = http.createServer((incoming, answer) => {
  const url = new URL(incoming.url ?? "/", "http://localhost");
  const code = url.searchParams.get("code");
  if (url.pathname === "/panel/session") {
    service.sessions += 1;
    const known = code === null || code === service.code;
    answer.writeHead(known ? service.status : 403);
    answer.end(
      JSON.stringify(known ? { code: service.code, setup: service.setup, version: "1.0.0" } : {}),
    );
    return;
  }
  answer.writeHead(code === service.code ? 200 : 403);
  answer.end(JSON.stringify({ path: url.pathname }));
});

const isAddress = (address: AddressInfo | string | null): address is AddressInfo =>
  typeof address === "object" && address !== null;

let address = "";

beforeEach(async () => {
  Object.assign(service, { code: OLD_CODE, setup: false, status: 200, sessions: 0 });
  await new Promise<void>((resolve) => {
    server.listen(0, "127.0.0.1", resolve);
  });
  const listening = server.address();
  address = isAddress(listening) ? `http://127.0.0.1:${listening.port}` : "";
  vi.stubEnv("KINO_SERVICE_URL", address);
  vi.stubEnv("JFTG_SERVICE_URL", undefined);
  await connectLocal();
});

afterEach(async () => {
  vi.unstubAllEnvs();
  vi.clearAllMocks();
  server.closeAllConnections();
  await new Promise((resolve) => {
    server.close(resolve);
  });
});

const read = () => request({ method: "GET", path: "/panel/state" });

describe("connect", () => {
  it("tells a running service from one that is being set up", async () => {
    await expect(connect()).resolves.toMatchObject({ kind: "running", local: true, address });
    service.setup = true;
    await expect(connect()).resolves.toMatchObject({ kind: "setup" });
  });

  it("does not take a service that is still starting for an old one", async () => {
    service.status = 503;
    await expect(connect()).resolves.toMatchObject({ kind: "offline" });
  });

  it("says that a service without a session is too old", async () => {
    service.status = 404;
    await expect(connect()).resolves.toMatchObject({ kind: "outdated" });
  });
});

describe("which service is used", () => {
  const SAVED = { address: "http://192.168.1.9:8097", code: OLD_CODE };

  beforeEach(() => {
    saved.load.mockResolvedValue(SAVED);
  });

  it("takes KINO_SERVICE_URL before the older name and the saved server", async () => {
    vi.stubEnv("JFTG_SERVICE_URL", "http://127.0.0.1:1");
    await restore();
    expect(serviceAddress()).toBe(address);
    await expect(connect()).resolves.toMatchObject({ kind: "running", local: true, address });
  });

  it("takes JFTG_SERVICE_URL before the saved server", async () => {
    vi.stubEnv("KINO_SERVICE_URL", undefined);
    vi.stubEnv("JFTG_SERVICE_URL", address);
    await restore();
    expect(serviceAddress()).toBe(address);
  });

  it("goes to the saved server when the environment names none", async () => {
    vi.stubEnv("KINO_SERVICE_URL", undefined);
    await restore();
    expect(serviceAddress()).toBe(SAVED.address);
  });
});

describe("request", () => {
  it("adds the code, and asks for it only once", async () => {
    await expect(read()).resolves.toMatchObject({ status: 200 });
    await expect(request({ method: "DELETE", path: "/panel/requests/1" })).resolves.toMatchObject({
      status: 200,
    });
    const asked = service.sessions;
    await read();
    expect(service.sessions).toBe(asked);
  });

  it("asks for the code again after the service was installed again", async () => {
    await read();
    service.code = NEW_CODE;
    await expect(read()).resolves.toMatchObject({ status: 200 });
  });
});

describe("connectRemote", () => {
  it("keeps a server that accepts the code", async () => {
    const remote = { address, code: OLD_CODE };
    await expect(connectRemote(remote)).resolves.toMatchObject({ kind: "running", local: false });
    expect(saved.save).toHaveBeenCalledWith(remote);
  });

  it("goes back to the server before when the code is wrong", async () => {
    await expect(connectRemote({ address, code: NEW_CODE })).resolves.toMatchObject({
      kind: "denied",
    });
    expect(saved.save).not.toHaveBeenCalled();
    await expect(connect()).resolves.toMatchObject({ kind: "running", local: true });
  });
});
