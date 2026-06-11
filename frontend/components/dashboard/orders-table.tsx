"use client";

import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { Order } from "@/lib/types";
import { fmtPrice, fmtQty, fmtTime } from "@/lib/format";

function sideVariant(side: string): "profit" | "loss" | "muted" {
  if (side.includes("LONG") || side === "BUY") return "profit";
  if (side.includes("SHORT") || side === "SELL") return "loss";
  return "muted";
}

export function OrdersTable({
  orders,
  showAccount,
}: {
  orders: Order[];
  showAccount: boolean;
}) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          {showAccount ? <TableHead>Conta</TableHead> : null}
          <TableHead>Symbol</TableHead>
          <TableHead>Side</TableHead>
          <TableHead>Tipo</TableHead>
          <TableHead className="text-right">Preço</TableHead>
          <TableHead className="text-right">Qtd</TableHead>
          <TableHead className="text-right">Executado</TableHead>
          <TableHead>Status</TableHead>
          <TableHead className="text-right">Criada em</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {orders.length === 0 ? (
          <TableRow>
            <TableCell
              colSpan={showAccount ? 9 : 8}
              className="h-16 text-center text-muted-foreground"
            >
              Nenhuma ordem encontrada.
            </TableCell>
          </TableRow>
        ) : (
          orders.map((o) => (
            <TableRow key={`${o.accountId}-${o.market}-${o.id}`}>
              {showAccount ? (
                <TableCell className="text-muted-foreground">
                  {o.accountId}
                </TableCell>
              ) : null}
              <TableCell className="font-medium">{o.symbol}</TableCell>
              <TableCell>
                <Badge variant={sideVariant(o.side)}>{o.side}</Badge>
              </TableCell>
              <TableCell className="text-muted-foreground">
                {o.type} · {o.market}
              </TableCell>
              <TableCell className="text-right tabular-nums">
                {fmtPrice(o.price)}
              </TableCell>
              <TableCell className="text-right tabular-nums">
                {fmtQty(o.quantity)}
              </TableCell>
              <TableCell className="text-right tabular-nums">
                {fmtQty(o.filledQuantity)}
              </TableCell>
              <TableCell>
                <Badge variant="muted">{o.status}</Badge>
              </TableCell>
              <TableCell className="text-right text-muted-foreground">
                {fmtTime(o.createdAt)}
              </TableCell>
            </TableRow>
          ))
        )}
      </TableBody>
    </Table>
  );
}
