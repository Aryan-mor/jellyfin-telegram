import type { ReactNode } from "react";

/**
 * A screen without the top bar. An empty title bar moves the window, and only the part below it
 * scrolls, so the window buttons never cover the content.
 */
export const WindowFrame = ({ children }: { children: ReactNode }) => (
  <div className="flex h-svh flex-col">
    <div className="title-bar h-(--title-bar-height) shrink-0" />
    <div className="min-h-0 flex-1 overflow-y-auto">{children}</div>
  </div>
);
