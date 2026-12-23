import { z } from "zod";

// The service is written in Go. It leaves out empty values and sends null for an empty list, so
// these helpers turn both into plain values once, and no screen has to check for them.

export const list = <T extends z.ZodType>(item: T) =>
  z
    .array(item)
    .nullish()
    .transform((items) => items ?? []);

export const text = z
  .string()
  .nullish()
  .transform((value) => value ?? "");

export const number = z
  .number()
  .nullish()
  .transform((value) => value ?? 0);

export const flag = z
  .boolean()
  .nullish()
  .transform((value) => value ?? false);
