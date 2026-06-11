"use client";

import { useMemo, useState } from "react";
import { ArrowDownWideNarrow } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Select } from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Skeleton } from "@/components/ui/skeleton";
import type { Position } from "@/lib/types";
import {
  fmtPct,
  fmtPrice,
  fmtQty,
  fmtSignedUSD,
  num,
  pnlClass,
} from "@/lib/format";
import { cn } from "@/lib/utils";

type SortMode = "pnl" | "exposure";

export interface PositionFilters {
  symbol: string;
  side: "all" | "LONG" | "SHORT";
  pnl: "all" | "positive" | "negative";
  stopLoss: "all" | "with" | "without";
  takeProfit: "all" | "with" | "without";
  account: string; // "all" or account id
}

const defaultFilters: PositionFilters = {
  symbol: "",
  side: "all",
  pnl: "all",
  stopLoss: "all",
  takeProfit: "all",
  account: "all",
};

export function applyPositionFilters(
  positions: Position[],
  f: PositionFilters,
): Position[] {
  return positions.filter((p) => {
    if (f.symbol && !p.symbol.toLowerCase().includes(f.symbol.toLowerCase()))
      return false;
    if (f.side !== "all" && p.side !== f.side) return false;
    if (f.pnl === "positive" && num(p.unrealizedPnl) <= 0) return false;
    if (f.pnl === "negative" && num(p.unrealizedPnl) >= 0) return false;
    if (f.stopLoss === "with" && !p.stopLossPrice) return false;
    if (f.stopLoss === "without" && p.stopLossPrice) return false;
    if (f.takeProfit === "with" && !p.takeProfitPrice) return false;
    if (f.takeProfit === "without" && p.takeProfitPrice) return false;
    if (f.account !== "all" && p.accountId !== f.account) return false;
    return true;
  });
}

export function OpenPositionsTableSkeleton() {
  return (
    <div className="space-y-2">
      {Array.from({ length: 4 }).map((_, i) => (
        <Skeleton key={i} className="h-8 w-full" />
      ))}
    </div>
  );
}

