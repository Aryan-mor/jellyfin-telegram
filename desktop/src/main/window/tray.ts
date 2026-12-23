import { app, Menu, nativeImage, Tray } from "electron";
import devIcon from "../../../build/tray-dev.png?asset";
import prodIcon from "../../../build/tray.png?asset";
import { setStartWithWindows, startsWithWindows } from "./start-with-windows";

const ICON_SIZE = 32;

// Without a reference the icon disappears when memory is cleaned up.
let tray: Tray | undefined;

export const hasTray = () => tray !== undefined;

const menu = (open: () => void) =>
  Menu.buildFromTemplate([
    { label: "Open Kino", click: open },
    {
      label: "Start with Windows",
      type: "checkbox",
      checked: startsWithWindows(),
      visible: app.isPackaged,
      click: ({ checked }) => {
        setStartWithWindows(checked);
      },
    },
    { type: "separator" },
    {
      label: "Quit",
      click: () => {
        app.quit();
      },
    },
  ]);

/** The icon next to the clock. It stays when the window is closed. */
export const showTray = (open: () => void) => {
  const image = nativeImage.createFromPath(app.isPackaged ? prodIcon : devIcon);
  tray = new Tray(image.resize({ width: ICON_SIZE, height: ICON_SIZE, quality: "best" }));
  tray.setToolTip(app.isPackaged ? "Kino" : "Kino (dev)");
  tray.setContextMenu(menu(open));
  tray.on("click", open);
};
