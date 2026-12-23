import { THEMES, type Theme } from "@shared/theme";
import { createStore, useStore } from "./store";

export { THEMES };

const STORAGE_KEY = "theme";
const systemDark = window.matchMedia("(prefers-color-scheme: dark)");

const isTheme = (value: unknown): value is Theme => THEMES.some((theme) => theme === value);

const saved = localStorage.getItem(STORAGE_KEY);
const theme = createStore<Theme>(isTheme(saved) ? saved : "system");

const apply = () => {
  const dark = theme.get() === "system" ? systemDark.matches : theme.get() === "dark";
  document.documentElement.classList.toggle("dark", dark);
};

apply();
systemDark.addEventListener("change", apply);

export const useTheme = () => useStore(theme);

/** Tells the app the saved theme, so the window buttons match the page. Call once at start. */
export const syncWindowTheme = () => window.desktop.setTheme(theme.get());

export const setTheme = (next: Theme) => {
  localStorage.setItem(STORAGE_KEY, next);
  theme.set(next);
  apply();
  void syncWindowTheme();
};
