import { spawn } from "node:child_process";
import { fileURLToPath } from "node:url";
import { startMockService } from "./mock/service.js";

// Opens the app against made-up data, so no real service, library or Telegram account is touched.
// "pnpm dev:mock setup" begins with the first-time setup.
const address = await startMockService({ isFirstStart: process.argv.includes("setup") });
const vite = fileURLToPath(
  new URL("../node_modules/electron-vite/bin/electron-vite.js", import.meta.url),
);
const child = spawn(process.execPath, [vite, "dev"], {
  stdio: "inherit",
  env: { ...process.env, JFTG_SERVICE_URL: address },
});
child.on("exit", (code) => {
  process.exit(code ?? 0);
});
