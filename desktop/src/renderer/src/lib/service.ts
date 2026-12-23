import type { ServiceRequest } from "@shared/desktop-api";
import { z } from "zod";
import { t } from "./i18n";
import { camelKeys, snakeKeys } from "./key-case";
import { createStore } from "./store";

/** The service refused a request, and says why. */
export class ServiceError extends Error {
  override name = "ServiceError";
}

/** The service is down or still starting. */
export class ServiceOfflineError extends Error {
  override name = "ServiceOfflineError";
}

/** True after a change that the running service only uses after a restart. */
export const restartNeeded = createStore(false);

const refusalSchema = z.object({ error: z.string().min(1) });
const restartSchema = z.object({ restart: z.literal(true) });

const refusal = (body: unknown) =>
  refusalSchema.safeParse(body).data?.error ?? t("Something went wrong");

const send = async (method: ServiceRequest["method"], path: string, body?: unknown) => {
  const answer = await window.desktop.request({ method, path, body });
  // 502, 503 and 504 come from a service that is starting, or from a tunnel in front of it.
  if (answer.status === null || answer.status >= 502) {
    throw new ServiceOfflineError(t("The service does not answer."));
  }
  if (answer.status >= 400) {
    throw new ServiceError(refusal(answer.body));
  }
  if (restartSchema.safeParse(answer.body).success) {
    restartNeeded.set(true);
  }
  return camelKeys(answer.body);
};

/** Reads from the service. Keys are camelCase in the schema and in the result. */
export const read = async <T extends z.ZodType>(path: string, schema: T): Promise<z.output<T>> =>
  schema.parse(await send("GET", path));

/** Changes something on the service, when the answer matters. */
export const ask = async <T extends z.ZodType>(
  path: string,
  body: unknown,
  schema: T,
): Promise<z.output<T>> => schema.parse(await send("POST", path, snakeKeys(body)));

/** Changes something on the service, when only success matters. */
export const write = async (path: string, body: unknown = {}) => {
  await send("POST", path, snakeKeys(body));
};

/** Makes something new. The request queue takes camelCase keys, so they are sent as they are. */
export const create = async (path: string, body: unknown) => {
  await send("POST", path, body);
};

/** Deletes what is at this path. */
export const remove = async (path: string) => {
  await send("DELETE", path);
};
