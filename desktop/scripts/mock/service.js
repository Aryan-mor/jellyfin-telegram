import http from "node:http";
import * as panel from "./data.js";
import * as setup from "./setup.js";

const reads = { ...panel.reads, ...setup.reads };
const changes = { ...panel.changes, ...setup.changes };

const CODE = "0".repeat(32);

const readBody = async (request) => {
  const parts = await Array.fromAsync(request);
  const text = Buffer.concat(parts).toString("utf8");
  return text === "" ? {} : JSON.parse(text);
};

const answerFor = async (request, { pathname, searchParams }, isFirstStart) => {
  if (pathname === "/panel/session") {
    const body = { code: CODE, setup: isFirstStart && setup.isSettingUp(), version: "0.5.0" };
    return { status: 200, body };
  }
  if (searchParams.get("code") !== CODE) {
    return { status: 403, body: { error: "the code is not right" } };
  }
  if (request.method === "POST") {
    const change = changes[pathname] ?? (() => ({ ok: true }));
    return { status: 200, body: change(await readBody(request)) };
  }
  const read = reads[pathname];
  return read ? { status: 200, body: read() } : { status: 404, body: { error: "not found" } };
};

/**
 * Starts a service with made-up data on a free port, and gives its address. A first start shows the
 * setup before everything else.
 */
export const startMockService = async ({ isFirstStart = false } = {}) => {
  const server = http.createServer((request, response) => {
    const url = new URL(request.url, "http://localhost");
    void answerFor(request, url, isFirstStart).then(({ status, body }) => {
      response.writeHead(status, { "Content-Type": "application/json" });
      response.end(JSON.stringify(body));
    });
  });
  await new Promise((resolve) => {
    server.listen(0, "127.0.0.1", resolve);
  });
  return `http://127.0.0.1:${server.address().port}`;
};
