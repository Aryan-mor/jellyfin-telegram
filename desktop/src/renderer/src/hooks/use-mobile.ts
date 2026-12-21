import { useSyncExternalStore } from "react";

const NARROW = "(max-width: 767px)";

const subscribe = (listener: () => void) => {
  const query = window.matchMedia(NARROW);
  query.addEventListener("change", listener);
  return () => {
    query.removeEventListener("change", listener);
  };
};

/** True while the window is too narrow for the sidebar. */
export const useIsMobile = () =>
  useSyncExternalStore(subscribe, () => window.matchMedia(NARROW).matches);
