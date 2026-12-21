import { useQuery } from "@tanstack/react-query";
import { z } from "zod";
import { read } from "@/lib/service";
import { list, number, text } from "@/lib/service-schema";

const homeVideosSchema = z.object({
  channel: number,
  title: text,
  problem: text,
  folders: list(z.object({ path: z.string(), files: number, error: text })),
  files: list(z.object({ name: z.string(), status: text, note: text })),
});

export type HomeVideos = z.infer<typeof homeVideosSchema>;

export const useHomeVideos = () =>
  useQuery({
    queryKey: ["service", "home-videos"],
    queryFn: () => read("/panel/home", homeVideosSchema),
    refetchInterval: 8000,
  });
