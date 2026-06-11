"use client";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import type { DashboardSummary, AccountSummary } from "@/lib/types";
import { fmtSignedUSD, fmtUSD, pnlClass } from "@/lib/format";
import { cn } from "@/lib/utils";

function StatCard({
  title,
  value,
  valueClass,
  sub,
}: {
  title: string;
  value: string;
  valueClass?: string;
  sub?: string;
}) {
  return (
    <Card>
      <CardHeader className="pb-1">
        <CardTitle className="text-xs font-normal text-muted-foreground">
          {title}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className={cn("text-lg font-semibold tabular-nums", valueClass)}>
          {value}
        </div>
        {sub ? (
          <div className="mt-0.5 text-[11px] text-muted-foreground">{sub}</div>
        ) : null}
      </CardContent>
    </Card>
  );
}

export function SummaryCardsSkeleton() {
  return (
    <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-5">
      {Array.from({ length: 5 }).map((_, i) => (
        <Card key={i}>
          <CardContent className="space-y-2 p-4">
            <Skeleton className="h-3 w-20" />
            <Skeleton className="h-6 w-28" />
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

export function SummaryCards({
  summary,
  account,
}: {
  summary: DashboardSummary;
  /** When set, show this single account instead of the global aggregate. */
  account?: AccountSummary;
}) {
  const equity = account ? account.totalEquityUSDT : summary.totalEquityUSDT;
  const spot = account ? account.spotEquityUSDT : summary.spotEquityUSDT;
  const futures = account
    ? account.futuresEquityUSDT
    : summary.futuresEquityUSDT;
  const pnl = account ? account.unrealizedPnLUSDT : summary.unrealizedPnLUSDT;
  const openPositions = account
    ? account.openPositions
    : summary.openPositions;

  return (
    <div className="space-y-2" data-testid="summary-cards">
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-5">
        <StatCard title="Equity Total" value={fmtUSD(equity)} />
        <StatCard title="Equity Spot" value={fmtUSD(spot)} />
        <StatCard title="Equity Futures" value={fmtUSD(futures)} />
        <StatCard
          title="PnL Aberto"
          value={fmtSignedUSD(pnl)}
          valueClass={pnlClass(pnl)}
        />
        <StatCard title="Posições Abertas" value={String(openPositions)} />
      </div>
      {!account ? (
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-5">
          <StatCard
            title="Maior Perda Aberta"
            value={fmtSignedUSD(summary.biggestOpenLossUSDT)}
            valueClass={pnlClass(summary.biggestOpenLossUSDT)}
          />
          <StatCard
            title="Maior Ganho Aberto"
            value={fmtSignedUSD(summary.biggestOpenGainUSDT)}
            valueClass={pnlClass(summary.biggestOpenGainUSDT)}
          />
          <StatCard
            title="Exposição Long"
            value={fmtUSD(summary.longExposureUSDT)}
          />
          <StatCard
            title="Exposição Short"
            value={fmtUSD(summary.shortExposureUSDT)}
          />
          <StatCard
            title="Contas com Erro"
            value={String(summary.accountsWithErrors)}
            valueClass={
              summary.accountsWithErrors > 0 ? "text-loss" : undefined
            }
          />
        </div>
      ) : null}
    </div>
  );
}
