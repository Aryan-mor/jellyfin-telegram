import { app, BrowserWindow } from "electron";
import path from "node:path";
import { registerHandlers } from "./ipc";
import { restore } from "./service/session";
import { startUpdater, stopUpdater } from "./updater";
import { registerAppScheme, serveApp } from "./window/app-protocol";
import { openMainWindow, refusePermissions } from "./window/main-window";
import { ICON_ONLY, startWithWindowsAtFirst } from "./window/start-with-windows";
import { hasTray, showTray } from "./window/tray";

// The same id as in electron-builder.yml, so that Windows shows one button for a pinned app.
// Unpackaged dev and mock use another id, so they do not share that button with the installed app.
const APP_ID = app.isPackaged ? "io.github.aryan-mor.kino" : "io.github.aryan-mor.kino.dev";

// Keep unpackaged settings apart from the installed app, so both can run at once.
if (!app.isPackaged) {
  app.setPath("userData", path.join(app.getPath("appData"), "Kino Dev"));
}

const showWindow = () => {
  const [window] = BrowserWindow.getAllWindows();
  if (!window) {
    openMainWindow();
    return;
  }
  if (window.isMinimized()) {
    window.restore();
  }
  window.focus();
};

const showIcon = () => {
  if (process.platform !== "win32") {
    return;
  }
  app.setAppUserModelId(APP_ID);
  if (app.isPackaged) {
    startWithWindowsAtFirst();
  }
  showTray(showWindow);
};

const start = async () => {
  await app.whenReady();
  await restore();
  serveApp(path.join(import.meta.dirname, "../renderer"));
  refusePermissions();
  registerHandlers();
  showIcon();
  if (!hasTray() || !process.argv.includes(ICON_ONLY)) {
    openMainWindow();
  }
  startUpdater();
  app.on("activate", showWindow);
  app.on("before-quit", stopUpdater);
};

if (app.requestSingleInstanceLock()) {
  registerAppScheme();
  app.enableSandbox();
  app.on("second-instance", showWindow);
  app.on("window-all-closed", () => {
    if (process.platform !== "darwin" && !hasTray()) {
      app.quit();
    }
  });
  void start();
} else {
  app.quit();
}
