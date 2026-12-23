export const THEMES = ["light", "dark", "system"] as const;

export type Theme = (typeof THEMES)[number];

/** --background and --foreground from theme.css, for what the main process paints around the page. */
export const WINDOW_COLORS = {
  light: { background: "#fffdfa", foreground: "#2b2723" },
  dark: { background: "#211f1d", foreground: "#f3eee8" },
} as const;

/** The top bar of the window is also its title bar. Matches --title-bar-height in index.css. */
export const TITLE_BAR_HEIGHT = 56;
