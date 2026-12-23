import type { UpdateState } from "@shared/update-state";
import { onlineManager } from "@tanstack/react-query";
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { UpdateCheck } from "./update-check";

const READ = "GET /panel/update";
const SAME = { current: "1.0.0", channel: "stable", latest: "1.0.0", available: false };
const NEWER = { ...SAME, latest: "1.0.1", available: true };
const UNREACHABLE = { current: "1.0.0", channel: "stable", available: false };
const FROM_SOURCE = { current: "dev", channel: "stable", available: false };

const UP_TO_DATE = "The service is up to date (version 1.0.0).";
const FAILED = /Could not check for a newer service/;

const show = (
  answer: Parameters<typeof fakeService>[0][string],
  app: UpdateState = { status: "unsupported", supported: false },
) => {
  fakeService(
    { [READ]: answer },
    {
      getUpdateState: () => Promise.resolve(app),
      checkForUpdates: () => Promise.resolve(app),
    },
  );
  renderWithQueries(<UpdateCheck />);
};

const press = () => userEvent.click(screen.getByRole("button", { name: "Check now" }));

afterEach(() => {
  onlineManager.setOnline(true);
  cleanup();
  vi.unstubAllGlobals();
});

it("says nothing before a person asks", () => {
  show(() => ({ body: SAME }));
  expect(screen.getByRole("status").textContent).toBe("");
});

it.each([
  ["an up-to-date service", SAME, UP_TO_DATE],
  ["a newer service", NEWER, "Version 1.0.1 of the service is out. This one is 1.0.0."],
  ["releases that cannot be reached", UNREACHABLE, FAILED],
  ["a service built from source", FROM_SOURCE, /built from source/],
])("reports %s", async (_name, body, text) => {
  show(() => ({ body }));
  await press();
  expect(await screen.findByText(text)).toBeDefined();
});

it("still answers when the computer is offline", async () => {
  onlineManager.setOnline(false);
  show(() => ({ body: UNREACHABLE }));
  await press();
  expect(await screen.findByText(FAILED)).toBeDefined();
});

it("does not repeat an old answer when the service stops answering", async () => {
  let online = true;
  show(() => (online ? { body: SAME } : { status: 503, body: {} }));
  await press();
  expect(await screen.findByText(UP_TO_DATE)).toBeDefined();

  online = false;
  await press();
  expect(await screen.findByText(FAILED)).toBeDefined();
  expect(screen.queryByText(UP_TO_DATE)).toBeNull();
});

it.each<[string, UpdateState, string | RegExp]>([
  [
    "an up-to-date app",
    { status: "not-available", supported: true },
    "This app is up to date (version 1.0.0).",
  ],
  [
    "a downloaded app update",
    { status: "downloaded", version: "1.0.1", supported: true },
    "Version 1.0.1 of this app is out.",
  ],
  [
    "a failed app check",
    { status: "error", error: "net::ERR_FAILED", supported: true },
    /Could not check for a newer version of this app/,
  ],
])("reports %s beside the service", async (_name, app, text) => {
  show(() => ({ body: SAME }), app);
  await press();
  expect(await screen.findByText(text)).toBeDefined();
  expect(screen.getByText(UP_TO_DATE)).toBeDefined();
});
