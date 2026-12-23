export const RELEASES = "https://github.com/Aryan-mor/kino/releases";

const FROM_SOURCE = "0.0.0";

const UNRELEASED = ["0.0.0", "dev", ""];

/** True for a build from source, which no release can be compared with. */
export const isUnreleased = (version: string) => UNRELEASED.includes(version);

const isNightly = (version: string) => version.includes("-nightly.");

interface ParsedVersion {
  core: number[];
  /** The nightly number, or null for a stable release. */
  nightly: number | null;
}

const parseVersion = (version: string): ParsedVersion | null => {
  const [core, nightly, ...rest] = version.trim().replace(/^v/, "").split("-nightly.");
  if (core === undefined || rest.length > 0 || core.includes("-")) {
    return null;
  }
  const numbers = core.split(".").map((piece) => Number(piece));
  if (numbers.some((n) => !Number.isInteger(n))) {
    return null;
  }
  if (nightly === undefined) {
    return { core: numbers, nightly: null };
  }
  const count = Number(nightly);
  return Number.isInteger(count) && count >= 1 ? { core: numbers, nightly: count } : null;
};

const compareNumbers = (a: number[], b: number[]) => {
  const n = Math.max(a.length, b.length);
  for (let i = 0; i < n; i += 1) {
    const diff = (a[i] ?? 0) - (b[i] ?? 0);
    if (diff !== 0) {
      return diff;
    }
  }
  return 0;
};

/** True when a is a later version than b. A stable release outranks its nightlies. */
export const newerVersion = (a: string, b: string) => {
  const pa = parseVersion(a);
  const pb = parseVersion(b);
  if (pa === null || pb === null) {
    return false;
  }
  const core = compareNumbers(pa.core, pb.core);
  if (core !== 0) {
    return core > 0;
  }
  if (pa.nightly === pb.nightly) {
    return false;
  }
  if (pa.nightly === null) {
    return true;
  }
  return pb.nightly !== null && pa.nightly > pb.nightly;
};

/** True when both versions are real releases and the app is ahead of the service. */
export const appNewerThanService = (appVersion: string, serviceVersion: string) =>
  !isUnreleased(appVersion) &&
  !isUnreleased(serviceVersion) &&
  newerVersion(appVersion, serviceVersion);

/** Keeps a nightly app from installing a stable service. */
export const channelSetting = (version: string) =>
  isNightly(version) ? { JFTG_CHANNEL: "nightly" } : {};

/** The install script of the app's own release. The newest stable one can be older than the app. */
export const installScript = (name: "install.ps1" | "install.sh", version: string) =>
  version === FROM_SOURCE
    ? `${RELEASES}/latest/download/${name}`
    : `${RELEASES}/download/v${version}/${name}`;

/** What a person on Linux types to install the service without a second copy of the app. */
export const linuxInstallCommand = (version: string) => {
  const settings = Object.entries({ JFTG_NO_APP: "1", ...channelSetting(version) });
  const prefix = settings.map(([key, value]) => `${key}=${value}`).join(" ");
  return `curl -fsSL ${installScript("install.sh", version)} | ${prefix} sh`;
};
