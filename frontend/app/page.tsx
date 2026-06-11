"use client";

import { useMemo, useState } from "react";
import {
  useQuery,
  useQueries,
  useQueryClient,
} from "@tanstack/react-query";

import {
  AccountSidebar,
  ALL_ACCOUNTS,
} from "@/components/dashboard/account-sidebar";
import { ErrorBanner, type AccountError } from "@/components/dashboard/error-banner";
import { HistoryPositionsTable } from "@/components/dashboard/history-positions-table";
import {
  OpenPositionsTable,
  OpenPositionsTableSkeleton,
} from "@/components/dashboard/open-positions-table";
import { OrdersTable } from "@/components/dashboard/orders-table";
import { PositionDetailDrawer } from "@/components/dashboard/position-detail-drawer";
import {
  RefreshControls,
  type RefreshInterval,
} from "@/components/dashboard/refresh-controls";
import {
  SummaryCards,
  SummaryCardsSkeleton,
} from "@/components/dashboard/summary-cards";
import { SyncStatusBadge } from "@/components/dashboard/sync-status-badge";
import {
  WalletTable,
  WalletTableSkeleton,
} from "@/components/dashboard/wallet-table";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Select } from "@/components/ui/select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api } from "@/lib/api";
import type { Position } from "@/lib/types";

