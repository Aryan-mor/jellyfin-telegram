import { net, protocol } from "electron";
import path from "node:path";
import { pathToFileURL } from "node:url";

/** The packaged window is served from here, because file:// pages can read every file. */
export const APP_ORIGIN = "app://desktop";

// Posters of films and series come from TMDB. Nothing else is loaded from outside.
const CONTENT_POLICY = [
  "default-src 'none'",
  "script-src 'self'",
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data: https://image.tmdb.org",
  "font-src 'self'",
  "connect-src 'self'",
  "base-uri 'none'",
  "form-action 'none'",
].join("; ");

/** Must run before the app is ready. */
export const registerAppScheme = () => {
  protocol.registerSchemesAsPrivileged([
    { scheme: "app", privileges: { standard: true, secure: true, supportFetchAPI: true } },
  ]);
};

/** The file for an address, or null when it points outside the folder. */
export const fileFor = (folder: string, pathname: string) => {
  const wanted = path.join(folder, pathname === "/" ? "index.html" : decodeURIComponent(pathname));
  const relative = path.relative(folder, wanted);
  return relative.startsWith("..") || path.isAbsolute(relative) ? null : wanted;
};

/** Serves the built window files. */
export const serveApp = (folder: string) => {
  protocol.handle("app", async (request) => {
    const file = fileFor(folder, new URL(request.url).pathname);
    if (file === null) {
      return new Response("Not found", { status: 404 });
    }
    const response = await net.fetch(pathToFileURL(file).toString());
    const headers = new Headers(response.headers);
    headers.set("Content-Security-Policy", CONTENT_POLICY);
    return new Response(response.body, { status: response.status, headers });
  });
};
