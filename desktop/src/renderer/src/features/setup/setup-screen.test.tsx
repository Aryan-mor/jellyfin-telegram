import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it } from "vitest";
import { setUiLanguage } from "@/lib/i18n";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { SetupScreen } from "./setup-screen";

const READ_STATUS = "GET /setup/status";
const READ_INFO = "GET /setup/auto/info";

afterEach(() => {
  cleanup();
  setUiLanguage("en");
  localStorage.clear();
});

const show = () => {
  fakeService({
    [READ_STATUS]: () => ({ body: { waiting: true } }),
    [READ_INFO]: () => ({ body: { available: true } }),
  });
  renderWithQueries(<SetupScreen />);
};

it("asks for the language first, even when one is saved", async () => {
  setUiLanguage("de");
  show();
  expect(await screen.findByRole("button", { name: /Deutsch/ })).toBeTruthy();
});

it("changes a wrongly chosen language from any step, without saving it to the panel", async () => {
  show();
  await userEvent.click(await screen.findByRole("button", { name: /فارسی/ }));
  await userEvent.click(screen.getByRole("button", { name: "Change language" }));
  await userEvent.click(await screen.findByRole("menuitemradio", { name: "English" }));
  expect(await screen.findByRole("button", { name: "Continue" })).toBeTruthy();
});