export default function DashboardPage() {
  const queryClient = useQueryClient();
  const [selected, setSelected] = useState<string>(ALL_ACCOUNTS);
  const [interval, setInterval] = useState<RefreshInterval>(30000);
  const [selectedPosition, setSelectedPosition] = useState<Position | null>(
    null,
  );

  const refetchInterval = interval === 0 ? false : interval;

  const summaryQuery = useQuery({
    queryKey: ["summary"],
    queryFn: api.summary,
    refetchInterval,
  });
  const summary = summaryQuery.data;

  const accountSummaries = useMemo(
    () => summary?.accounts ?? [],
    [summary],
  );
  const enabledIds = useMemo(
    () => accountSummaries.filter((a) => a.enabled).map((a) => a.accountId),
    [accountSummaries],
  );
  const targetIds = useMemo(
    () =>
      selected === ALL_ACCOUNTS
        ? enabledIds
        : enabledIds.filter((id) => id === selected),
    [selected, enabledIds],
  );

  const positionQueries = useQueries({
    queries: targetIds.map((id) => ({
      queryKey: ["positions", "open", id],
      queryFn: () => api.openPositions(id),
      refetchInterval,
    })),
  });
  const walletQueries = useQueries({
    queries: targetIds.map((id) => ({
      queryKey: ["wallet", id],
      queryFn: () => api.wallet(id),
      refetchInterval,
    })),
  });
  const historyQueries = useQueries({
    queries: targetIds.map((id) => ({
      queryKey: ["positions", "history", id],
      queryFn: () => api.historyPositions(id),
      refetchInterval: interval === 0 ? false : Math.max(interval, 60000),
    })),
  });
  const openOrderQueries = useQueries({
    queries: targetIds.map((id) => ({
      queryKey: ["orders", "open", id],
      queryFn: () => api.openOrders(id),
      refetchInterval,
    })),
  });

  const positions = useMemo(
    () => positionQueries.flatMap((q) => q.data?.positions ?? []),
    [positionQueries],
  );
  const walletAssets = useMemo(
    () => walletQueries.flatMap((q) => q.data?.assets ?? []),
    [walletQueries],
  );
  const historyPositions = useMemo(
    () => historyQueries.flatMap((q) => q.data?.positions ?? []),
    [historyQueries],
  );
  const openOrders = useMemo(
    () => openOrderQueries.flatMap((q) => q.data?.orders ?? []),
    [openOrderQueries],
  );

  const errors = useMemo<AccountError[]>(() => {
    const list: AccountError[] = [];
    for (const acc of accountSummaries) {
      if (selected !== ALL_ACCOUNTS && acc.accountId !== selected) continue;
      for (const message of acc.errors) {
        list.push({ accountId: acc.accountId, message });
      }
    }
    if (summaryQuery.error) {
      list.push({
        accountId: "backend",
        message: `falha ao consultar a API interna: ${summaryQuery.error.message}`,
      });
    }
    return list;
  }, [accountSummaries, selected, summaryQuery.error]);

  const isFetching =
    summaryQuery.isFetching ||
    positionQueries.some((q) => q.isFetching) ||
    walletQueries.some((q) => q.isFetching);

  const selectedAccountSummary =
    selected === ALL_ACCOUNTS
      ? undefined
      : accountSummaries.find((a) => a.accountId === selected);

  const showAccountColumn = selected === ALL_ACCOUNTS;
  const positionsLoading =
    positionQueries.length > 0 && positionQueries.every((q) => q.isLoading);
  const walletLoading =
    walletQueries.length > 0 && walletQueries.every((q) => q.isLoading);

  return (
    <div className="mx-auto flex min-h-screen w-full max-w-[1500px] flex-col">
      <header className="sticky top-0 z-40 flex flex-wrap items-center gap-3 border-b bg-background/95 px-4 py-2.5 backdrop-blur">
        <h1 className="text-sm font-bold tracking-wide">
          MEXC <span className="text-muted-foreground">Dashboard</span>
        </h1>
        <span className="rounded border border-yellow-600/40 bg-yellow-500/10 px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wider text-yellow-500">
          read-only
        </span>
        <div className="ml-auto flex items-center gap-3">
          <SyncStatusBadge lastSync={summary?.lastSync} isFetching={isFetching} />
          <RefreshControls
            interval={interval}
            onIntervalChange={setInterval}
            onRefresh={() => queryClient.invalidateQueries()}
            isFetching={isFetching}
          />
        </div>
      </header>

      <div className="flex flex-1">
        {/* Desktop sidebar */}
        <aside className="hidden w-60 shrink-0 border-r p-3 md:block">
          <AccountSidebar
            accounts={accountSummaries}
            selected={selected}
            onSelect={setSelected}
            totalEquity={summary?.totalEquityUSDT}
          />
        </aside>

        <main className="flex-1 space-y-3 p-3 sm:p-4">
          {/* Mobile account selector */}
          <div className="md:hidden">
            <Select
              aria-label="Selecionar conta"
              className="w-full"
              value={selected}
              onChange={(e) => setSelected(e.target.value)}
            >
              <option value={ALL_ACCOUNTS}>Todas as contas</option>
              {accountSummaries.map((a) => (
                <option key={a.accountId} value={a.accountId}>
                  {a.label}
                </option>
              ))}
            </Select>
          </div>

          <ErrorBanner errors={errors} />

          {summary ? (
            <SummaryCards summary={summary} account={selectedAccountSummary} />
          ) : summaryQuery.isError ? null : (
            <SummaryCardsSkeleton />
          )}

          <Card>
            <CardHeader>
              <CardTitle>Posições abertas</CardTitle>
            </CardHeader>
            <CardContent>
              {positionsLoading ? (
                <OpenPositionsTableSkeleton />
              ) : (
                <OpenPositionsTable
                  positions={positions}
                  showAccount={showAccountColumn}
                  accountIds={enabledIds}
                  onSelect={setSelectedPosition}
                />
              )}
            </CardContent>
          </Card>

          <div className="grid gap-3 xl:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle>Wallet</CardTitle>
              </CardHeader>
              <CardContent>
                {walletLoading ? (
                  <WalletTableSkeleton />
                ) : (
                  <WalletTable
                    assets={walletAssets}
                    showAccount={showAccountColumn}
                  />
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="pb-0">
                <Tabs defaultValue="history">
                  <div className="flex items-center justify-between">
                    <CardTitle>Histórico</CardTitle>
                    <TabsList>
                      <TabsTrigger value="history">Posições</TabsTrigger>
                      <TabsTrigger value="orders">Ordens abertas</TabsTrigger>
                    </TabsList>
                  </div>
                  <TabsContent value="history">
                    <HistoryPositionsTable
                      positions={historyPositions}
                      showAccount={showAccountColumn}
                      onSelect={setSelectedPosition}
                    />
                  </TabsContent>
                  <TabsContent value="orders">
                    <OrdersTable
                      orders={openOrders}
                      showAccount={showAccountColumn}
                    />
                  </TabsContent>
                </Tabs>
              </CardHeader>
              <CardContent />
            </Card>
          </div>
        </main>
      </div>

      <PositionDetailDrawer
        position={selectedPosition}
        onClose={() => setSelectedPosition(null)}
      />
    </div>
  );
}
