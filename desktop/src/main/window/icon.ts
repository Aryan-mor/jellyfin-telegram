import { app } from "electron";
import devIcon from "../../../build/icon-dev.png?asset";
import prodIcon from "../../../build/icon.png?asset";

/** Packaged builds keep the coral icon. Unpackaged dev and mock use green so the two are easy to tell apart. */
export const appIcon = () => (app.isPackaged ? prodIcon : devIcon);
