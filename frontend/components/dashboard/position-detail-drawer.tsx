"use client";

import { useEffect } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ExternalLink, X } from "lucide-react";

import { IndicatorBadges } from "@/components/charts/indicator-badges";
import { PositionChart } from "@/components/charts/position-chart";
import { RsiChart } from "@/components/charts/rsi-chart";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { api } from "@/lib/api";
import type { Position } from "@/lib/types";
import {
  fmtPct,
  fmtPrice,
  fmtQty,
  fmtSignedUSD,
  fmtTime,
  num,
  pnlClass,
} from "@/lib/format";
import { cn } from "@/lib/utils";

function Fact({ label, value, valueClass }: { label: string; value: string; valueClass?: string }) {
  return (
    <div>
      <div className="text-[11px] text-muted-foreground">{label}</div>
      <div className={cn("text-sm font-medium tabular-nums", valueClass)}>{value}</div>
    </div>
  );
}

export function PositionDetailDrawer({
  position,
  onClose,
}: {
  position: Position | null;
  onClose: () => void;
}) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const { data: chart, isLoading } = useQuery({
    queryKey: ["positionChart", position?.accountId, position?.id],
    queryFn: () => api.positionChart(position!.accountId, position!.id, "15m", 300),
    enabled: position !== null,
    staleTime: 30_000,
  });

  if (!position) return null;

  const isClosed = position.status === "CLOSED";
  const pnl = isClosed ? position.realizedPnl : position.unrealizedPnl;

  return (
    <div className="fixed inset-0 z-50" role="dialog" aria-modal="true">
      <button
        type="button"
        aria-label="Fechar detalhe"
        className="absolute inset-0 bg-black/60 cursor-pointer"
        onClick={onClose}
      />
      <aside className="absolute right-0 top-0 flex h-full w-full flex-col gap-3 overflow-y-auto border-l bg-background p-4 shadow-xl sm:w-[600px]">
        <header className="flex items-start justify-between gap-2">
          <div>
            <div className="flex items-center gap-2">
              <h2 className="text-base font-semibold">{position.symbol}</h2>
              <Badge variant={position.side === "LONG" ? "profit" : "loss"}>
                {position.side}
              </Badge>
              <Badge variant="muted">{position.market}</Badge>
              {isClosed ? <Badge variant="muted">FECHADA</Badge> : null}
            </div>
            <div className="mt-0.5 text-xs text-muted-foreground">
              {position.accountId} · {num(position.leverage)}x ·{" "}
              {isClosed
                ? `fechada ${fmtTime(position.closeTime)}`
                : `aberta ${fmtTime(position.openTime)}`}
            </div>
          </div>
          <div className="flex items-center gap-1">
            <Link
              href={`/positions/${position.accountId}/${position.symbol}?positionId=${position.id}`}
              className="inline-flex h-8 items-center gap-1 rounded-md border px-2 text-xs hover:bg-accent"
            >
              <ExternalLink className="h-3.5 w-3.5" /> Página completa
            </Link>
            <button
              type="button"
              aria-label="Fechar"
              onClick={onClose}
              className="inline-flex h-8 w-8 items-center justify-center rounded-md border hover:bg-accent cursor-pointer"
            >
              <X className="h-4 w-4" />
            </button>
          </div>
        </header>

        <div className="grid grid-cols-3 gap-x-3 gap-y-2 rounded-md border p-3 sm:grid-cols-4">
          <Fact label="Entry" value={fmtPrice(position.entryPrice)} />
          {isClosed ? (
            <Fact label="Exit" value={fmtPrice(position.exitPrice)} />
          ) : (
            <Fact label="Mark" value={fmtPrice(position.markPrice)} />
          )}
          <Fact
            label={isClosed ? "PnL Realizado" : "PnL Aberto"}
            value={fmtSignedUSD(pnl)}
            valueClass={pnlClass(pnl)}
          />
          <Fact label="ROE" value={fmtPct(position.roe)} valueClass={pnlClass(position.roe)} />
          <Fact
            label="Stop Loss"
            value={position.stopLossPrice ? fmtPrice(position.stopLossPrice) : "—"}
          />
          <Fact
            label="Take Profit"
            value={position.takeProfitPrice ? fmtPrice(position.takeProfitPrice) : "—"}
          />
          <Fact label="Size" value={fmtQty(position.size)} />
          <Fact label="Margem" value={fmtSignedUSD(position.margin).replace("+", "")} />
          {!isClosed ? (
            <Fact label="Liquidação" value={fmtPrice(position.liquidationPrice)} />
          ) : null}
          {position.fundingRate ? (
            <Fact
              label="Funding"
              value={`${(num(position.fundingRate) * 100).toFixed(4)}%`}
            />
          ) : null}
        </div>

        {isLoading ? (
          <Skeleton className="h-64 w-full" />
        ) : chart ? (
          <>
            <IndicatorBadges
              indicators={chart.indicators}
              hasStopLoss={Boolean(chart.stopLossPrice)}
              hasTakeProfit={Boolean(chart.takeProfitPrice)}
            />
            <div className="rounded-md border p-2">
              <PositionChart
                points={chart.points}
                entryPrice={chart.entryPrice}
                stopLossPrice={chart.stopLossPrice}
                takeProfitPrice={chart.takeProfitPrice}
                exitPrice={chart.exitPrice}
                openTime={chart.openTime}
                closeTime={chart.closeTime}
                height={260}
              />
              <div className="mt-1 border-t pt-1">
                <div className="px-1 text-[10px] uppercase tracking-wide text-muted-foreground">
                  RSI 14
                </div>
                <RsiChart points={chart.points} height={80} />
              </div>
            </div>
          </>
        ) : (
          <div className="rounded-md border p-4 text-sm text-muted-foreground">
            Não foi possível carregar o gráfico desta posição.
          </div>
        )}
      </aside>
    </div>
  );
}
