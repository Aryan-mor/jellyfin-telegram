import type { ServiceRequest, ServiceResponse } from "@shared/desktop-api";

// A restart leaves dead connections behind. A read that hangs on one must give up, so the next can
// open a new one. A write may take minutes, for example when a bot is created.
const READ_TIMEOUT_MS = 8000;

const parse = (text: string): unknown => {
  try {
    return JSON.parse(text);
  } catch {
    return { error: text.trim() };
  }
};

/** Sends one request to a service. It never throws: a null status means there was no answer. */
export const send = async (
  address: string,
  code: string | null,
  { method, path, body }: ServiceRequest,
): Promise<ServiceResponse> => {
  const url = new URL(path, address);
  if (code !== null) {
    url.searchParams.set("code", code);
  }
  try {
    const response = await fetch(url, {
      method,
      headers: { "Content-Type": "application/json", "X-Jellyfin-Telegram": "desktop" },
      redirect: "error",
      ...(method === "GET"
        ? { signal: AbortSignal.timeout(READ_TIMEOUT_MS) }
        : { body: JSON.stringify(body ?? {}) }),
    });
    return { status: response.status, body: parse(await response.text()) };
  } catch {
    return { status: null, body: null };
  }
};
