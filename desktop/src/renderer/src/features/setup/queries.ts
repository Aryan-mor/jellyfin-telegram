import { useQuery } from "@tanstack/react-query";
import { z } from "zod";
import { ask, read } from "@/lib/service";
import { text } from "@/lib/service-schema";
import { folderSchema, infoSchema, setupJobSchema, setupStatusSchema } from "./schema";

const SECOND = 1000;

/** How far the installation is, or that the questions are not answered yet. */
export const useSetupStatus = () =>
  useQuery({
    queryKey: ["service", "setup", "status"],
    queryFn: () => read("/setup/status", setupStatusSchema),
    refetchInterval: SECOND,
  });

/** What the automatic setup already has, for a window that was closed halfway. */
export const useSetupInfo = () =>
  useQuery({
    queryKey: ["service", "setup", "info"],
    queryFn: () => read("/setup/auto/info", infoSchema),
    staleTime: Number.POSITIVE_INFINITY,
  });

/** The making of the channel and the bots. */
export const useSetupJob = () =>
  useQuery({
    queryKey: ["service", "setup", "job"],
    queryFn: () => read("/setup/auto/job", setupJobSchema),
    refetchInterval: SECOND,
  });

/** Where the service keeps its files when nothing else is chosen. */
export const useDefaultFolder = () =>
  useQuery({
    queryKey: ["service", "setup", "folder"],
    queryFn: () => read("/setup/folder", z.object({ default: text })),
    staleTime: Number.POSITIVE_INFINITY,
  }).data?.default ?? "";

/** Asks the service whether it can use a folder, and how much space there is. */
export const useFolderCheck = (path: string) =>
  useQuery({
    queryKey: ["service", "setup", "folder", path],
    queryFn: () => ask("/setup/folder", { path }, folderSchema),
    enabled: path !== "",
    retry: false,
  });
