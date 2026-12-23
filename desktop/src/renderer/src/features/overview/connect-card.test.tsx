import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import type { BuiltInInfo } from "@/features/service/kino-info";
import { ConnectCard } from "./connect-card";

const INFO: BuiltInInfo = {
  standalone: true,
  localUrl: "http://localhost:8099",
  lanUrls: ["http://192.168.1.4:8099", "http://100.122.54.9:8099"],
  adminUsername: "admin",
  adminPassword: "s3cret-pass",
  credentialsFile: "/data/kino-credentials.json",
  tmdbConfigured: true,
  library: { movies: 0, shows: 0, episodes: 0 },
  requests: { pending: 0, searching: 0, available: 0, failed: 0 },
  cache: { usedBytes: 0, limitBytes: 0 },
};

const show = (info: BuiltInInfo) => {
  render(
    <MemoryRouter>
      <ConnectCard info={info} />
    </MemoryRouter>,
  );
};

afterEach(cleanup);

it("shows the addresses, the login and how to connect each player", () => {
  show(INFO);
  for (const value of [INFO.localUrl, ...INFO.lanUrls, "admin", INFO.credentialsFile]) {
    expect(screen.getByText(value)).toBeDefined();
  }
  for (const name of ["Fladder", "Swiftfin", "Findroid", "Infuse"]) {
    expect(screen.getByRole("heading", { name })).toBeDefined();
  }
  expect(screen.getByText(/same Kino address works twice/)).toBeDefined();
});

it("says that the password file is gone", () => {
  show({ ...INFO, credentialsFile: "", adminPassword: "" });
  expect(screen.getByText(/Use the password you noted/)).toBeDefined();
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
