import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import type { BuiltInInfo } from "@/features/service/kino-info";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { ConnectCard } from "./connect-card";

const INFO: BuiltInInfo = {
  standalone: true,
  localUrl: "http://localhost:8099",
  lanUrls: ["http://192.168.1.4:8099", "http://100.122.54.9:8099"],
  adminId: "a1",
  adminUsername: "admin",
  adminPassword: "s3cret-pass",
  tmdbConfigured: true,
  library: { movies: 0, shows: 0, episodes: 0 },
  requests: { pending: 0, searching: 0, available: 0, failed: 0 },
  cache: { usedBytes: 0, limitBytes: 0 },
};

const show = (info: BuiltInInfo) => {
  const service = fakeService({});
  renderWithQueries(
    <MemoryRouter>
      <ConnectCard info={info} />
    </MemoryRouter>,
  );
  return service;
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("shows the addresses, the login and how to connect each player", () => {
  show(INFO);
  for (const value of [INFO.localUrl, ...INFO.lanUrls, "admin"]) {
    expect(screen.getByText(value)).toBeDefined();
  }
  for (const name of ["Fladder", "Swiftfin", "Findroid", "Infuse"]) {
    expect(screen.getByRole("heading", { name })).toBeDefined();
  }
  expect(screen.getByText(/same Kino address works twice/)).toBeDefined();
});

it("says that the password file is gone", () => {
  show({ ...INFO, adminPassword: "" });
  expect(screen.getByText(/Use the password you noted/)).toBeDefined();
});

it.each(["s3cret-pass", ""])("changes the password when %j is shown", async (adminPassword) => {
  const { sentTo } = show({ ...INFO, adminPassword });
  fireEvent.click(screen.getByRole("button", { name: "Change password" }));
  const dialog = within(await screen.findByRole("dialog"));
  fireEvent.change(dialog.getByLabelText("New password"), { target: { value: "a new one" } });
  fireEvent.click(dialog.getByRole("button", { name: "Change password" }));
  await waitFor(() => {
    expect(sentTo("/panel/users/a1")).toEqual([{ password: "a new one" }]);
  });
});

it("marks each address as global, local or this PC", () => {
  show(INFO);
  expect(screen.getByText("Global · Tailscale").getAttribute("data-kind")).toBe("tailscale");
  expect(screen.getByText("Local").getAttribute("data-kind")).toBe("local");
  expect(screen.getByText("This PC").getAttribute("data-kind")).toBe("this-pc");
});

it("hides the password until asked, and copies it while hidden", async () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", { value: { writeText }, configurable: true });
  show(INFO);
  expect(screen.queryByText("s3cret-pass")).toBeNull();
  expect(screen.getByTestId("password-value").textContent).toBe("••••••••");
  fireEvent.click(screen.getByRole("button", { name: "Copy password" }));
  expect(writeText).toHaveBeenCalledWith("s3cret-pass");
  expect(await screen.findByText("Copied")).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Show password" }));
  expect(screen.getByText("s3cret-pass")).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Hide password" }));
  expect(screen.queryByText("s3cret-pass")).toBeNull();
});
