import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { SummaryCards } from "@/components/dashboard/summary-cards";
import { summaryFixture } from "./fixtures";

describe("SummaryCards", () => {
  it("renders the aggregated metrics", () => {
    render(<SummaryCards summary={summaryFixture} />);

    expect(screen.getByText("Equity Total")).toBeInTheDocument();
    expect(screen.getByText("$115,523.90")).toBeInTheDocument();
    expect(screen.getByText("$89,867.17")).toBeInTheDocument();
    expect(screen.getByText("$25,656.73")).toBeInTheDocument();
    // PnL must carry an explicit sign.
    expect(screen.getByText("+$1,254.85")).toBeInTheDocument();
    expect(screen.getByText("-$786.00")).toBeInTheDocument();
    // Open positions count + accounts with errors.
    expect(screen.getByText("5")).toBeInTheDocument();
    expect(screen.getByText("Contas com Erro")).toBeInTheDocument();
  });

  it("shows a single account when one is selected", () => {
    render(
      <SummaryCards
        summary={summaryFixture}
        account={summaryFixture.accounts[1]}
      />,
    );
    expect(screen.getByText("$13,490.66")).toBeInTheDocument();
    expect(screen.getByText("-$356.10")).toBeInTheDocument();
    // The second aggregate row is hidden in single-account mode.
    expect(screen.queryByText("Exposição Long")).not.toBeInTheDocument();
  });
});
