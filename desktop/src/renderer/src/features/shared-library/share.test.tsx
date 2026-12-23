import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Outlet, Route, Routes } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { ConfirmHost } from "@/components/confirm";
import { snakeKeys } from "@/lib/key-case";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { ShareAccess } from "./share-access";
import { SwitchAccount } from "./switch-account";

const INVITE = "POST /panel/share/invite";
const MEMBERS = "POST /panel/share/members";
const ADMIT = "POST /panel/share/admit";
const BOTS = "POST /panel/share/bots";
const SWITCH = "POST /panel/share/switch";
const JOB = "GET /panel/jobs";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("invites a person and gives access after they joined", async () => {
  let partner = false;
  const service = fakeService({
    [INVITE]: () => ({
      body: { link: "https://t.me/+abc", channel: "https://t.me/c/12345/1" },
    }),
    [MEMBERS]: () => ({
      body: { members: [{ userId: 7, name: "Sam", username: "sam_sample", partner }] },
    }),
    [ADMIT]: () => {
      partner = true;
      return { body: { ok: true } };
    },
  });
  renderWithQueries(<ShareAccess />);

  await userEvent.click(screen.getByRole("button", { name: "Make an invite link" }));
  expect(await screen.findByText("https://t.me/+abc")).toBeDefined();
  expect(screen.getByText("https://t.me/c/12345/1")).toBeDefined();

  await userEvent.click(screen.getByRole("button", { name: "Show who joined" }));
  await userEvent.click(await screen.findByRole("button", { name: "Give access" }));

  expect(await screen.findByText("has access")).toBeDefined();
  expect(service.sentTo("/panel/share/admit")).toEqual([snakeKeys({ userId: 7 })]);
});

it("adds the bots of the other person", async () => {
  const service = fakeService({ [BOTS]: () => ({ body: { ok: true } }) });
  renderWithQueries(<ShareAccess />);

  const field = screen.getByLabelText("3. Add the bots their setup made");
  await userEvent.type(field, "@a_bot @b_bot{Enter}");

  await vi.waitFor(() => {
    expect(service.sentTo("/panel/share/bots")).toEqual([{ usernames: "@a_bot @b_bot" }]);
  });
});

const account = (userId: number, username: string, connected: boolean) => ({
  userId,
  username,
  connected,
  admin: connected,
  error: "",
});

const showSwitch = (telegram: ReturnType<typeof account>[]) => {
  renderWithQueries(
    <MemoryRouter>
      <Routes>
        <Route element={<Outlet context={{ telegram }} />}>
          <Route index element={<SwitchAccount />} />
        </Route>
      </Routes>
      <ConfirmHost />
    </MemoryRouter>,
  );
};

it("switches to an account that is ready, and asks for a restart at the end", async () => {
  const service = fakeService({
    [SWITCH]: () => ({ body: { ok: true } }),
    [JOB]: () => ({ body: { running: false, progress: [{ text: "Bot made", state: "ok" }] } }),
  });
  showSwitch([account(1, "owner", false), account(2, "friend", true)]);

  const buttons = screen.getAllByRole("button", { name: "Switch to this account" });
  expect(buttons.map((button) => button.hasAttribute("disabled"))).toEqual([true, false]);
  for (const button of buttons) {
    await userEvent.click(button);
  }
  expect(service.sentTo("/panel/share/switch")).toEqual([]);
  await userEvent.click(await screen.findByRole("button", { name: "Switch" }));

  expect(await screen.findByText(/The new bots are ready/)).toBeDefined();
  expect(service.sentTo("/panel/share/switch")).toEqual([snakeKeys({ userId: 2, bots: 6 })]);
});

it("offers no switch while one account is signed in", () => {
  fakeService({});
  showSwitch([account(1, "owner", true)]);
  expect(screen.getByRole("button", { name: "Sign in the other account" })).toBeDefined();
  expect(screen.queryByRole("button", { name: "Switch to this account" })).toBeNull();
});
