import ts from "typescript";
import { describe, expect, it } from "vitest";
import de from "@/locales/de.json";
import fa from "@/locales/fa.json";
import tr from "@/locales/tr.json";
import { setUiLanguage, t } from "./i18n";

const SOURCES = import.meta.glob<string>("../**/*.{ts,tsx}", {
  query: "?raw",
  import: "default",
  eager: true,
});

/** The texts given to `t` in one file, and the calls whose text is not written out. */
const textsIn = ([file, code]: [string, string]) => {
  const tree = ts.createSourceFile(file, code, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
  const texts: string[] = [];
  const unclear: string[] = [];
  const visit = (node: ts.Node) => {
    if (ts.isCallExpression(node) && node.expression.getText() === "t") {
      const [text] = node.arguments;
      if (text && ts.isStringLiteralLike(text)) {
        texts.push(text.text);
      } else {
        unclear.push(`${file}: ${node.getText()}`);
      }
    }
    ts.forEachChild(node, visit);
  };
  visit(tree);
  return { texts, unclear };
};

const files = Object.entries(SOURCES)
  .filter(([file]) => !file.includes(".test."))
  .map(textsIn);
const used = [...new Set(files.flatMap(({ texts }) => texts))].toSorted();

/** The parts a translation must keep: filled-in values, bot commands and Telegram names. */
const fixedParts = (text: string) =>
  (text.match(/\{\{\w+\}\}|(?<![\w/])\/[a-z]{3,}|@[A-Za-z]\w+/g) ?? []).toSorted();

describe("translations", () => {
  it("can all be found, because every text is written out", () => {
    expect(files.flatMap(({ unclear }) => unclear)).toEqual([]);
  });

  it.each(Object.entries({ de, fa, tr }))("%s has every text and no old one", (_code, catalog) => {
    expect(Object.keys(catalog).toSorted()).toEqual(used);
  });

  it.each(Object.entries({ de, fa, tr }))("%s keeps the parts to fill in", (_code, catalog) => {
    const broken = Object.entries(catalog).filter(
      ([text, translated]) => fixedParts(text).join() !== fixedParts(translated).join(),
    );
    expect(broken).toEqual([]);
  });

  it("fills in the parts and sets the direction", () => {
    expect(t("{{n}} min ago", { n: 5 })).toBe("5 min ago");
    setUiLanguage("fa");
    expect(document.documentElement.dir).toBe("rtl");
    expect(t("Remove")).toBe(fa.Remove);
    setUiLanguage("en");
  });
});
