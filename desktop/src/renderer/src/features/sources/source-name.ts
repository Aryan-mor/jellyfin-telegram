import { handle } from "@/lib/format";
import type { Source } from "./schema";

/** The best name there is for a channel. Empty when only its number is known. */
export const sourceName = ({ title, username }: Source) => {
  if (title.trim() !== "") {
    return title;
  }
  return username === "" ? "" : handle(username);
};
