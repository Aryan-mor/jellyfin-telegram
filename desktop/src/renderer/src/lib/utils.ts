import { clsx, type ClassValue } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

// The key edge is a shadow, so it takes the place of any other shadow of a component.
const twMerge = extendTailwindMerge({
  extend: { classGroups: { shadow: ["softkey", "softkey-primary"] } },
});

/** Joins class names. A later Tailwind class replaces an earlier one of the same kind. */
export const cn = (...inputs: ClassValue[]) => twMerge(clsx(inputs));
