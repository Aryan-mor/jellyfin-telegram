let backup = { on: true, size: 0 };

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
    };
    return { ok: true };
  },
};
