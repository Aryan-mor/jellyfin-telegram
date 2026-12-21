import type { DesktopApi } from "@shared/desktop-api";
import { Channel } from "@shared/desktop-api";
import { contextBridge, ipcRenderer } from "electron";

const api: DesktopApi = {
  connection: () => ipcRenderer.invoke(Channel.Connection),
  request: (request) => ipcRenderer.invoke(Channel.Request, request),
  useRemote: (server) => ipcRenderer.invoke(Channel.UseRemote, server),
  useLocal: () => ipcRenderer.invoke(Channel.UseLocal),
  startService: () => ipcRenderer.invoke(Channel.StartService),
  installService: () => ipcRenderer.invoke(Channel.InstallService),
  copyCode: () => ipcRenderer.invoke(Channel.CopyCode),
  pickFolder: () => ipcRenderer.invoke(Channel.PickFolder),
  openLink: (url) => ipcRenderer.invoke(Channel.OpenLink, url),
  openOnService: (path) => ipcRenderer.invoke(Channel.OpenOnService, path),
  info: () => ipcRenderer.invoke(Channel.Info),
};

contextBridge.exposeInMainWorld("desktop", api);
