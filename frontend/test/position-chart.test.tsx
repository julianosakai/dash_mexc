import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { PositionChart } from "@/components/charts/position-chart";
import { chartPointsFixture } from "./fixtures";

describe("PositionChart", () => {
  it("renders entry, stop loss and take profit reference lines", () => {
    const { container } = render(
      <PositionChart
        points={chartPointsFixture()}
        entryPrice="103200"
        stopLossPrice="99800"
        takeProfitPrice="112000"
        width={800}
        height={400}
      />,
    );
    const text = container.textContent ?? "";
    expect(text).toContain("Entry 103,200");
    expect(text).toContain("SL 99,800");
    expect(text).toContain("TP 112,000");
    expect(container.querySelector("svg")).toBeInTheDocument();
  });

  it("renders the exit line for closed positions", () => {
    const { container } = render(
      <PositionChart
        points={chartPointsFixture()}
        entryPrice="103200"
        exitPrice="104100"
        width={800}
        height={400}
      />,
    );
    expect(container.textContent).toContain("Exit 104,100");
  });

  it("shows an empty state without points", () => {
    const { container } = render(
      <PositionChart points={[]} entryPrice="100" width={800} height={400} />,
    );
    expect(container.textContent).toContain("Sem dados de candles");
  });
});
