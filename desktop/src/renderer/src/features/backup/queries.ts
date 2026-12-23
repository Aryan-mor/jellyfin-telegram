import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { z } from "zod";
import { read } from "@/lib/service";
import { flag, number, text } from "@/lib/service-schema";

const backupSchema = z.object({
  on: flag,
  lastAt: text,
  size: number,
  copies: number,
  error: text,
});

export type Backup = z.infer<typeof backupSchema>;

const BACKUP_KEY = ["service", "backup"];

export const useBackup = () =>
  useQuery({ queryKey: BACKUP_KEY, queryFn: () => read("/panel/backup", backupSchema) });

export const useRefreshBackup = () => {
  const client = useQueryClient();
  return useCallback(() => client.invalidateQueries({ queryKey: BACKUP_KEY }), [client]);
};
