import de from "@/locales/de.json";
import fa from "@/locales/fa.json";
import tr from "@/locales/tr.json";
import { createStore, useStore } from "./store";

export const UI_LANGUAGES = [
  { code: "en", native: "English", dir: "ltr" },
  { code: "fa", native: "فارسی", dir: "rtl" },
  { code: "de", native: "Deutsch", dir: "ltr" },
  { code: "tr", native: "Türkçe", dir: "ltr" },
] as const;

export type UiLanguage = (typeof UI_LANGUAGES)[number]["code"];

type Catalog = Partial<Record<string, string>>;

// The English text is the key, so English needs no catalog.
const CATALOGS: Record<UiLanguage, Catalog> = { en: {}, fa, de, tr };
const STORAGE_KEY = "ui-language";

export const isUiLanguage = (code: unknown): code is UiLanguage =>
  UI_LANGUAGES.some((language) => language.code === code);

const firstLanguage = (): UiLanguage => {
  const saved = localStorage.getItem(STORAGE_KEY);
  if (isUiLanguage(saved)) {
    return saved;
  }
  const system = navigator.language.slice(0, 2).toLowerCase();
  return isUiLanguage(system) ? system : "en";
};

const language = createStore(firstLanguage());

export const directionOf = (code: UiLanguage) =>
  UI_LANGUAGES.find((item) => item.code === code)?.dir ?? "ltr";

const applyToDocument = (code: UiLanguage) => {
  document.documentElement.lang = code;
  document.documentElement.dir = directionOf(code);
};

applyToDocument(language.get());

export const uiLanguage = language.get;

export const useUiLanguage = () => useStore(language);

/** True once a language was chosen on this computer, not only guessed from the system. */
export const hasChosenLanguage = () => localStorage.getItem(STORAGE_KEY) !== null;

export const setUiLanguage = (code: UiLanguage) => {
  localStorage.setItem(STORAGE_KEY, code);
  applyToDocument(code);
  language.set(code);
};

// Unicode marks that let a text choose its own direction.
const START = "\u2068";
const END = "\u2069";

/** For display only: keeps a name, number or size in its own order inside a right-to-left text. */
export const isolated = (text: string) =>
  text !== "" && directionOf(language.get()) === "rtl" ? `${START}${text}${END}` : text;

/** Translates an English text and fills in its `{{name}}` parts. */
export const t = (message: string, values: Record<string, string | number> = {}) =>
  Object.entries(values).reduce(
    (text, [name, value]) => text.replaceAll(`{{${name}}}`, String(value)),
    CATALOGS[language.get()][message] ?? message,
  );
