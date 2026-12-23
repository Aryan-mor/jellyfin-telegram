import { useQuery } from "@tanstack/react-query";
import { z } from "zod";
import { read } from "@/lib/service";
import { flag, list, number, text } from "@/lib/service-schema";

const builtInSchema = z.object({
  standalone: z.literal(true),
  localUrl: text,
  lanUrls: list(z.string()),
  adminUsername: text,
  adminPassword: text,
  credentialsFile: text,
  tmdbConfigured: flag,
  library: z.object({ movies: number, shows: number, episodes: number }),
  requests: z.object({ pending: number, searching: number, available: number, failed: number }),
  cache: z.object({ usedBytes: number, limitBytes: number }),
});

/** A service that was set up with another media server has no queue and no numbers of its own. */
const kinoInfoSchema = z.discriminatedUnion("standalone", [
  builtInSchema,
  z.object({ standalone: z.literal(false) }),
]);

export type KinoInfo = z.infer<typeof kinoInfoSchema>;
export type BuiltInInfo = z.infer<typeof builtInSchema>;

export const KINO_INFO_KEY = ["service", "kino-info"];

/** The addresses, the library and the request numbers of the built-in server. */
export const useKinoInfo = () =>
  useQuery({
    queryKey: KINO_INFO_KEY,
    queryFn: () => read("/panel/kino-info", kinoInfoSchema),
    refetchInterval: 15_000,
  });
