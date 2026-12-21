export const RELEASES = "https://github.com/Aryan-mor/jellyfin-telegram/releases";

const FROM_SOURCE = "0.0.0";

const isNightly = (version: string) => version.includes("-nightly.");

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
