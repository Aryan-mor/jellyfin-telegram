import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, expect, it, vi } from "vitest";
import { fakeResizeObserver, fakeService, renderWithQueries } from "@/testing/fake-service";
import { firstAnswers } from "./answers";
import { SourcesStep } from "./sources-step";

const DISCOVER = "POST /setup/sources/discover";

afterEach(cleanup);

const Held = () => {
  const [answers, setAnswers] = useState(() => ({ ...firstAnswers(), directOn: true }));
  return (
    <SourcesStep
      answers={answers}
      auto
      onChange={(part) => {
        setAnswers((current) => ({ ...current, ...part }));
      }}
      onBack={vi.fn()}
      onNext={vi.fn()}
    />
  );
};

it("says on the suggestion itself that it was added, and can take it back", async () => {
  fakeResizeObserver();
  fakeService({
    [DISCOVER]: () => ({
      body: { items: [{ ref: "@films", score: 3, members: 10 }], page: 1, pages: 1 },
    }),
  });
  renderWithQueries(<Held />);
  await userEvent.click(screen.getByRole("button", { name: "Search" }));
  await userEvent.click(await screen.findByRole("button", { name: "Add" }));
  expect(screen.getByText("Added")).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Add" })).toBeNull();

  await userEvent.click(within(screen.getByRole("table")).getByRole("button", { name: "Remove" }));
  expect(screen.getByRole("button", { name: "Add" })).toBeTruthy();
});
