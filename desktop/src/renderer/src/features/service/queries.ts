import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { read, ServiceOfflineError } from "@/lib/service";
import { jobSchema, serviceStateSchema, updateSchema } from "./schema";

export const STATE_KEY = ["service", "state"];
const HALF_HOUR_MS = 30 * 60 * 1000;

const readState = () => read("/panel/state", serviceStateSchema);

/** The state of the service, or undefined until the first answer. */
export const useServiceState = () =>
  useQuery({
    queryKey: STATE_KEY,
    queryFn: readState,
    refetchInterval: ({ state }) =>
      state.error instanceof ServiceOfflineError || state.data?.starting === true ? 1000 : 8000,
  });

/** Reads the state again after a change. */
export const useRefreshState = () => {
  const client = useQueryClient();
  return useCallback(() => client.invalidateQueries({ queryKey: STATE_KEY }), [client]);
};

/** The latest longer job. It is read often only while one runs. */
export const useJob = () =>
  useQuery({
    queryKey: ["service", "job"],
    queryFn: () => read("/panel/jobs", jobSchema),
    refetchInterval: ({ state }) => (state.data?.running === true ? 1000 : 4000),
  });

export const useUpdate = () =>
  useQuery({
    queryKey: ["service", "update"],
    queryFn: () => read("/panel/update", updateSchema),
    // The service can be on this computer, so it is asked without an internet connection too.
    networkMode: "always",
    refetchOnReconnect: true,
    refetchInterval: HALF_HOUR_MS,
  });

type Return = "back" | "gone" | "never-left";

/**
 * Waits for a service that was told to restart. One that is still up after a few seconds never went
 * away, which happens when an update was refused.
 */
export const waitForReturn = async (): Promise<Return> => {
  let left = false;
  for (let second = 0; second < 90; second += 1) {
    await new Promise((resolve) => {
      setTimeout(resolve, 1000);
    });
    const { status } = await window.desktop.request({ method: "GET", path: "/panel/state" });
    if (status !== 200) {
      left = true;
    } else if (left) {
      return "back";
    } else if (second >= 9) {
      return "never-left";
    }
  }
  return "gone";
};
