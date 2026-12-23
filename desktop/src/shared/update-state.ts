/** Nightly builds follow the nightly channel; everything else follows latest. */
export const updateChannel = (version: string) =>
  version.includes("-nightly") ? "nightly" : "latest";

/** Desktop auto-update status reported by the main process. */
export type UpdateStatus =
  | "idle"
  | "checking"
  | "available"
  | "progress"
  | "downloaded"
  | "not-available"
  | "error"
  | "unsupported";

export interface UpdateState {
  status: UpdateStatus;
  version?: string;
  percent?: number;
  error?: string;
  /** True when this build can download and install an update by itself. */
  supported: boolean;
}
