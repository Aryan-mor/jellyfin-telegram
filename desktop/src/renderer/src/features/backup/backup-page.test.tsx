import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { BackupPage } from "./backup-page";

const READ_BACKUP = "GET /panel/backup";
const TURN = "POST /panel/backup";

const show = (answers: Parameters<typeof fakeService>[0]) => {
  const service = fakeService(answers);
  renderWithQueries(<BackupPage />);
  return () => service.asked.filter(({ method }) => method === "POST");
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("turns the backup on without asking for a key", async () => {
  let on = false;
  const changes = show({
    [READ_BACKUP]: () => ({ body: { on } }),
    [TURN]: () => {
      on = true;
      return { body: { ok: true } };
    },
  });
  expect(await screen.findByText("No backup yet.")).toBeDefined();
  expect(screen.queryByRole("button", { name: "Back up now" })).toBeNull();

  await userEvent.click(screen.getByRole("switch"));

  expect(await screen.findByRole("button", { name: "Back up now" })).toBeDefined();
  expect(changes()).toMatchObject([{ path: "/panel/backup", body: { on: true } }]);
});
