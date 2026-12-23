import { TITLE_BAR_HEIGHT, WINDOW_COLORS, type Theme } from "@shared/theme";
import { BrowserWindow, nativeTheme, type BrowserWindowConstructorOptions } from "electron";

/** The page shows through the window buttons, so they sit on the top bar like the rest of it. */
const TRANSPARENT = "#00000000";

const isMac = process.platform === "darwin";

const colors = () => WINDOW_COLORS[nativeTheme.shouldUseDarkColors ? "dark" : "light"];

const overlay = () => ({
  color: TRANSPARENT,
  symbolColor: colors().foreground,
  height: TITLE_BAR_HEIGHT,
});

/** Hides the system title bar. The page's top bar takes its place, and the system draws only the window buttons. */
export const titleBarOptions = (): BrowserWindowConstructorOptions => ({
  backgroundColor: colors().background,
  ...(isMac
    ? {
        titleBarStyle: "hiddenInset",
        trafficLightPosition: { x: 18, y: (TITLE_BAR_HEIGHT - 16) / 2 },
        titleBarOverlay: true,
      }
    : { titleBarStyle: "hidden", titleBarOverlay: overlay() }),
});

const paint = (window: BrowserWindow) => {
  window.setBackgroundColor(colors().background);
  if (!isMac) {
    window.setTitleBarOverlay(overlay());
  }
};

/** Repaints the window buttons and background whenever the theme changes. */
export const followTheme = (window: BrowserWindow) => {
  const repaint = () => {
    paint(window);
  };
  nativeTheme.on("updated", repaint);
  window.once("closed", () => {
    nativeTheme.off("updated", repaint);
  });
};

/** Uses the theme chosen in the window for everything the system draws: window buttons, dialogs, menus. */
export const applyTheme = (theme: Theme) => {
  nativeTheme.themeSource = theme;
  BrowserWindow.getAllWindows().forEach(paint);
};
