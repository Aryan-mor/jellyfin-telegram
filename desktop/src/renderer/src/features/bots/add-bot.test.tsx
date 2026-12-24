import { cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { ConfirmHost } from "@/components/confirm";
import { snakeKeys } from "@/lib/key-case";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { AddBot } from "./add-bot";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const JOB = "GET /panel/jobs";
const ADD = "POST /panel/bots";

const job = (text: string, error = "") => ({
  kind: "add-bot",
  running: false,
  progress: [{ text, state: error === "" ? "ok" : "bad" }],
  error,
});

const submitToken = async () => {
  renderWithQueries(<AddBot />);
  const field = screen.getByLabelText<HTMLInputElement>("Bot token");
  await userEvent.type(field, "111:sample");
  await userEvent.click(screen.getByRole("button", { name: "Add" }));
  return field;
};

const addToken = async (answer: ReturnType<typeof job>) => {
  const service = fakeService({ [JOB]: () => ({ body: answer }) });
  return { service, field: await submitToken() };
};

it("shows what was done and clears the token once the bot is saved", async () => {
  const { service, field } = await addToken(job("@new_bot is an admin of Films"));

  expect(await screen.findByText("@new_bot is an admin of Films")).toBeDefined();
  await waitFor(() => {
    expect(field.value).toBe("");
  });
  expect(service.sentTo("/panel/bots")).toEqual([{ add: "111:sample" }]);
});

it("says why the bot was refused and keeps the token", async () => {
  const { field } = await addToken(job("Connecting", "Telegram does not accept this token"));

  expect(await screen.findByText("Telegram does not accept this token")).toBeDefined();
  expect(field.value).toBe("111:sample");
});

it("shows the running step and keeps the token until the job ends", async () => {
  let phase: "idle" | "running" | "done" = "idle";
  fakeService({
    [ADD]: () => {
      phase = "running";
      return { body: { ok: true } };
    },
    [JOB]: () => {
      if (phase === "done") {
        return { body: job("Token saved") };
      }
      return { body: phase === "idle" ? {} : { ...job("Connecting the bot"), running: true } };
    },
  });
  const field = await submitToken();

  expect(await screen.findByText("Connecting the bot")).toBeDefined();
  expect(field.value).toBe("111:sample");

  phase = "done";
  await waitFor(
    () => {
      expect(field.value).toBe("");
    },
    { timeout: 3000 },
  );
});

const refused = { ...job("Connecting", "@sample_bot: is not an admin of the channel") };

const addNonAdmin = async () => {
  let sends = 0;
  const service = fakeService({
    [ADD]: () => {
      sends += 1;
      return { body: { ok: true } };
    },
    [JOB]: () => ({
      body:
        sends < 2
          ? { ...refused, result: snakeKeys({ needsAdmin: "@sample_bot" }) }
          : job("Token saved"),
    }),
  });
  renderWithQueries(
    <>
      <AddBot />
      <ConfirmHost />
    </>,
  );
  const field = screen.getByLabelText<HTMLInputElement>("Bot token");
  await userEvent.type(field, "111:sample");
  await userEvent.click(screen.getByRole("button", { name: "Add" }));
  await screen.findByText("Add the bot to the channel?");
  return { service, field };
};

it("makes the bot an admin and adds it once the person agrees", async () => {
  const { service, field } = await addNonAdmin();

  await userEvent.click(screen.getByRole("button", { name: "Make admin and add" }));

  await waitFor(() => {
    expect(field.value).toBe("");
  });
  expect(service.sentTo("/panel/bots")).toEqual([
    { add: "111:sample" },
    snakeKeys({ add: "111:sample", makeAdmin: true }),
  ]);
});

it("changes nothing when the person declines", async () => {
  const { service, field } = await addNonAdmin();

  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));

  expect(await screen.findByText("@sample_bot: is not an admin of the channel")).toBeDefined();
  expect(field.value).toBe("111:sample");
  expect(service.sentTo("/panel/bots")).toEqual([{ add: "111:sample" }]);
});
