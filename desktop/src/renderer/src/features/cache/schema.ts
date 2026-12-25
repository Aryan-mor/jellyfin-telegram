import { z } from "zod";
import { list, number, text } from "@/lib/service-schema";

const cacheTitleSchema = z.object({
  id: z.string(),
  kind: z.enum(["movie", "show", "home", "other"]),
  name: text,
  bytes: number,
  lastUsed: number,
});

export const cacheSchema = z.object({
  usedBytes: number,
  limitBytes: number,
  expireDays: number,
  titles: list(cacheTitleSchema),
});

export type Cache = z.infer<typeof cacheSchema>;
export type CacheTitle = z.infer<typeof cacheTitleSchema>;
export type CacheKind = CacheTitle["kind"];
