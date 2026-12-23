import { app } from "electron";
import fs from "node:fs";
import path from "node:path";

/** Given by Windows at logon: show only the icon, not the window. */
export const ICON_ONLY = "--icon-only";

const args = [ICON_ONLY];

const marker = () => path.join(app.getPath("userData"), "start-with-windows");

export const startsWithWindows = () => app.getLoginItemSettings({ args }).openAtLogin;

export const setStartWithWindows = (openAtLogin: boolean) => {
  app.setLoginItemSettings({ openAtLogin, args });
};

/** Turns it on the first time only, so that a person who turns it off is not overruled. */
export const startWithWindowsAtFirst = () => {
  if (fs.existsSync(marker())) {
    return;
  }
  setStartWithWindows(true);
  fs.writeFileSync(marker(), "");
};
