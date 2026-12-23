import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { ConfirmHost } from "@/components/confirm";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { BackupPage } from "./backup-page";

const READ_INFO = "GET /panel/kino-info";
const READ_BACKUP = "GET /panel/backup";
const TURN = "POST /panel/backup";
const RESTORE = "POST /panel/backup/restore";
const INFO = { standalone: true, library: {}, requests: {}, cache: {} };

const show = (answers: Parameters<typeof fakeService>[0]) => {
  const service = fakeService({ [READ_INFO]: () => ({ body: INFO }), ...answers });
  renderWithQueries(
    <>
      <BackupPage />
      <ConfirmHost />
    </>,
  );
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

it("restores a file after asking", async () => {
  const changes = show({
    [READ_BACKUP]: () => ({ body: { on: false } }),
    [RESTORE]: () => ({ body: { ok: true } }),
  });
  const file = new File(["KINOBAK1"], "kino.kinobak");
  await userEvent.upload(await screen.findByLabelText("Backup file"), file);
  await userEvent.click(screen.getByRole("button", { name: "Restore" }));
  expect(changes()).toEqual([]);

  await userEvent.click(await screen.findByRole("button", { name: "Restore" }));
  await vi.waitFor(() => {
    expect(changes()).toMatchObject([
      { path: "/panel/backup/restore", body: { file: btoa("KINOBAK1") } },
    ]);
  });
});
