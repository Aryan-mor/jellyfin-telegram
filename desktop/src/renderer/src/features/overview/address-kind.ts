/** Where an address can be reached from. */
export type AddressKind = "tailscale" | "global" | "local" | "this-pc";

const ipv4 = (host: string): number[] | undefined => {
  const parts = host.split(".");
  if (parts.length !== 4) {
    return undefined;
  }
  const nums = parts.map((p) => (/^\d{1,3}$/.test(p) ? Number(p) : Number.NaN));
  return nums.every((n) => n >= 0 && n <= 255) ? nums : undefined;
};

const hostOf = (raw: string): string => {
  try {
    return new URL(raw).hostname.replace(/^\[|\]$/g, "").toLowerCase();
  } catch {
    return "";
  }
};

/** Tells a loopback, a home network (LAN), a Tailscale and a public address apart. */
export const addressKind = (raw: string): AddressKind => {
  const host = hostOf(raw);
  if (host === "localhost" || host === "::1" || host.endsWith(".localhost")) {
    return "this-pc";
  }
  const ip = ipv4(host);
  if (ip !== undefined) {
    const [a = 0, b = 0] = ip;
    if (a === 127) {
      return "this-pc";
    }
    if (
      a === 10 ||
      (a === 172 && b >= 16 && b <= 31) ||
      (a === 192 && b === 168) ||
      (a === 169 && b === 254)
    ) {
      return "local";
    }
    if (a === 100 && b >= 64 && b <= 127) {
      return "tailscale";
    }
    return "global";
  }
  if (host.includes(":")) {
    if (/^(fe[89ab]|f[cd])/.test(host)) {
      return "local";
    }
    if (host.startsWith("fd7a:115c:a1e0")) {
      return "tailscale";
    }
    return "global";
  }
  if (host.endsWith(".ts.net")) {
    return "tailscale";
  }
  if (
    host === "" ||
    host.endsWith(".local") ||
    host.endsWith(".lan") ||
    host.endsWith(".home.arpa") ||
    !host.includes(".")
  ) {
    return "local";
  }
  return "global";
};

const ORDER: Record<AddressKind, number> = { tailscale: 0, global: 1, local: 2, "this-pc": 3 };

/** Puts the addresses that work from anywhere first and this computer's last. */
export const sortAddresses = (urls: string[]): string[] =>
  [...new Set(urls.filter((u) => u !== ""))].sort(
    (x, y) => ORDER[addressKind(x)] - ORDER[addressKind(y)],
  );
