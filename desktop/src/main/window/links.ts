import { shell } from "electron";

/** Opens a web address in the browser. Any other kind of address could start a program. */
export const openLink = async (raw: string) => {
  const url = URL.parse(raw);
  if (url?.protocol !== "https:" && url?.protocol !== "http:") {
    throw new Error("Only web addresses can be opened.");
  }
  await shell.openExternal(url.toString());
};
