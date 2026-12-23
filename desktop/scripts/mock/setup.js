import { reads as panelReads } from "./data.js";

const found = {
  channel_id: 1_000_000_001,
  title: "Sample library",
  bots: ["sample_one_bot", "sample_two_bot"],
};

const INSTALL_SECONDS = 6;

let savedAt = null;
let created = false;

const percent = () =>
  savedAt === null
    ? 0
    : Math.min(100, Math.round(((Date.now() - savedAt) / 1000 / INSTALL_SECONDS) * 100));

/** True until the made-up installation is over. */
export const isSettingUp = () => percent() < 100;

export const reads = {
  "/setup/status": () => ({
    waiting: savedAt === null,
    stage: "Installing",
    percent: percent(),
    detail: "Checking the channel",
    ready: !isSettingUp(),
    log: ["Telegram is connected", "Opening the library"],
  }),
  "/setup/auto/info": () => ({ available: true, signed_in: false }),
  "/setup/auto/job": () =>
    created
      ? { running: false, progress: [{ text: "The channel is ready", state: "ok" }], found }
      : { running: false, progress: [] },
  "/setup/folder": () => ({ default: String.raw`D:\Sample`, free: 9e10 }),
  "/setup/auto-filter": panelReads["/panel/auto-filter"],
};

export const changes = {
  "/setup/auto/resume": () => ({ signed_in: false }),
  "/setup/auto/login": ({ phone }) =>
    phone === undefined ? { step: "done" } : { step: "code", note: "The code is in the app." },
  "/setup/auto/existing": () => ({ ...found, bots: [] }),
  "/setup/auto/create": () => {
    created = true;
    return { ok: true };
  },
  "/setup/folder": () => ({ free: 9e10, exists: false }),
  "/setup/auto-filter": (filter) => ({ filter, configured: true }),
  "/setup/sources/discover": ({ page }) => ({
    page: page ?? 1,
    pages: 1,
    items: [{ ref: "@sample_films", score: 3, members: 1200, title: "Sample films" }],
  }),
  "/setup/save": () => {
    savedAt = Date.now();
    return { ok: true };
  },
};
