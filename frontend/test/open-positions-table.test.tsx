import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { OpenPositionsTable } from "@/components/dashboard/open-positions-table";
import { positionsFixture } from "./fixtures";

describe("OpenPositionsTable", () => {
  it("renders all positions with PnL signs and SL warnings", () => {
    render(
      <OpenPositionsTable
        positions={positionsFixture}
        showAccount
        accountIds={["main", "sub_scalp_01"]}
        onSelect={() => {}}
      />,
    );

    expect(screen.getByTestId("position-row-1001")).toBeInTheDocument();
    expect(screen.getByTestId("position-row-1003")).toBeInTheDocument();
    expect(screen.getByText("+$725.25")).toBeInTheDocument();
    expect(screen.getByText("-$786.00")).toBeInTheDocument();
    // Position 1004 has no stop loss -> visible warning text.
    expect(screen.getByText("sem SL")).toBeInTheDocument();
  });

  it("sorts the worst PnL first by default", () => {
    render(
      <OpenPositionsTable
        positions={positionsFixture}
        showAccount
        accountIds={[]}
        onSelect={() => {}}
      />,
    );
    const rows = screen.getAllByTestId(/position-row-/);
    expect(rows[0]).toHaveAttribute("data-testid", "position-row-1003");
  });

  it("clicking a row opens the detail", async () => {
    const user = userEvent.setup();
    const onSelect = vi.fn();
    render(
      <OpenPositionsTable
        positions={positionsFixture}
        showAccount={false}
        accountIds={[]}
        onSelect={onSelect}
      />,
    );
    await user.click(screen.getByTestId("position-row-1001"));
    expect(onSelect).toHaveBeenCalledTimes(1);
    expect(onSelect.mock.calls[0][0].id).toBe("1001");
  });

  it("filters by side", async () => {
    const user = userEvent.setup();
    render(
      <OpenPositionsTable
        positions={positionsFixture}
        showAccount={false}
        accountIds={[]}
        onSelect={() => {}}
      />,
    );
    await user.selectOptions(screen.getByLabelText("Filtrar por side"), "SHORT");
    expect(screen.queryByTestId("position-row-1001")).not.toBeInTheDocument();
    expect(screen.getByTestId("position-row-1004")).toBeInTheDocument();
  });

  it("filters positions without stop loss", async () => {
    const user = userEvent.setup();
    render(
      <OpenPositionsTable
        positions={positionsFixture}
        showAccount={false}
        accountIds={[]}
        onSelect={() => {}}
      />,
    );
    await user.selectOptions(
      screen.getByLabelText("Filtrar por stop loss"),
      "without",
    );
    expect(screen.getByTestId("position-row-1004")).toBeInTheDocument();
    expect(screen.queryByTestId("position-row-1001")).not.toBeInTheDocument();
  });
});
