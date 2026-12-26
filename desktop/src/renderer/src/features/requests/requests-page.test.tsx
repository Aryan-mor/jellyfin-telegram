import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { ConfirmHost } from "@/components/confirm";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { RequestsPage } from "./requests-page";

const READ_INFO = "GET /panel/kino-info";
const READ_REQUESTS = "GET /panel/requests";
const DELETE_SEVENTH = "DELETE /panel/requests/7";
const DISCOVER = "GET /panel/discover";
const APPROVE_SEVENTH = "POST /panel/requests/7/approve";
const SET_APPROVAL = "POST /panel/requests/approval";

const INFO = {
  standalone: true,
  tmdbConfigured: true,
  library: {},
  requests: {},
  cache: {},
};

const request = (id: number, title: string, status: string) => ({
  id,
  mediaType: "movie",
  tmdbId: id,
  title,
  year: 2020,
  seasons: [],
  status,
  createdAt: "2026-01-31T12:00:00Z",
});

const show = (answers: Parameters<typeof fakeService>[0], info: object = INFO) => {
  const service = fakeService({ [READ_INFO]: () => ({ body: info }), ...answers });
  renderWithQueries(
    <>
      <RequestsPage />
      <ConfirmHost />
    </>,
  );
  return service;
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("shows the requests of one status", async () => {
  const items = [request(1, "Waiting Film", "pending"), request(2, "Missing Film", "failed")];
  show({ [READ_REQUESTS]: () => ({ body: { items } }) });

  expect(await screen.findByText("Waiting Film")).toBeDefined();
  await userEvent.click(screen.getByRole("tab", { name: /Failed/ }));

  expect(screen.queryByText("Waiting Film")).toBeNull();
  const row = screen.getByRole("row", { name: /Missing Film/ });
  expect(within(row).getByText("Failed")).toBeDefined();
});

it("approves a request that waits, and turns approval on", async () => {
  const items = [request(7, "Waiting Film", "waiting")];
  const service = show({
    [READ_REQUESTS]: () => ({ body: { items, approvalRequired: false } }),
    [APPROVE_SEVENTH]: () => ({ body: { ok: true } }),
    [SET_APPROVAL]: () => ({ body: { ok: true } }),
  });

  await userEvent.click(
    await screen.findByRole("button", { name: "Approve the request for Waiting Film" }),
  );
  await userEvent.click(screen.getByRole("switch", { name: "Approve requests of other users" }));

  expect(service.asked.some(({ path }) => path === "/panel/requests/7/approve")).toBe(true);
  expect(service.sentTo("/panel/requests/approval")).toEqual([{ required: true }]);
});

it("deletes a request only after asking", async () => {
  let items = [request(7, "Waiting Film", "pending")];
  const service = show({
    [READ_REQUESTS]: () => ({ body: { items } }),
    [DELETE_SEVENTH]: () => {
      items = [];
      return { body: { ok: true } };
    },
  });
  const deletions = () => service.asked.filter(({ method }) => method === "DELETE");

  await userEvent.click(
    await screen.findByRole("button", { name: "Delete the request for Waiting Film" }),
  );
  expect(deletions()).toEqual([]);
  await userEvent.click(await screen.findByRole("button", { name: "Delete" }));

  expect(await screen.findByText(/No requests here/)).toBeDefined();
  expect(deletions()).toHaveLength(1);
});

it("searches for a title and requests it with the keys the service reads", async () => {
  const found = { mediaType: "tv", tmdbId: 5, title: "New Show", year: 2024, posterPath: "/p.jpg" };
  const owned = { mediaType: "movie", tmdbId: 6, title: "Owned Film", inLibrary: true };
  const service = show({
    [READ_REQUESTS]: () => ({ body: { items: [] } }),
    [DISCOVER]: () => ({ body: { items: [found, owned], page: 1, pages: 1 } }),
  });

  await userEvent.type(await screen.findByLabelText("Search for a film or series"), "new & #1");
  await userEvent.click(await screen.findByRole("button", { name: "Request New Show" }));

  expect(service.sentTo("/panel/requests")).toEqual([found]);
  expect(screen.queryByRole("button", { name: "Request Owned Film" })).toBeNull();
  const searches = service.asked.filter(({ path }) => path.startsWith("/panel/discover"));
  expect(searches[0]?.path).toBe("/panel/discover?query=new+%26+%231&type=all&page=1");
});

it("says what is missing without a TMDB key", async () => {
  show({ [READ_REQUESTS]: () => ({ body: { items: [] } }) }, { ...INFO, tmdbConfigured: false });
  expect(await screen.findByText(/TMDB_API_KEY/)).toBeDefined();
  expect(screen.queryByLabelText("Search for a film or series")).toBeNull();
});

it("asks for no requests from a service with another media server", async () => {
  const service = show({}, { standalone: false });
  expect(await screen.findByText(/another media server/)).toBeDefined();
  expect(service.asked.some(({ path }) => path === "/panel/requests")).toBe(false);
});
