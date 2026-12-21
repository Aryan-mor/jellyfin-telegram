import { app, BrowserWindow, nativeTheme, session } from "electron";
import path from "node:path";
import { APP_ORIGIN } from "./app-protocol";
import { appIcon } from "./icon";
import { openLink } from "./links";

const PRELOAD = path.join(import.meta.dirname, "../preload/index.cjs");

/** The development server, which only exists when the app is not packaged. */
const devServer = () => (app.isPackaged ? undefined : process.env.ELECTRON_RENDERER_URL);

/** The only origin whose messages the main process accepts. */
export const windowOrigin = () => {
  const dev = devServer();
  return dev === undefined ? APP_ORIGIN : new URL(dev).origin;
};

const lockDown = (window: BrowserWindow) => {
  window.webContents.setWindowOpenHandler(({ url }) => {
    void openLink(url).catch(() => undefined);
    return { action: "deny" };
  });
  window.webContents.on("will-navigate", (event) => {
    if (!event.url.startsWith(`${windowOrigin()}/`)) {
      event.preventDefault();
    }
  });
};

/** No page here needs the camera, a location or similar. Copying text is the exception. */
export const refusePermissions = () => {
  session.defaultSession.setPermissionRequestHandler((_contents, permission, answer) => {
    answer(permission === "clipboard-sanitized-write");
  });
};

export const openMainWindow = () => {
  const window = new BrowserWindow({
    width: 1200,
    height: 800,
    minWidth: 480,
    minHeight: 560,
    show: false,
    autoHideMenuBar: true,
    title: app.isPackaged ? "Jellyfin Telegram" : "Jellyfin Telegram (dev)",
    icon: appIcon(),
    backgroundColor: nativeTheme.shouldUseDarkColors ? "#020618" : "#ffffff",
    webPreferences: {
      preload: PRELOAD,
      contextIsolation: true,
      sandbox: true,
      nodeIntegration: false,
    },
  });
  lockDown(window);
  if (!app.isPackaged) {
    window.on("page-title-updated", (event) => {
      event.preventDefault();
    });
  }
  window.once("ready-to-show", () => {
    window.show();
  });
  void window.loadURL(devServer() ?? `${APP_ORIGIN}/`);
  return window;
};
