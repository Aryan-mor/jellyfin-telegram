import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { TelegramLink } from "./telegram-link";

afterEach(cleanup);

it("opens the chat in Telegram without clicking the row", () => {
  const openLink = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(window, "desktop", { value: { openLink }, configurable: true });
  const onRow = vi.fn();
  render(
    <div onClick={onRow}>
      <TelegramLink username="@kino_news" />
    </div>,
  );
  fireEvent.click(screen.getByRole("button", { name: "Open in Telegram" }));
  expect(openLink).toHaveBeenCalledWith("https://t.me/kino_news");
  expect(onRow).not.toHaveBeenCalled();
});

it("links a private channel by its number", () => {
  render(<TelegramLink channelId={1234567890} />);
  expect(screen.getByRole("button", { name: "Open in Telegram" }).getAttribute("data-url")).toBe(
    "https://t.me/c/1234567890/1",
  );
});

it("shows nothing without an address", () => {
  const { container } = render(<TelegramLink username="" id={0} />);
  expect(container.innerHTML).toBe("");
});
