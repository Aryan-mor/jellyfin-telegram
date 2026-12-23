import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { KINO_INFO_KEY } from "@/features/service/kino-info";
import { STATE_KEY } from "@/features/service/queries";
import { read } from "@/lib/service";
import { usersSchema } from "./schema";

const USERS_KEY = ["service", "users"];

/** Everyone who can sign in to the built-in media server. */
export const useUsers = () =>
  useQuery({ queryKey: USERS_KEY, queryFn: () => read("/panel/users", usersSchema) });

/** Reads the users again after a change, and the first login that other screens show. */
export const useRefreshUsers = () => {
  const client = useQueryClient();
  return useCallback(
    () =>
      Promise.all(
        [USERS_KEY, KINO_INFO_KEY, STATE_KEY].map((queryKey) =>
          client.invalidateQueries({ queryKey }),
        ),
      ),
    [client],
  );
};
