import { useQuery } from "@tanstack/react-query";
import { read, write } from "@/lib/service";
import { sourcesSchema, type SourcesKind } from "./schema";

export const useSources = () =>
  useQuery({
    queryKey: ["service", "sources"],
    queryFn: () => read("/panel/sources", sourcesSchema),
    refetchInterval: 5000,
  });

type SourceAction = "add" | "lookback" | "pause" | "remove" | "settings";

/** The news channels have the same actions as the file channels, under another name. */
export const sourceActionPath = (kind: SourcesKind, action: SourceAction) =>
  `/panel/sources/${kind === "news" ? "news_" : ""}${action}`;

/** Turns the copying of one kind on or off. */
export const setSourcesOn = (kind: SourcesKind, enabled: boolean) =>
  write(kind === "news" ? "/panel/sources/news" : "/panel/sources/settings", { enabled });
