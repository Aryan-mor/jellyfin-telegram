import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ConfirmHost } from "@/components/confirm";
import { fakeResizeObserver, fakeService, renderWithQueries } from "@/testing/fake-service";
import { CachePage } from "./cache-page";

const READ = "GET /panel/cache";
const CLEAR = "POST /panel/cache/clear";
const CACHE = {
  usedBytes: 3_000_000_000,
  limitBytes: 4_294_967_296,
  expireDays: 14,
  titles: [{ id: "show:Dark", kind: "show", name: "Dark", bytes: 1_000_000_000, lastUsed: 1 }],
};

beforeEach(fakeResizeObserver);

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("deletes one title only after a yes", async () => {
  const service = fakeService({
    [READ]: () => ({ body: CACHE }),
    [CLEAR]: () => ({ body: { freedBytes: 1_000_000_000 } }),
  });
  renderWithQueries(
    <>
      <CachePage />
      <ConfirmHost />
    </>,
  );

  await screen.findByText("Dark");
  // The last one belongs to the title, after those of the four types.
  const button = screen.getAllByRole("button", { name: "Delete" }).at(4);
  if (!button) {
    throw new Error("The title has no delete button.");
  }
  await userEvent.click(button);
  expect(service.sentTo("/panel/cache/clear")).toEqual([]);

  await userEvent.click(await screen.findByRole("button", { name: "Delete" }));
  expect(service.sentTo("/panel/cache/clear")).toEqual([{ id: "show:Dark" }]);
});
