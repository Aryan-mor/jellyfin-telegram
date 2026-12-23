import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ConfirmHost } from "@/components/confirm";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { UsersPage } from "./users-page";

const ADMIN = { id: "a", name: "admin", admin: true, devices: 1 };
const SARA = { id: "s", name: "Sara", admin: false, devices: 0 };
const READ_INFO = "GET /panel/kino-info";
const READ_USERS = "GET /panel/users";
const ADD_USER = "POST /panel/users";
const DELETE_SARA = "DELETE /panel/users/s";
const FIND = "POST /panel/quick-connect/find";
const APPROVE = "POST /panel/quick-connect/approve";
const DEVICE = { name: "Living room TV", app: "Streamyfin" };

const show = (answers: Parameters<typeof fakeService>[0] = {}, standalone = true) => {
  const info = standalone ? { standalone, library: {}, requests: {}, cache: {} } : { standalone };
  const service = fakeService({
    [READ_INFO]: () => ({ body: info }),
    [READ_USERS]: () => ({ body: { items: [ADMIN, SARA] } }),
    ...answers,
  });
  renderWithQueries(
    <>
      <UsersPage />
      <ConfirmHost />
    </>,
  );
  const changes = () => service.asked.filter(({ method }) => method !== "GET");
  return { changes };
};

beforeEach(() => {
  // A checkbox in a form measures itself, which jsdom cannot do.
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe = vi.fn();
      unobserve = vi.fn();
      disconnect = vi.fn();
    },
  );
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("signs a device in only after showing which one it is", async () => {
  const { changes } = show({
    [FIND]: () => ({ body: DEVICE }),
    [APPROVE]: () => ({ body: DEVICE }),
  });

  await userEvent.type(await screen.findByLabelText("Quick Connect code"), "123 456");
  await userEvent.click(screen.getByRole("button", { name: "Find the device" }));
  expect(await screen.findByText(/Living room TV · Streamyfin/)).toBeDefined();
  expect(changes().map(({ path }) => path)).toEqual(["/panel/quick-connect/find"]);

  await userEvent.click(screen.getByRole("button", { name: "Sign this device in" }));
  await vi.waitFor(() => {
    expect(changes().at(-1)).toMatchObject({
      path: "/panel/quick-connect/approve",
      body: { code: "123456", ["user_id"]: "a" },
    });
  });
});

it("forgets the device when the code changes", async () => {
  show({ [FIND]: () => ({ body: DEVICE }) });
  const code = await screen.findByLabelText("Quick Connect code");
  await userEvent.type(code, "123456{Enter}");
  expect(await screen.findByText(/Living room TV/)).toBeDefined();

  await userEvent.type(code, "{Backspace}");
  expect(screen.queryByText(/Living room TV/)).toBeNull();
});

it("adds a user with a long enough password", async () => {
  const { changes } = show({ [ADD_USER]: () => ({ body: { id: "n" } }) });
  const add = await screen.findByRole("button", { name: "Add user" });
  await userEvent.type(screen.getByLabelText("User name"), "Reza");
  const password = screen.getByLabelText(/New password/, { selector: "input" });
  await userEvent.type(password, "abc");
  expect(add).toHaveProperty("disabled", true);
  await userEvent.type(password, "d");
  await userEvent.click(add);

  await vi.waitFor(() => {
    expect(changes()).toMatchObject([
      { path: "/panel/users", body: { name: "Reza", password: "abcd", admin: false } },
    ]);
  });
});

it("keeps the last administrator and asks before it deletes another user", async () => {
  const { changes } = show({ [DELETE_SARA]: () => ({ body: { ok: true } }) });
  const admin = await screen.findByRole("row", { name: /^admin/ });
  expect(within(admin).getByRole("switch")).toHaveProperty("disabled", true);
  expect(within(admin).getByRole("button", { name: "Delete admin" })).toHaveProperty(
    "disabled",
    true,
  );

  await userEvent.click(screen.getByRole("button", { name: "Delete Sara" }));
  expect(changes()).toEqual([]);
  await userEvent.click(await screen.findByRole("button", { name: "Delete" }));
  await vi.waitFor(() => {
    expect(changes()).toMatchObject([{ method: "DELETE", path: "/panel/users/s" }]);
  });
});

it("says why there are no users with another media server", async () => {
  show({}, false);
  expect(await screen.findByText(/set up with another media server/)).toBeDefined();
  expect(screen.queryByRole("button", { name: "Add user" })).toBeNull();
});
