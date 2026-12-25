import { useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { z } from "zod";
import { confirm } from "@/components/confirm";
import { KINO_INFO_KEY } from "@/features/service/kino-info";
import { useAction } from "@/hooks/use-action";
import { fileSize } from "@/lib/format";
import { t } from "@/lib/i18n";
import { ask, read, write } from "@/lib/service";
import { number } from "@/lib/service-schema";
import { cacheSchema } from "./schema";

const CACHE_KEY = ["service", "cache"];

const freedSchema = z.object({ freedBytes: number });

export type ClearWhat = { id: string } | { kind: string } | { all: true };

export const useCache = () =>
  useQuery({ queryKey: CACHE_KEY, queryFn: () => read("/panel/cache", cacheSchema) });

export const useCacheActions = () => {
  const client = useQueryClient();
  const { busy, start } = useAction<"clear" | "save">();

  const reload = () =>
    Promise.all([
      client.invalidateQueries({ queryKey: CACHE_KEY }),
      client.invalidateQueries({ queryKey: KINO_INFO_KEY }),
    ]);

  const clear = async (what: ClearWhat, name: string, bytes: number) => {
    const agreed = await confirm({
      title: t("Delete from the cache?"),
      text: t(
        "This deletes {{what}} ({{size}}) from the cache. The videos stay in Telegram and are downloaded again when you watch them.",
        { what: name, size: fileSize(bytes) },
      ),
      button: t("Delete"),
      danger: true,
    });
    if (agreed) {
      const { freedBytes } = await ask("/panel/cache/clear", what, freedSchema);
      toast(t("Freed {{size}}", { size: fileSize(freedBytes) }));
      await reload();
    }
  };

  const save = async (maxGb: number, expireDays: number) => {
    await write("/panel/cache/settings", { maxGb, expireDays });
    toast(t("Saved"));
    await reload();
  };

  return {
    busy,
    clear: (what: ClearWhat, name: string, bytes: number) => {
      start("clear", () => clear(what, name, bytes));
    },
    save: (maxGb: number, expireDays: number) => {
      start("save", () => save(maxGb, expireDays));
    },
  };
};

export type CacheActions = ReturnType<typeof useCacheActions>;
