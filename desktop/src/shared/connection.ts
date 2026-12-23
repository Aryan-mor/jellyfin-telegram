import { z } from "zod";

/** What the app knows about the service it works with. */
export type Connection =
  | { kind: "running" | "setup"; address: string; local: boolean; version: string }
  /** The service is installed here but does not answer, or another computer cannot be reached. */
  | { kind: "offline"; address: string; local: boolean }
  /** The service is not installed on this computer. */
  | { kind: "missing" }
  /** The service on this computer is older than this app. */
  | { kind: "outdated"; address: string }
  /** The other computer does not accept the code. */
  | { kind: "denied"; address: string };

const HTTP = /^https?$/;

/** The address and code of a service on another computer, as a person types them. */
export const remoteServerSchema = z.object({
  address: z
    .string()
    .trim()
    .transform((value) => (value.includes("://") ? value : `http://${value}`))
    .pipe(z.url({ protocol: HTTP }))
    .transform((value) => new URL(value).origin),
  code: z
    .string()
    .trim()
    .regex(/^[0-9a-f]{32}$/i),
});

export type RemoteServer = z.infer<typeof remoteServerSchema>;
