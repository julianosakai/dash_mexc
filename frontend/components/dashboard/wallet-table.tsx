"use client";

import { useMemo, useState } from "react";

import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { WalletAsset } from "@/lib/types";
import { fmtQty, fmtUSD, num } from "@/lib/format";

export function WalletTableSkeleton() {
  return (
    <div className="space-y-2">
      {Array.from({ length: 4 }).map((_, i) => (
        <Skeleton key={i} className="h-8 w-full" />
      ))}
    </div>
  );
}

export function WalletTable({
  assets,
  showAccount,
}: {
  assets: WalletAsset[];
  showAccount: boolean;
}) {
  const [hideDust, setHideDust] = useState(true);

  const rows = useMemo(() => {
    const list = hideDust
      ? assets.filter((a) => Math.abs(num(a.usdtValue)) >= 1)
      : assets;
    return [...list].sort((a, b) => num(b.usdtValue) - num(a.usdtValue));
  }, [assets, hideDust]);

  return (
    <div className="space-y-2">
      <label className="flex w-fit items-center gap-1.5 text-xs text-muted-foreground cursor-pointer">
        <input
          type="checkbox"
          checked={hideDust}
          onChange={(e) => setHideDust(e.target.checked)}
          className="accent-current"
        />
        ocultar saldos &lt; $1
      </label>
      <Table>
        <TableHeader>
          <TableRow>
            {showAccount ? <TableHead>Conta</TableHead> : null}
            <TableHead>Asset</TableHead>
            <TableHead>Mercado</TableHead>
            <TableHead className="text-right">Free</TableHead>
            <TableHead className="text-right">Locked</TableHead>
            <TableHead className="text-right">Total</TableHead>
            <TableHead className="text-right">Valor USDT</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.length === 0 ? (
            <TableRow>
              <TableCell
                colSpan={showAccount ? 7 : 6}
                className="h-16 text-center text-muted-foreground"
              >
                Nenhum saldo encontrado.
              </TableCell>
            </TableRow>
          ) : (
            rows.map((a) => (
              <TableRow key={`${a.accountId}-${a.market}-${a.asset}`}>
                {showAccount ? (
                  <TableCell className="text-muted-foreground">
                    {a.accountId}
                  </TableCell>
                ) : null}
                <TableCell className="font-medium">{a.asset}</TableCell>
                <TableCell>
                  <Badge variant="muted">{a.market}</Badge>
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {fmtQty(a.free)}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {fmtQty(a.locked)}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {fmtQty(a.total)}
                </TableCell>
                <TableCell className="text-right font-medium tabular-nums">
                  {fmtUSD(a.usdtValue)}
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  );
}
