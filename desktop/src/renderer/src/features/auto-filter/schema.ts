import { z } from "zod";
import { flag, list } from "@/lib/service-schema";

const NO_RULE = { include: [], exclude: [] };

const ruleSchema = z
  .object({ include: list(z.string()), exclude: list(z.string()) })
  .nullish()
  .transform((rule) => rule ?? NO_RULE);

const optionsSchema = list(z.object({ id: z.string(), name: z.string() }));

export const PARTS = ["genres", "countries", "languages", "networks"] as const;

/** What the service answers after a save. */
export const savedFilterSchema = z.object({
  filter: z.object({
    allowAdult: flag,
    genres: ruleSchema,
    countries: ruleSchema,
    languages: ruleSchema,
    networks: ruleSchema,
  }),
  configured: flag,
});

export const autoFilterSchema = savedFilterSchema.extend({
  defaultGenres: list(z.string()),
  options: z.object({
    genres: optionsSchema,
    genresSource: z.string().nullish(),
    countries: optionsSchema,
    languages: optionsSchema,
    networks: optionsSchema,
  }),
});

export type AutoFilter = z.infer<typeof autoFilterSchema>;
type FilterRules = AutoFilter["filter"];
export type FilterRule = FilterRules["genres"];
