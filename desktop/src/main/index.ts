import { app, BrowserWindow } from "electron";
import path from "node:path";
import { registerHandlers } from "./ipc";
import { restore } from "./service/session";
import { registerAppScheme, serveApp } from "./window/app-protocol";
import { openMainWindow, refusePermissions } from "./window/main-window";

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

const start = async () => {
  await app.whenReady();
  await restore();
  serveApp(path.join(import.meta.dirname, "../renderer"));
  refusePermissions();
  registerHandlers();
  openMainWindow();
  app.on("activate", showWindow);
};

if (app.requestSingleInstanceLock()) {
  registerAppScheme();
  app.enableSandbox();
  app.on("second-instance", showWindow);
  app.on("window-all-closed", () => {
    if (process.platform !== "darwin") {
      app.quit();
    }
  });
  void start();
} else {
  app.quit();
}
