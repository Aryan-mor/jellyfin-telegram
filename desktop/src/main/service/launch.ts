import { channelSetting, installScript, RELEASES } from "@shared/release";
import { app, net, shell } from "electron";
import { spawn } from "node:child_process";
import fs from "node:fs/promises";
import path from "node:path";
import { installFolder, isInstalled, serviceProgram } from "./install-folder";

const launched = (command: string, args: string[], options: Parameters<typeof spawn>[2]) =>
  new Promise<void>((resolve, reject) => {
    const child = spawn(command, args, { ...options, detached: true, stdio: "ignore" });
    child.once("error", reject);
    child.once("spawn", () => {
      child.unref();
      resolve();
    });
  });

/** Starts the installed service. It keeps running after this app is closed. */
export const startService = async () => {
  if (!isInstalled()) {
    throw new Error("The service is not installed on this computer.");
  }
  await launched(serviceProgram(), ["serve"], { cwd: installFolder(), windowsHide: true });
};

/** Installs or updates the service. On Windows it runs the install script in a visible window. */
export const installService = async () => {
  if (!app.isPackaged) {
    throw new Error("This is the dev app. Build its service with: pnpm run restart");
  }
  if (process.platform !== "win32") {
    await shell.openExternal(RELEASES);
    return;
  }
  const response = await net.fetch(installScript("install.ps1", app.getVersion()));
  if (!response.ok) {
    throw new Error(`The install script could not be downloaded (${response.status}).`);
  }
  const script = path.join(app.getPath("temp"), "kino-install.ps1");
  await fs.writeFile(script, await response.text());
  await launched(
    "cmd.exe",
    ["/c", "start", "", "powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script],
    {
      env: { ...process.env, JFTG_NO_APP: "1", ...channelSetting(app.getVersion()) },
      windowsHide: true,
    },
  );
};
