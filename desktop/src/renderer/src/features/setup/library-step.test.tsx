import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { renderWithQueries } from "@/testing/fake-service";
import { firstAnswers } from "./answers";
import { LibraryStep } from "./library-step";

afterEach(cleanup);

const show = (waiting: string[]) => {
  const onNext = vi.fn();
  renderWithQueries(
    <LibraryStep
      answers={firstAnswers()}
      found={{ title: "Films", bots: ["a_bot"], waiting }}
      onChange={vi.fn()}
      onNext={onNext}
    />,
  );
  return onNext;
};

const goOn = () => userEvent.click(screen.getByRole("button", { name: "Continue" }));

it("goes on when all bots are admins", async () => {
  const onNext = show([]);
  await goOn();
  expect(onNext).toHaveBeenCalledOnce();
});

it("waits until the owner added the bots", async () => {
  const onNext = show(["a_bot"]);
  await goOn();
  expect(onNext).not.toHaveBeenCalled();

  await userEvent.click(screen.getByRole("switch", { name: "The owner added these bots" }));
  await goOn();
  expect(onNext).toHaveBeenCalledOnce();
});
