import { app } from "electron";
import fs from "node:fs";
import path from "node:path";

const DEFAULT_PORT = "8097";

/** Where the install scripts put the service. */
export const installFolder = () =>
  process.platform === "win32"
    ? path.join(process.env.LOCALAPPDATA ?? app.getPath("home"), "jellyfin-telegram")
    : (process.env.JFTG_DIR ?? path.join(app.getPath("home"), "jellyfin-telegram"));

/** The service program. */
export const serviceProgram = () =>
  path.join(
    installFolder(),
    process.platform === "win32" ? "jellyfin-telegram.exe" : "jellyfin-telegram",
  );

export const isInstalled = () => fs.existsSync(serviceProgram());

/** The port in a settings file, from a line such as GATEWAY_LISTEN=0.0.0.0:8097. */
export const portFrom = (settings: string) =>
  /^\s*GATEWAY_LISTEN\s*=\s*["']?[^\r\n"']*:(\d{1,5})["']?\s*$/m.exec(settings)?.[1] ??
  DEFAULT_PORT;

const readSettings = () => {
  try {
    return fs.readFileSync(path.join(installFolder(), ".env"), "utf8");
  } catch {
    return "";
  }
};

/** Where the service on this computer listens. JFTG_SERVICE_URL is for development. */
export const localAddress = () =>
  process.env.JFTG_SERVICE_URL ?? `http://127.0.0.1:${portFrom(readSettings())}`;
