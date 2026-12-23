import { z } from "zod";
import { jobSchema } from "@/features/service/schema";
import { flag, list, number, text } from "@/lib/service-schema";

export const foundSchema = z.object({
  title: text,
  bots: list(z.string()),
  /** Bots the owner of the channel must still make admins. */
  waiting: list(z.string()),
});

export const infoSchema = z.object({
  available: flag,
  signedIn: flag,
  found: foundSchema.nullish(),
});

export const setupJobSchema = jobSchema.extend({ found: foundSchema.nullish() });

export const setupStatusSchema = z.object({
  /** The answers are not saved yet, so there is nothing to show about the installation. */
  waiting: flag,
  stage: text,
  percent: number,
  detail: text,
  ready: flag,
  error: text,
  log: list(z.string()),
});

export const folderSchema = z.object({ free: number, low: flag, exists: flag });

/** The channel and the bots the automatic setup found or made. */
export type Found = z.infer<typeof foundSchema>;
export type SetupInfo = z.infer<typeof infoSchema>;
export type SetupStatus = z.infer<typeof setupStatusSchema>;
