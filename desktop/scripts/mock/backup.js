let backup = { on: false, size: 0, copies: 0 };

export const reads = { "/panel/backup": () => backup };

export const changes = {
  "/panel/backup": ({ on }) => {
    backup = { ...backup, on };
    return { ok: true };
  },
  "/panel/backup/now": () => {
    backup = {
      ...backup,
      last_at: new Date().toISOString(),
      size: 184_320,
      copies: Math.min(3, backup.copies + 1),
    };
    return { ok: true };
  },
  "/panel/backup/restore": () => ({ ok: true, restart: true }),
};
