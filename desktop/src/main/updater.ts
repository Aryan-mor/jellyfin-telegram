import { Channel } from "@shared/desktop-api";
import { updateChannel, type UpdateState } from "@shared/update-state";
import { app, BrowserWindow } from "electron";
import { autoUpdater } from "electron-updater";

const CHECK_EVERY_MS = 6 * 60 * 60 * 1000;
const START_DELAY_MS = 4000;

const idle = (supported: boolean): UpdateState => ({
  status: supported ? "idle" : "unsupported",
  supported,
});

let state: UpdateState = idle(false);
let timer: ReturnType<typeof setInterval> | undefined;
let startTimer: ReturnType<typeof setTimeout> | undefined;
let wired = false;

const canInstall = () =>
  app.isPackaged && (process.platform === "win32" || process.platform === "linux");

const canCheck = () => app.isPackaged;

const broadcast = () => {
  for (const window of BrowserWindow.getAllWindows()) {
    window.webContents.send(Channel.UpdateStateEvent, state);
  }
};

const setState = (next: UpdateState) => {
  state = next;
  broadcast();
};

const wireEvents = () => {
  if (wired) {
    return;
  }
  wired = true;
  autoUpdater.on("checking-for-update", () => {
    setState({ status: "checking", supported: canInstall() });
  });
  autoUpdater.on("update-available", (info) => {
    setState({
      status: "available",
      version: info.version,
      supported: canInstall(),
    });
  });
  autoUpdater.on("update-not-available", () => {
    setState({ status: "not-available", supported: canInstall() });
  });
  autoUpdater.on("download-progress", (progress) => {
    setState({
      status: "progress",
      version: state.version,
      percent: progress.percent,
      supported: canInstall(),
    });
  });
  autoUpdater.on("update-downloaded", (info) => {
    setState({
      status: "downloaded",
      version: info.version,
      percent: 100,
      supported: canInstall(),
    });
  });
  autoUpdater.on("error", (error) => {
    setState({
      status: "error",
      error: error.message,
      supported: canInstall(),
    });
  });
};

/** Current updater snapshot for a window that just opened. */
export const getUpdateState = (): UpdateState => state;

/** Looks for a newer desktop release. Unpackaged and failed checks stay quiet. */
const lookForUpdate = async (): Promise<UpdateState> => {
  if (!canCheck()) {
    setState(idle(false));
    return state;
  }
  try {
    await autoUpdater.checkForUpdates();
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    setState({ status: "error", error: message, supported: canInstall() });
  }
  return state;
};

const isInstalling = () =>
  state.supported && ["available", "progress", "downloaded"].includes(state.status);

/**
 * The check a person asks for. An update that is already on its way stays as it is, because a failed
 * check would take its install button away.
 */
export const checkForUpdates = (): Promise<UpdateState> =>
  isInstalling() ? Promise.resolve(state) : lookForUpdate();

/** Quits and installs a downloaded update, when this platform can do that. */
export const installUpdate = (): void => {
  if (!canInstall() || state.status !== "downloaded") {
    return;
  }
  autoUpdater.quitAndInstall();
};

const configure = () => {
  const channel = updateChannel(app.getVersion());
  autoUpdater.autoDownload = canInstall();
  autoUpdater.autoInstallOnAppQuit = canInstall();
  autoUpdater.allowPrerelease = channel === "nightly";
  autoUpdater.channel = channel;
  autoUpdater.allowDowngrade = false;
};

/** Starts packaged update checks after the window is ready, then every 6 hours. */
export const startUpdater = () => {
  if (!canCheck()) {
    state = idle(false);
    return;
  }
  configure();
  wireEvents();
  state = idle(canInstall());
  startTimer = setTimeout(() => {
    void lookForUpdate();
  }, START_DELAY_MS);
  timer = setInterval(() => {
    void lookForUpdate();
  }, CHECK_EVERY_MS);
};

/** Stops the periodic check when the app quits. */
export const stopUpdater = () => {
  if (startTimer !== undefined) {
    clearTimeout(startTimer);
    startTimer = undefined;
  }
  if (timer !== undefined) {
    clearInterval(timer);
    timer = undefined;
  }
};
