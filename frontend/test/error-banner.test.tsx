import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { ErrorBanner } from "@/components/dashboard/error-banner";

describe("ErrorBanner", () => {
  it("renders per-account errors without breaking the page", () => {
    render(
      <ErrorBanner
        errors={[
          {
            accountId: "sub_scalp_01",
            message: "futures positions failed: rate limit",
          },
        ]}
      />,
    );
    expect(screen.getByRole("alert")).toBeInTheDocument();
    expect(
      screen.getByText(/futures positions failed: rate limit/),
    ).toBeInTheDocument();
  });

  it("renders nothing when there are no errors", () => {
    render(<ErrorBanner errors={[]} />);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("can be dismissed", async () => {
    const user = userEvent.setup();
    render(
      <ErrorBanner errors={[{ accountId: "main", message: "falhou" }]} />,
    );
    await user.click(screen.getByLabelText("Fechar avisos"));
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});
