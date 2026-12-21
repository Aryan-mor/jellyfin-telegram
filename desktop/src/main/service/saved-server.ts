import { remoteServerSchema, type RemoteServer } from "@shared/connection";
import { app, safeStorage } from "electron";
import fs from "node:fs/promises";
import path from "node:path";

const file = () => path.join(app.getPath("userData"), "server.bin");

/** The service on another computer that this app was told to use, or null for this computer. */
export const loadServer = async (): Promise<RemoteServer | null> => {
  try {
    const { result } = await safeStorage.decryptStringAsync(await fs.readFile(file()));
    return remoteServerSchema.parse(JSON.parse(result));
  } catch {
    return null;
  }
};

/** Keeps the address and code. The code opens every setting, so it is stored encrypted. */
export const saveServer = async (server: RemoteServer) => {
  if (!(await safeStorage.isAsyncEncryptionAvailable())) {
    return;
  }
  await fs.writeFile(file(), await safeStorage.encryptStringAsync(JSON.stringify(server)), {
    mode: 0o600,
  });
};

export const forgetServer = () => fs.rm(file(), { force: true });
