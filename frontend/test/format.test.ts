import { describe, expect, it } from "vitest";

import {
  fmtPct,
  fmtPrice,
  fmtSignedUSD,
  fmtUSD,
  num,
  pnlClass,
} from "@/lib/format";

describe("format helpers", () => {
  it("parses decimal strings", () => {
    expect(num("1234.56")).toBeCloseTo(1234.56);
    expect(Number.isNaN(num(undefined))).toBe(true);
    expect(Number.isNaN(num("abc"))).toBe(true);
  });

  it("formats USD", () => {
    expect(fmtUSD("1234.5")).toBe("$1,234.50");
    expect(fmtUSD(undefined)).toBe("—");
  });

  it("always signs PnL values for accessibility", () => {
    expect(fmtSignedUSD("42.1")).toBe("+$42.10");
    expect(fmtSignedUSD("-42.1")).toBe("-$42.10");
    expect(fmtSignedUSD("0")).toBe("$0.00");
  });

  it("formats percentages with sign", () => {
    expect(fmtPct("14.06")).toBe("+14.06%");
    expect(fmtPct("-24.213")).toBe("-24.21%");
  });

  it("adapts price precision to magnitude", () => {
    expect(fmtPrice("104650.5")).toBe("104,650.5");
    expect(fmtPrice("0.123456")).toBe("0.123456");
  });

  it("maps pnl to color classes", () => {
    expect(pnlClass("10")).toBe("text-profit");
    expect(pnlClass("-10")).toBe("text-loss");
    expect(pnlClass("0")).toBe("text-muted-foreground");
  });
});
