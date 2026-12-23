const daysAgo = (days) => new Date(Date.now() - days * 86_400_000).toISOString();

let users = [
  { id: "u1", name: "admin", admin: true, devices: 2, last_seen: daysAgo(0) },
  { id: "u2", name: "Sara", admin: false, devices: 1, last_seen: daysAgo(3) },
  { id: "u3", name: "Guest", admin: false, devices: 0 },
];
let nextId = 4;

const USER_PATH = /^\/panel\/users\/([^/]+)$/;
const WAITING_DEVICE = { name: "Living room TV", app: "Streamyfin" };

const changeUser = (id, { admin }) => {
  users = users.map((user) =>
    user.id === id ? { ...user, admin: admin ?? user.admin, devices: 0 } : user,
  );
  return { ok: true };
};

export const reads = {
  "/panel/users": () => ({ items: users }),
};

export const changes = {
  "/panel/users": ({ name, admin }) => {
    const id = `u${nextId}`;
    nextId += 1;
    users = [...users, { id, name, admin, devices: 0 }];
    return { id };
  },
  "/panel/quick-connect/find": () => WAITING_DEVICE,
  "/panel/quick-connect/approve": () => WAITING_DEVICE,
};

/** The change of one user, or undefined for another path. */
export const changeFor = (pathname) => {
  const id = USER_PATH.exec(pathname)?.[1];
  return id && ((body) => changeUser(id, body));
};

/** Deletes the user a path names. It returns undefined for another path. */
export const removeUser = (pathname) => {
  const id = USER_PATH.exec(pathname)?.[1];
  if (!id) {
    return undefined;
  }
  users = users.filter((user) => user.id !== id);
  return { ok: true };
};
