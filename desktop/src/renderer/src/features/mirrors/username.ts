/** The name without its @, as the service wants it. */
export const cleanUsername = (typed: string) => typed.trim().replace(/^@/, "");

/** Telegram's rule for the name of a public channel. An empty name asks for a random one. */
export const isUsernameAllowed = (username: string) =>
  username === "" ||
  (/^[A-Za-z][A-Za-z0-9_]{3,30}[A-Za-z0-9]$/.test(username) && !username.includes("__"));
