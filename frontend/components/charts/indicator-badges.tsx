import { Badge } from "@/components/ui/badge";
import type { ChartIndicators } from "@/lib/types";
import { fmtPct, fmtPrice, num } from "@/lib/format";

function rsiVariant(value: number): "profit" | "loss" | "muted" {
  if (value >= 70) return "loss";
  if (value <= 30) return "profit";
  return "muted";
}

export function IndicatorBadges({
  indicators,
  hasStopLoss,
  hasTakeProfit,
}: {
  indicators: ChartIndicators;
  hasStopLoss: boolean;
  hasTakeProfit: boolean;
}) {
  const rsi = num(indicators.rsi14);
  const change = num(indicators.changeSinceEntryPct);
  return (
    <div className="flex flex-wrap items-center gap-1.5" data-testid="indicator-badges">
      {!Number.isNaN(rsi) ? (
        <Badge variant={rsiVariant(rsi)}>RSI14 {rsi.toFixed(1)}</Badge>
      ) : (
        <Badge variant="muted">RSI14 —</Badge>
      )}
      <Badge variant="muted">EMA20 {fmtPrice(indicators.ema20)}</Badge>
      <Badge variant="muted">EMA50 {fmtPrice(indicators.ema50)}</Badge>
      {!Number.isNaN(change) ? (
        <Badge variant={change >= 0 ? "profit" : "loss"}>
          Δ entrada {fmtPct(change)}
        </Badge>
      ) : null}
      {hasStopLoss ? (
        <Badge variant="muted">SL {fmtPct(indicators.distanceToSLPct)}</Badge>
      ) : (
        <Badge variant="warning">sem SL</Badge>
      )}
      {hasTakeProfit ? (
        <Badge variant="muted">TP {fmtPct(indicators.distanceToTPPct)}</Badge>
      ) : (
        <Badge variant="warning">sem TP</Badge>
      )}
      {indicators.riskReward ? (
        <Badge variant="muted">R:R {num(indicators.riskReward).toFixed(2)}</Badge>
      ) : null}
    </div>
  );
}
