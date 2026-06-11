"use client";

import { useMemo, useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { ArrowLeft } from "lucide-react";

import { IndicatorBadges } from "@/components/charts/indicator-badges";
import { PositionChart } from "@/components/charts/position-chart";
import { RsiChart } from "@/components/charts/rsi-chart";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Select } from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { api } from "@/lib/api";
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

const INTERVALS = ["5m", "15m", "30m", "1h", "4h", "1d"] as const;

function Stat({
  label,
  value,
  valueClass,
}: {
  label: string;
  value: string;
  valueClass?: string;
}) {
  return (
    <Card>
      <CardContent className="p-3">
        <div className="text-[11px] text-muted-foreground">{label}</div>
        <div className={cn("text-sm font-semibold tabular-nums", valueClass)}>
          {value}
        </div>
      </CardContent>
    </Card>
  );
}

export function PositionDetailView({
  accountId,
  symbol,
  positionId,
}: {
  accountId: string;
  symbol: string;
  positionId?: string;
}) {
  const [interval, setInterval] = useState<(typeof INTERVALS)[number]>("15m");

  // Resolve the position: by id when given, otherwise the first open
  // position for this symbol in the account.
  const openQuery = useQuery({
    queryKey: ["positions", "open", accountId],
    queryFn: () => api.openPositions(accountId),
    enabled: !positionId,
  });
  const resolvedId = useMemo(() => {
    if (positionId) return positionId;
    return openQuery.data?.positions.find((p) => p.symbol === symbol)?.id;
  }, [positionId, openQuery.data, symbol]);

  const positionQuery = useQuery({
    queryKey: ["position", accountId, resolvedId],
    queryFn: () => api.position(accountId, resolvedId!),
    enabled: Boolean(resolvedId),
    refetchInterval: 30000,
  });
  const chartQuery = useQuery({
    queryKey: ["positionChart", accountId, resolvedId, interval],
    queryFn: () => api.positionChart(accountId, resolvedId!, interval, 300),
    enabled: Boolean(resolvedId),
    refetchInterval: 30000,
  });

  const position = positionQuery.data;
  const chart = chartQuery.data;
  const isClosed = position?.status === "CLOSED";
  const pnl = isClosed ? position?.realizedPnl : position?.unrealizedPnl;

  return (
    <div className="mx-auto w-full max-w-5xl space-y-3 p-3 sm:p-4">
      <header className="flex flex-wrap items-center gap-2">
        <Link
          href="/"
          className="inline-flex h-8 items-center gap-1 rounded-md border px-2 text-xs hover:bg-accent"
        >
          <ArrowLeft className="h-3.5 w-3.5" /> Dashboard
        </Link>
        <h1 className="text-base font-semibold">{symbol}</h1>
        {position ? (
          <>
            <Badge variant={position.side === "LONG" ? "profit" : "loss"}>
              {position.side}
            </Badge>
            <Badge variant="muted">{position.market}</Badge>
            <Badge variant="muted">{accountId}</Badge>
            {isClosed ? <Badge variant="muted">FECHADA</Badge> : null}
          </>
        ) : null}
        <div className="ml-auto">
          <Select
            aria-label="Intervalo do gráfico"
            value={interval}
            onChange={(e) =>
              setInterval(e.target.value as (typeof INTERVALS)[number])
            }
          >
            {INTERVALS.map((i) => (
              <option key={i} value={i}>
                {i}
              </option>
            ))}
          </Select>
        </div>
      </header>

      {!resolvedId && !openQuery.isLoading ? (
        <Card>
          <CardContent className="p-6 text-sm text-muted-foreground">
            Nenhuma posição aberta encontrada para {symbol} em {accountId}.
          </CardContent>
        </Card>
      ) : null}

      {position ? (
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-4 lg:grid-cols-6">
          <Stat label="Entry" value={fmtPrice(position.entryPrice)} />
          {isClosed ? (
            <Stat label="Exit" value={fmtPrice(position.exitPrice)} />
          ) : (
            <Stat label="Mark" value={fmtPrice(position.markPrice)} />
          )}
          <Stat
            label={isClosed ? "PnL Realizado" : "PnL Aberto"}
            value={fmtSignedUSD(pnl)}
            valueClass={pnlClass(pnl)}
          />
          <Stat
            label="ROE"
            value={fmtPct(position.roe)}
            valueClass={pnlClass(position.roe)}
          />
          <Stat
            label="SL"
            value={position.stopLossPrice ? fmtPrice(position.stopLossPrice) : "—"}
          />
          <Stat
            label="TP"
            value={
              position.takeProfitPrice ? fmtPrice(position.takeProfitPrice) : "—"
            }
          />
          <Stat label="Size" value={fmtQty(position.size)} />
          <Stat label="Alavancagem" value={`${num(position.leverage)}x`} />
          <Stat
            label="Margem"
            value={fmtSignedUSD(position.margin).replace("+", "")}
          />
          {!isClosed ? (
            <Stat
              label="Liquidação"
              value={fmtPrice(position.liquidationPrice)}
            />
          ) : null}
          {position.fundingRate ? (
            <Stat
              label="Funding"
              value={`${(num(position.fundingRate) * 100).toFixed(4)}%`}
            />
          ) : null}
          <Stat
            label={isClosed ? "Fechada em" : "Aberta em"}
            value={fmtTime(isClosed ? position.closeTime : position.openTime)}
          />
        </div>
      ) : positionQuery.isLoading || openQuery.isLoading ? (
        <Skeleton className="h-20 w-full" />
      ) : null}

      <Card>
        <CardHeader className="flex-row items-center justify-between">
          <CardTitle>Gráfico — {interval}</CardTitle>
          {chart ? (
            <IndicatorBadges
              indicators={chart.indicators}
              hasStopLoss={Boolean(chart.stopLossPrice)}
              hasTakeProfit={Boolean(chart.takeProfitPrice)}
            />
          ) : null}
        </CardHeader>
        <CardContent>
          {chartQuery.isLoading ? (
            <Skeleton className="h-80 w-full" />
          ) : chart ? (
            <>
              <PositionChart
                points={chart.points}
                entryPrice={chart.entryPrice}
                stopLossPrice={chart.stopLossPrice}
                takeProfitPrice={chart.takeProfitPrice}
                exitPrice={chart.exitPrice}
                openTime={chart.openTime}
                closeTime={chart.closeTime}
                height={380}
              />
              <div className="mt-2 border-t pt-2">
                <div className="px-1 text-[10px] uppercase tracking-wide text-muted-foreground">
                  RSI 14
                </div>
                <RsiChart points={chart.points} height={96} />
              </div>
            </>
          ) : (
            <div className="flex h-40 items-center justify-center text-sm text-muted-foreground">
              {chartQuery.isError
                ? `Erro ao carregar gráfico: ${chartQuery.error.message}`
                : "Sem dados de gráfico."}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
