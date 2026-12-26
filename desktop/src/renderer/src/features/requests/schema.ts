import { z } from "zod";
import { flag, list, number, text } from "@/lib/service-schema";

export const REQUEST_STATUSES = [
  "waiting",
  "pending",
  "searching",
  "available",
  "failed",
  "declined",
] as const;

const status = z.enum(REQUEST_STATUSES);
const mediaType = z.enum(["movie", "tv"]);

const requestSchema = z.object({
  id: z.number(),
  mediaType,
  tmdbId: z.number(),
  title: text,
  year: number,
  posterPath: text,
  seasons: list(z.number()),
  status,
  statusMessage: text,
  requestedBy: text,
  createdAt: z.string(),
});

export const requestsSchema = z.object({
  items: list(requestSchema),
  approvalRequired: flag,
});

const discoveredSchema = z.object({
  mediaType,
  tmdbId: z.number(),
  title: text,
  year: number,
  overview: text,
  posterPath: text,
  inLibrary: flag,
  /** A show that lacks episodes. */
  partial: flag,
  requestStatus: status.optional(),
});

export const discoverSchema = z.object({
  items: list(discoveredSchema),
  page: number,
  pages: number,
});

export type RequestStatus = z.infer<typeof status>;
export type MediaType = z.infer<typeof mediaType>;
export type MediaRequest = z.infer<typeof requestSchema>;
export type Discovered = z.infer<typeof discoveredSchema>;
