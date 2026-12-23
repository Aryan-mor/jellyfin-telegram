import type { Connection } from "@shared/connection";
import { useQuery, useQueryClient } from "@tanstack/react-query";

const KEY = ["connection"];

// While something is wrong or the setup runs, the next answer should be seen soon.
const SOON_MS = 3000;
const STEADY_MS = 15_000;

/** Which service this app talks to, and in what state it is. */
export const useConnection = () =>
  useQuery({
    queryKey: KEY,
    queryFn: () => window.desktop.connection(),
    refetchInterval: ({ state }) => (state.data?.kind === "running" ? STEADY_MS : SOON_MS),
  });

/** Shows a new connection without waiting for the next check. */
export const useSetConnection = () => {
  const client = useQueryClient();
  return async (connection: Connection) => {
    // Answers of the previous service must not show up under the new one.
    client.removeQueries({ predicate: ({ queryKey }) => queryKey[0] !== KEY[0] });
    client.setQueryData(KEY, connection);
    await client.invalidateQueries({ queryKey: KEY });
  };
};

export const useAppInfo = () =>
  useQuery({
    queryKey: ["app-info"],
    queryFn: () => window.desktop.info(),
    staleTime: Number.POSITIVE_INFINITY,
  });
