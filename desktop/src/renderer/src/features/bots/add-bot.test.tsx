import { cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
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
