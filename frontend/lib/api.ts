import type {
  AccountInfo,
  DashboardSummary,
  MarketKlines,
  OrdersResult,
  Position,
  PositionChart,
  PositionsResult,
  WalletResult,
} from "./types";

const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { Accept: "application/json" },
  });
  if (!res.ok) {
    let code = "request_failed";
    let message = `HTTP ${res.status}`;
    try {
      const body = (await res.json()) as { error?: string; message?: string };
      code = body.error ?? code;
      message = body.message ?? message;
    } catch {
      // non-JSON error body; keep defaults
    }
    throw new ApiError(res.status, code, message);
  }
  return (await res.json()) as T;
}

export const api = {
  accounts: () =>
    getJSON<{ accounts: AccountInfo[] }>("/api/accounts").then(
      (r) => r.accounts,
    ),
  summary: () => getJSON<DashboardSummary>("/api/dashboard/summary"),
  wallet: (accountId: string) =>
    getJSON<WalletResult>(`/api/accounts/${accountId}/wallet`),
  openPositions: (accountId: string) =>
    getJSON<PositionsResult>(`/api/accounts/${accountId}/positions/open`),
  historyPositions: (accountId: string, limit = 50) =>
    getJSON<PositionsResult>(
      `/api/accounts/${accountId}/positions/history?limit=${limit}`,
    ),
  openOrders: (accountId: string) =>
    getJSON<OrdersResult>(`/api/accounts/${accountId}/orders/open`),
  orderHistory: (accountId: string, symbol = "") =>
    getJSON<OrdersResult>(
      `/api/accounts/${accountId}/orders/history${symbol ? `?symbol=${encodeURIComponent(symbol)}` : ""}`,
    ),
  position: (accountId: string, positionId: string) =>
    getJSON<Position>(`/api/accounts/${accountId}/position/${positionId}`),
  positionChart: (
    accountId: string,
    positionId: string,
    interval = "15m",
    limit = 300,
  ) =>
    getJSON<PositionChart>(
      `/api/accounts/${accountId}/position/${positionId}/chart?interval=${interval}&limit=${limit}`,
    ),
  marketKlines: (
    symbol: string,
    market: "spot" | "futures",
    interval = "15m",
    limit = 300,
  ) =>
    getJSON<MarketKlines>(
      `/api/market/${encodeURIComponent(symbol)}/klines?market=${market}&interval=${interval}&limit=${limit}`,
    ),
};
