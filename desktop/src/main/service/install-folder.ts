import { remoteServerSchema } from "@shared/connection";
import { app } from "electron";
import fs from "node:fs";
import path from "node:path";

const DEFAULT_PORT = "8099";
// The dev copy never falls back to the port of the installed service.
const DEV_PORT = "8100";

const installedFolder = () =>
  process.platform === "win32"
    ? path.join(process.env.LOCALAPPDATA ?? app.getPath("home"), "kino")
    : (process.env.JFTG_DIR ?? path.join(app.getPath("home"), "kino"));

/** Where the service is. An unpackaged app uses the dev copy that restart.ps1 makes in .dev. */
export const installFolder = () =>
  app.isPackaged ? installedFolder() : path.join(app.getAppPath(), "..", ".dev");

/** The service program. */
export const serviceProgram = () => {
  const name = app.isPackaged ? "kino" : "kino-dev";
  return path.join(installFolder(), process.platform === "win32" ? `${name}.exe` : name);
};

export const isInstalled = () => fs.existsSync(serviceProgram());

/** The port in a settings file, from a line such as GATEWAY_LISTEN=0.0.0.0:8099. */
export const portFrom = (settings: string) =>
  /^\s*GATEWAY_LISTEN\s*=\s*["']?[^\r\n"']*:(\d{1,5})["']?\s*$/m.exec(settings)?.[1] ??
  (app.isPackaged ? DEFAULT_PORT : DEV_PORT);

const readSettings = () => {
  try {
    return fs.readFileSync(path.join(installFolder(), ".env"), "utf8");
  } catch {
    return "";
  }
};

/**
 * The service named in the environment, or undefined. JFTG_SERVICE_URL is the older name. A value
 * that is empty or not an address counts as not set.
 */
export const environmentAddress = () =>
  [process.env.KINO_SERVICE_URL, process.env.JFTG_SERVICE_URL]
    .map((value) => remoteServerSchema.shape.address.safeParse(value).data)
    .find((address) => address !== undefined);

/** Where the service on this computer listens. */
export const localAddress = () =>
  environmentAddress() ?? `http://127.0.0.1:${portFrom(readSettings())}`;
