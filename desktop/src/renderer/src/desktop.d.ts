import type { DesktopApi } from "@shared/desktop-api";

declare global {
  interface Window {
    /** What the preload script lets this page use. */
    desktop: DesktopApi;
  }
}
