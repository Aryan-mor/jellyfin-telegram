import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Outlet, Route, Routes } from "react-router";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ConfirmHost } from "@/components/confirm";
import { snakeKeys } from "@/lib/key-case";
import { fakeResizeObserver, fakeService, renderWithQueries } from "@/testing/fake-service";
import { ShareAccess } from "./share-access";
import { SwitchAccount } from "./switch-account";

const INVITE = "POST /panel/share/invite";
const MEMBERS = "POST /panel/share/members";
const ADMIT = "POST /panel/share/admit";
const BOTS = "POST /panel/share/bots";
const SWITCH = "POST /panel/share/switch";
const OWN_BOTS = "POST /panel/share/own-bots";
const LOGIN = "POST /panel/share/login";
const JOB = "GET /panel/jobs";
const SWITCH_LABEL = "Switch to this account";

beforeEach(fakeResizeObserver);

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

it("switches with the bots a person picks, and asks for a restart at the end", async () => {
  const service = fakeService({
    [OWN_BOTS]: () => ({
      body: {
        bots: [
          snakeKeys({ username: "here_bot", name: "", inChannel: true }),
          snakeKeys({ username: "spare_bot", name: "Spare", inChannel: false }),
        ],
      },
    }),
    [SWITCH]: () => ({ body: { ok: true } }),
    [JOB]: () => ({ body: { running: false, progress: [{ text: "Bot made", state: "ok" }] } }),
  });
  showSwitch([account(1, "owner", false), account(2, "friend", true)]);

  const buttons = screen.getAllByRole("button", { name: SWITCH_LABEL });
  expect(buttons.map((button) => button.hasAttribute("disabled"))).toEqual([true, false]);
  for (const button of buttons) {
    await userEvent.click(button);
  }
  const dialog = within(await screen.findByRole("dialog"));
  expect(await dialog.findByText("New bots to make: 5")).toBeDefined();
  await userEvent.click(dialog.getByRole("checkbox", { name: /spare_bot/ }));
  expect(dialog.getByText("New bots to make: 4")).toBeDefined();
  await userEvent.click(dialog.getByRole("button", { name: SWITCH_LABEL }));

  expect(await dialog.findByText(/The new bots are ready/)).toBeDefined();
  expect(service.sentTo("/panel/share/switch")).toEqual([
    snakeKeys({ userId: 2, bots: 6, reuse: ["spare_bot"] }),
  ]);
});

it("goes on with the bots right after the sign-in", async () => {
  fakeService({
    [LOGIN]: () => ({ body: snakeKeys({ step: "done", userId: 2 }) }),
    [OWN_BOTS]: () => ({ status: 400, body: { error: "@BotFather did not answer" } }),
  });
  showSwitch([account(1, "owner", true), account(2, "friend", true)]);

  await userEvent.click(screen.getByRole("button", { name: "Sign in the other account" }));
  await userEvent.type(await screen.findByLabelText("Your Telegram phone number"), "+100{Enter}");

  expect(await screen.findByText("Switch to @friend")).toBeDefined();
  expect(await screen.findByText(/could not be listed/)).toBeDefined();
  const dialog = within(screen.getByRole("dialog"));
  expect(dialog.getByRole("button", { name: SWITCH_LABEL }).hasAttribute("disabled")).toBe(false);
});

it("shows why a switch failed and lets a person try again", async () => {
  fakeService({
    [OWN_BOTS]: () => ({ body: { bots: [] } }),
    [SWITCH]: () => ({ body: { ok: true } }),
    [JOB]: () => ({ body: { running: false, progress: [], error: "The owner is missing" } }),
  });
  showSwitch([account(2, "friend", true)]);

  await userEvent.click(screen.getByRole("button", { name: SWITCH_LABEL }));
  const dialog = within(await screen.findByRole("dialog"));
  const go = await dialog.findByRole("button", { name: SWITCH_LABEL });
  await vi.waitFor(() => {
    expect(go.hasAttribute("disabled")).toBe(false);
  });
  await userEvent.click(go);

  expect(await dialog.findByText("The owner is missing")).toBeDefined();
  await userEvent.click(dialog.getByRole("button", { name: "Try again" }));
  expect(await dialog.findByRole("button", { name: SWITCH_LABEL })).toBeDefined();
});

it("does not move to the owner who comes back to help", async () => {
  fakeService({ [LOGIN]: () => ({ body: snakeKeys({ step: "done", userId: 1, owner: true }) }) });
  showSwitch([account(1, "owner", true), account(2, "friend", true)]);

  await userEvent.click(screen.getByRole("button", { name: "Sign in the other account" }));
  await userEvent.type(await screen.findByLabelText("Your Telegram phone number"), "+100{Enter}");

  await vi.waitFor(() => {
    expect(screen.queryByRole("dialog")).toBeNull();
  });
  expect(screen.queryByText("Switch to @owner")).toBeNull();
  expect(screen.getAllByRole("button", { name: SWITCH_LABEL })).toHaveLength(2);
});
