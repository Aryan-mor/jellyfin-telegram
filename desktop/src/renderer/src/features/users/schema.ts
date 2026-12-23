import { z } from "zod";
import { flag, list, number, text } from "@/lib/service-schema";

const userSchema = z.object({
  id: z.string(),
  name: text,
  admin: flag,
  /** How many devices are signed in. */
  devices: number,
  lastSeen: text,
});

export const usersSchema = z.object({ items: list(userSchema) });

/** A TV or phone that shows a Quick Connect code. */
export const deviceSchema = z.object({ name: text, app: text });

export type User = z.infer<typeof userSchema>;
export type Device = z.infer<typeof deviceSchema>;