export function OpenPositionsTable({
  positions,
  showAccount,
  accountIds,
  onSelect,
}: {
  positions: Position[];
  showAccount: boolean;
  accountIds: string[];
  onSelect: (position: Position) => void;
}) {
  const [filters, setFilters] = useState<PositionFilters>(defaultFilters);
  const [sort, setSort] = useState<SortMode>("pnl");

  const filtered = useMemo(() => {
    const list = applyPositionFilters(positions, filters);
    return [...list].sort((a, b) =>
      sort === "pnl"
        ? num(a.unrealizedPnl) - num(b.unrealizedPnl)
        : num(b.notionalUSDT) - num(a.notionalUSDT),
    );
  }, [positions, filters, sort]);

  const set = <K extends keyof PositionFilters>(
    key: K,
    value: PositionFilters[K],
  ) => setFilters((f) => ({ ...f, [key]: value }));

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-1.5">
        <Input
          aria-label="Filtrar por symbol"
          placeholder="Symbol…"
          value={filters.symbol}
          onChange={(e) => set("symbol", e.target.value)}
          className="w-28"
        />
        <Select
          aria-label="Filtrar por side"
          value={filters.side}
          onChange={(e) =>
            set("side", e.target.value as PositionFilters["side"])
          }
        >
          <option value="all">Side: todos</option>
          <option value="LONG">Long</option>
          <option value="SHORT">Short</option>
        </Select>
        <Select
          aria-label="Filtrar por PnL"
          value={filters.pnl}
          onChange={(e) => set("pnl", e.target.value as PositionFilters["pnl"])}
        >
          <option value="all">PnL: todos</option>
          <option value="positive">Positivo</option>
          <option value="negative">Negativo</option>
        </Select>
        <Select
          aria-label="Filtrar por stop loss"
          value={filters.stopLoss}
          onChange={(e) =>
            set("stopLoss", e.target.value as PositionFilters["stopLoss"])
          }
        >
          <option value="all">SL: todos</option>
          <option value="with">Com SL</option>
          <option value="without">Sem SL</option>
        </Select>
        <Select
          aria-label="Filtrar por take profit"
          value={filters.takeProfit}
          onChange={(e) =>
            set("takeProfit", e.target.value as PositionFilters["takeProfit"])
          }
        >
          <option value="all">TP: todos</option>
          <option value="with">Com TP</option>
          <option value="without">Sem TP</option>
        </Select>
        {showAccount ? (
          <Select
            aria-label="Filtrar por conta"
            value={filters.account}
            onChange={(e) => set("account", e.target.value)}
          >
            <option value="all">Conta: todas</option>
            {accountIds.map((id) => (
              <option key={id} value={id}>
                {id}
              </option>
            ))}
          </Select>
        ) : null}
        <button
          type="button"
          onClick={() => setSort(sort === "pnl" ? "exposure" : "pnl")}
          className="ml-auto inline-flex h-8 items-center gap-1 rounded-md border px-2 text-xs text-muted-foreground hover:bg-accent cursor-pointer"
          title="Alternar ordenação"
        >
          <ArrowDownWideNarrow className="h-3.5 w-3.5" />
          {sort === "pnl" ? "pior PnL primeiro" : "maior exposição"}
        </button>
      </div>

      <Table>
        <TableHeader>
          <TableRow>
            {showAccount ? <TableHead>Conta</TableHead> : null}
            <TableHead>Symbol</TableHead>
            <TableHead>Side</TableHead>
            <TableHead className="text-right">Size</TableHead>
            <TableHead className="text-right">Entry</TableHead>
            <TableHead className="text-right">Mark</TableHead>
            <TableHead className="text-right">SL</TableHead>
            <TableHead className="text-right">TP</TableHead>
            <TableHead className="text-right">PnL</TableHead>
            <TableHead className="text-right">ROE</TableHead>
            <TableHead className="text-right">Lev</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {filtered.length === 0 ? (
            <TableRow>
              <TableCell
                colSpan={showAccount ? 11 : 10}
                className="h-16 text-center text-muted-foreground"
              >
                Nenhuma posição aberta com esses filtros.
              </TableCell>
            </TableRow>
          ) : (
            filtered.map((p) => (
              <TableRow
                key={`${p.accountId}-${p.id}`}
                onClick={() => onSelect(p)}
                className="cursor-pointer"
                data-testid={`position-row-${p.id}`}
              >
                {showAccount ? (
                  <TableCell className="text-muted-foreground">
                    {p.accountId}
                  </TableCell>
                ) : null}
                <TableCell className="font-medium">{p.symbol}</TableCell>
                <TableCell>
                  <Badge variant={p.side === "LONG" ? "profit" : "loss"}>
                    {p.side}
                  </Badge>
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {fmtQty(p.size)}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {fmtPrice(p.entryPrice)}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {fmtPrice(p.markPrice)}
                </TableCell>
                <TableCell
                  className={cn(
                    "text-right tabular-nums",
                    !p.stopLossPrice && "text-yellow-500",
                  )}
                >
                  {p.stopLossPrice ? fmtPrice(p.stopLossPrice) : "sem SL"}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {p.takeProfitPrice ? fmtPrice(p.takeProfitPrice) : "—"}
                </TableCell>
                <TableCell
                  className={cn(
                    "text-right font-medium tabular-nums",
                    pnlClass(p.unrealizedPnl),
                  )}
                >
                  {fmtSignedUSD(p.unrealizedPnl)}
                </TableCell>
                <TableCell
                  className={cn("text-right tabular-nums", pnlClass(p.roe))}
                >
                  {fmtPct(p.roe)}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {num(p.leverage) ? `${num(p.leverage)}x` : "—"}
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  );
}
