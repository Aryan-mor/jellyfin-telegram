import type { UpdateState } from "@shared/desktop-api";
import { useEffect, useState } from "react";

const idle: UpdateState = { status: "unsupported", supported: false };

/** The desktop app's own update, kept in sync with the main process. */
export const useDesktopUpdate = () => {
  const [state, setState] = useState<UpdateState>(idle);
  useEffect(() => {
    void window.desktop.getUpdateState().then(setState);
    return window.desktop.onUpdateState(setState);
  }, []);
  return state;
};
