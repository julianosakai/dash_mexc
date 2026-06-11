"use client";

import { useMemo, useState } from "react";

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
import type { Position } from "@/lib/types";
import {
  fmtPct,
  fmtPrice,
  fmtSignedUSD,
  fmtTime,
  num,
  pnlClass,
} from "@/lib/format";
import { cn } from "@/lib/utils";

export function HistoryPositionsTable({
  positions,
  showAccount,
  onSelect,
}: {
  positions: Position[];
  showAccount: boolean;
  onSelect: (position: Position) => void;
}) {
  const [symbol, setSymbol] = useState("");
  const [side, setSide] = useState<"all" | "LONG" | "SHORT">("all");
  const [result, setResult] = useState<"all" | "win" | "loss">("all");

  const rows = useMemo(
    () =>
      positions.filter((p) => {
        if (symbol && !p.symbol.toLowerCase().includes(symbol.toLowerCase()))
          return false;
        if (side !== "all" && p.side !== side) return false;
        const pnl = num(p.realizedPnl);
        if (result === "win" && !(pnl > 0)) return false;
        if (result === "loss" && !(pnl < 0)) return false;
        return true;
      }),
    [positions, symbol, side, result],
  );

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-1.5">
        <Input
          aria-label="Filtrar histórico por symbol"
          placeholder="Symbol…"
          value={symbol}
          onChange={(e) => setSymbol(e.target.value)}
          className="w-28"
        />
        <Select
          aria-label="Filtrar histórico por side"
          value={side}
          onChange={(e) => setSide(e.target.value as typeof side)}
        >
          <option value="all">Side: todos</option>
          <option value="LONG">Long</option>
          <option value="SHORT">Short</option>
        </Select>
        <Select
          aria-label="Filtrar histórico por resultado"
          value={result}
          onChange={(e) => setResult(e.target.value as typeof result)}
        >
          <option value="all">Resultado: todos</option>
          <option value="win">Lucro</option>
          <option value="loss">Prejuízo</option>
        </Select>
      </div>
      <Table>
        <TableHeader>
          <TableRow>
            {showAccount ? <TableHead>Conta</TableHead> : null}
            <TableHead>Symbol</TableHead>
            <TableHead>Side</TableHead>
            <TableHead className="text-right">Entry</TableHead>
            <TableHead className="text-right">Exit</TableHead>
            <TableHead className="text-right">PnL Realizado</TableHead>
            <TableHead className="text-right">ROE</TableHead>
            <TableHead className="text-right">Fechada em</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.length === 0 ? (
            <TableRow>
              <TableCell
                colSpan={showAccount ? 8 : 7}
                className="h-16 text-center text-muted-foreground"
              >
                Nenhuma posição no histórico.
              </TableCell>
            </TableRow>
          ) : (
            rows.map((p) => (
              <TableRow
                key={`${p.accountId}-${p.id}`}
                onClick={() => onSelect(p)}
                className="cursor-pointer"
                data-testid={`history-row-${p.id}`}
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
                  {fmtPrice(p.entryPrice)}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {fmtPrice(p.exitPrice)}
                </TableCell>
                <TableCell
                  className={cn(
                    "text-right font-medium tabular-nums",
                    pnlClass(p.realizedPnl),
                  )}
                >
                  {fmtSignedUSD(p.realizedPnl)}
                </TableCell>
                <TableCell
                  className={cn("text-right tabular-nums", pnlClass(p.roe))}
                >
                  {fmtPct(p.roe)}
                </TableCell>
                <TableCell className="text-right text-muted-foreground">
                  {fmtTime(p.closeTime)}
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  );
}
