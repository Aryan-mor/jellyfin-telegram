const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null && !Array.isArray(value);

const mapKeys = (value: unknown, rename: (key: string) => string): unknown => {
  if (Array.isArray(value)) {
    return value.map((item) => mapKeys(item, rename));
  }
  if (!isRecord(value)) {
    return value;
  }
  return Object.fromEntries(
    Object.entries(value).map(([key, item]) => [rename(key), mapKeys(item, rename)]),
  );
};

/** Renames the keys of a service answer: `channel_id` becomes `channelId`. */
export const camelKeys = (value: unknown) =>
  mapKeys(value, (key) =>
    key.replace(/_([a-z0-9])/g, (_match, next: string) => next.toUpperCase()),
  );

/** Renames the keys of a request: `channelId` becomes `channel_id`. */
export const snakeKeys = (value: unknown) =>
  mapKeys(value, (key) => key.replace(/[A-Z]/g, (letter) => `_${letter.toLowerCase()}`));
