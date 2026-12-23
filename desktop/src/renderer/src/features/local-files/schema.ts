import { z } from "zod";
import { flag, list, number, text } from "@/lib/service-schema";

const fileSchema = z.object({
  id: z.number(),
  name: z.string(),
  kind: text,
  title: text,
  year: number,
  season: number,
  number,
  rel: text,
  size: number,
  status: text,
  state: text,
  note: text,
  progress: number,
  total: number,
});

const groupSchema = z.object({ title: z.string(), year: number, files: list(fileSchema) });

const totalSchema = z
  .object({ count: number, bytes: number })
  .nullish()
  .transform((total) => total ?? { count: 0, bytes: 0 });

const NO_TOTALS = {
  local: { count: 0, bytes: 0 },
  busy: { count: 0, bytes: 0 },
  synced: { count: 0, bytes: 0 },
  problem: { count: 0, bytes: 0 },
};

export const localFilesSchema = z.object({
  problem: text,
  scanning: flag,
  scanned: number,
  folders: list(z.object({ path: z.string(), files: number, bytes: number, error: text })),
  totals: z
    .object({
      local: totalSchema,
      busy: totalSchema,
      synced: totalSchema,
      problem: totalSchema,
    })
    .nullish()
    .transform((totals) => totals ?? NO_TOTALS),
  categories: list(z.object({ id: z.string(), label: z.string(), groups: list(groupSchema) })),
});

/** What an upload or a delete did. */
export const localResultSchema = z.object({
  done: number,
  bytes: number,
  skipped: number,
  errors: list(z.string()),
});

export type LocalFiles = z.infer<typeof localFilesSchema>;
export type LocalCategory = LocalFiles["categories"][number];
export type LocalGroup = LocalCategory["groups"][number];
export type LocalFile = LocalGroup["files"][number];
export type LocalResult = z.infer<typeof localResultSchema>;
