import { z } from "zod";
import type { Connection, RemoteServer } from "./connection";

/** The only messages that may pass between the window and the main process. */
export const Channel = {
  Connection: "connection",
  Request: "request",
  UseRemote: "use-remote",
  UseLocal: "use-local",
  StartService: "start-service",
  InstallService: "install-service",
  CopyCode: "copy-code",
  PickFolder: "pick-folder",
  OpenLink: "open-link",
  OpenOnService: "open-on-service",
  Info: "info",
} as const;

/** The window may only ask the service for its settings API. */
export const serviceRequestSchema = z.object({
  method: z.enum(["GET", "POST", "DELETE"]),
  path: z.string().regex(/^\/(panel|setup)\/[a-z0-9_/-]+(\?[^#]*)?$/),
  body: z.unknown().optional(),
});

export type ServiceRequest = z.infer<typeof serviceRequestSchema>;

/** A null status means the service did not answer. */
export interface ServiceResponse {
  status: number | null;
  body: unknown;
}

export interface AppInfo {
  version: string;
  isLinux: boolean;
}

export interface DesktopApi {
  connection: () => Promise<Connection>;
  request: (request: ServiceRequest) => Promise<ServiceResponse>;
  useRemote: (server: RemoteServer) => Promise<Connection>;
  useLocal: () => Promise<Connection>;
  startService: () => Promise<void>;
  installService: () => Promise<void>;
  copyCode: () => Promise<void>;
  /** The chosen folder, or null when the person closed the dialog. */
  pickFolder: () => Promise<string | null>;
  openLink: (url: string) => Promise<void>;
  /** Opens a page of the service, such as the web player, in the browser. */
  openOnService: (path: string) => Promise<void>;
  info: () => Promise<AppInfo>;
}
