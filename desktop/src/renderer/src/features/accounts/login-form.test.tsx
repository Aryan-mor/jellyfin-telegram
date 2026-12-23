import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { fakeService, renderWithQueries } from "@/testing/fake-service";
import { LoginForm } from "./login-form";

const PATH = "/panel/accounts/login";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const type = async (label: string, value: string, button: string) => {
  await userEvent.type(await screen.findByLabelText(label), value);
  await userEvent.click(screen.getByRole("button", { name: button }));
};

it("goes from the phone number to the code and the password", async () => {
  const steps = [
    { step: "code", note: "Look in the app." },
    { step: "password" },
    { step: "done" },
  ];
  const service = fakeService({ [`POST ${PATH}`]: () => ({ body: steps.shift() }) });
  const onDone = vi.fn();
  renderWithQueries(<LoginForm path={PATH} onDone={onDone} />);

  await type("Your Telegram phone number", "+15550001", "Send code");
  expect(await screen.findByText("Look in the app.")).toBeDefined();
  await type("Enter the code", "12345", "Confirm code");
  await type("Two-step verification", "secret", "Sign in");

  expect(onDone).toHaveBeenCalledOnce();
  expect(service.sentTo(PATH)).toEqual([
    { phone: "+15550001" },
    { code: "12345" },
    { password: "secret" },
  ]);
});

it("stays on the step and shows why Telegram refused", async () => {
  fakeService({ [`POST ${PATH}`]: () => ({ status: 400, body: { error: "wrong number" } }) });
  const onDone = vi.fn();
  renderWithQueries(<LoginForm path={PATH} onDone={onDone} />);

  await type("Your Telegram phone number", "+1", "Send code");

  expect((await screen.findByRole("alert")).textContent).toBe("wrong number");
  expect(screen.getByLabelText("Your Telegram phone number")).toBeDefined();
  expect(onDone).not.toHaveBeenCalled();
});
