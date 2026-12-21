import { z } from "zod";
import { flag, list, number, text } from "@/lib/service-schema";

const rulesSchema = z.object({
  lookBackDays: number,
  everyMinutes: number,
  minMinutes: number,
  minMb: number,
  maxGb: number,
  maxPerDay: number,
  pauseSeconds: number,
  skipWords: text,
  onlyWords: text,
  needTitle: flag,
});

const settingsSchema = rulesSchema.extend({ enabled: flag, autoAdd: flag });

const sourceSchema = z.object({
  id: z.number(),
  title: text,
  username: text,
  channelId: number,
  enabled: flag,
  strict: flag,
  noForwards: flag,
  inProgress: flag,
  lastScan: number,
  copied: number,
  error: text,
  lookBackDays: z.number().nullish(),
});

const recentSchema = z.object({
  name: text,
  url: text,
  sourceId: z.number().nullish(),
  size: number,
  updated: number,
  state: text,
  error: text,
  detail: text,
});

export const sourcesSchema = z.object({
  settings: settingsSchema.nullish(),
  running: flag,
  today: number,
  note: text,
  lastPass: number,
  accounts: z.object({ healthy: number }).nullish(),
  sources: list(sourceSchema),
  recent: list(recentSchema),
  news: z
    .object({
      settings: settingsSchema.nullish(),
      running: flag,
      note: text,
      channels: list(sourceSchema),
      recent: list(recentSchema),
    })
    .nullish(),
});

export const discoverSchema = z.object({
  page: number,
  pages: number,
  items: list(z.object({ ref: z.string(), score: number, members: number, title: text })),
});

export type SourcesKind = "files" | "news";
export type Sources = z.infer<typeof sourcesSchema>;
export type SourceSettings = z.infer<typeof settingsSchema>;
export type SourceRules = z.infer<typeof rulesSchema>;
export type Source = z.infer<typeof sourceSchema>;
export type RecentFile = z.infer<typeof recentSchema>;
