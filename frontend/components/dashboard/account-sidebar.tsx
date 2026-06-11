"use client";

import { Wallet } from "lucide-react";

import { AccountHealthBadge } from "./account-health-badge";
import type { AccountSummary } from "@/lib/types";
import { fmtUSD } from "@/lib/format";
import { cn } from "@/lib/utils";

export const ALL_ACCOUNTS = "all";

export function AccountSidebar({
  accounts,
  selected,
  onSelect,
  totalEquity,
}: {
  accounts: AccountSummary[];
  selected: string;
  onSelect: (id: string) => void;
  totalEquity?: string;
}) {
  return (
    <nav className="flex flex-col gap-1" aria-label="Contas">
      <button
        type="button"
        onClick={() => onSelect(ALL_ACCOUNTS)}
        className={cn(
          "flex items-center justify-between rounded-md px-2.5 py-2 text-left text-sm transition-colors cursor-pointer",
          selected === ALL_ACCOUNTS
            ? "bg-accent text-accent-foreground"
            : "hover:bg-accent/50",
        )}
      >
        <span className="flex items-center gap-2 font-medium">
          <Wallet className="h-3.5 w-3.5" /> Todas as contas
        </span>
        <span className="text-xs tabular-nums text-muted-foreground">
          {totalEquity ? fmtUSD(totalEquity) : ""}
        </span>
      </button>
      {accounts.map((acc) => (
        <button
          key={acc.accountId}
          type="button"
          onClick={() => onSelect(acc.accountId)}
          className={cn(
            "flex flex-col gap-0.5 rounded-md px-2.5 py-2 text-left transition-colors cursor-pointer",
            selected === acc.accountId
              ? "bg-accent text-accent-foreground"
              : "hover:bg-accent/50",
            !acc.enabled && "opacity-60",
          )}
        >
          <span className="flex items-center justify-between gap-2">
            <span className="truncate text-sm font-medium">{acc.label}</span>
            <AccountHealthBadge
              enabled={acc.enabled}
              errorCount={acc.errors.length}
              riskLevel={acc.riskLevel}
            />
          </span>
          <span className="flex items-center justify-between text-xs text-muted-foreground">
            <span className="tabular-nums">{fmtUSD(acc.totalEquityUSDT)}</span>
            <span>
              {acc.openPositions > 0 ? `${acc.openPositions} pos.` : ""}
            </span>
          </span>
        </button>
      ))}
    </nav>
  );
}
