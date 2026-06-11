import type {
  ChartPoint,
  DashboardSummary,
  Position,
} from "@/lib/types";

export const summaryFixture: DashboardSummary = {
  totalEquityUSDT: "115523.90",
  spotEquityUSDT: "89867.17",
  futuresEquityUSDT: "25656.73",
  unrealizedPnLUSDT: "1254.85",
  openPositions: 5,
  biggestOpenLossUSDT: "-786.00",
  biggestOpenGainUSDT: "725.25",
  longExposureUSDT: "87122.75",
  shortExposureUSDT: "36314.90",
  accountsWithErrors: 1,
  lastSync: new Date("2026-06-11T12:00:00Z").toISOString(),
  accounts: [
    {
      accountId: "main",
      label: "Main Account",
      enabled: true,
      spotEquityUSDT: "81532.24",
      futuresEquityUSDT: "14500.00",
      totalEquityUSDT: "96032.24",
      unrealizedPnLUSDT: "1020.45",
      openPositions: 2,
      riskLevel: "MEDIUM",
      lastSync: new Date("2026-06-11T12:00:00Z").toISOString(),
      errors: [],
    },
    {
      accountId: "sub_scalp_01",
      label: "Sub Scalp 01",
      enabled: true,
      spotEquityUSDT: "7432.76",
      futuresEquityUSDT: "6057.90",
      totalEquityUSDT: "13490.66",
      unrealizedPnLUSDT: "-356.10",
      openPositions: 2,
      riskLevel: "HIGH",
      lastSync: new Date("2026-06-11T12:00:00Z").toISOString(),
      errors: ["futures positions failed: rate limit"],
    },
  ],
};

export const positionsFixture: Position[] = [
  {
    id: "1001",
    accountId: "main",
    market: "futures",
    symbol: "BTC_USDT",
    side: "LONG",
    size: "0.5",
    entryPrice: "103200",
    markPrice: "104650.5",
    liquidationPrice: "93800",
    stopLossPrice: "99800",
    takeProfitPrice: "112000",
    leverage: "10",
    margin: "5160",
    notionalUSDT: "52325.25",
    unrealizedPnl: "725.25",
    roe: "14.06",
    openTime: new Date("2026-06-08T03:00:00Z").toISOString(),
    status: "OPEN",
  },
  {
    id: "1003",
    accountId: "sub_scalp_01",
    market: "futures",
    symbol: "SOL_USDT",
    side: "LONG",
    size: "120",
    entryPrice: "216.4",
    markPrice: "209.85",
    liquidationPrice: "192.3",
    stopLossPrice: "198",
    takeProfitPrice: "260",
    leverage: "8",
    margin: "3246",
    notionalUSDT: "25182.00",
    unrealizedPnl: "-786.00",
    roe: "-24.21",
    openTime: new Date("2026-06-10T18:00:00Z").toISOString(),
    status: "OPEN",
  },
  {
    id: "1004",
    accountId: "sub_scalp_01",
    market: "futures",
    symbol: "BTC_USDT",
    side: "SHORT",
    size: "0.2",
    entryPrice: "106800",
    markPrice: "104650.5",
    liquidationPrice: "111950",
    leverage: "20",
    margin: "1068",
    notionalUSDT: "20930.10",
    unrealizedPnl: "429.90",
    roe: "40.25",
    openTime: new Date("2026-06-10T23:00:00Z").toISOString(),
    status: "OPEN",
  },
];

export function chartPointsFixture(n = 80): ChartPoint[] {
  const start = Date.UTC(2026, 5, 10, 0, 0, 0);
  const points: ChartPoint[] = [];
  let price = 103000;
  for (let i = 0; i < n; i++) {
    price += Math.sin(i / 5) * 220 + 18;
    const open = price - 40;
    points.push({
      time: start + i * 15 * 60 * 1000,
      open: open.toFixed(1),
      high: (Math.max(open, price) + 60).toFixed(1),
      low: (Math.min(open, price) - 60).toFixed(1),
      close: price.toFixed(1),
      volume: "1200",
      rsi14: i >= 14 ? (45 + 12 * Math.sin(i / 7)).toFixed(2) : undefined,
      ema20: i >= 19 ? (price - 120).toFixed(1) : undefined,
      ema50: i >= 49 ? (price - 260).toFixed(1) : undefined,
    });
  }
  return points;
}
