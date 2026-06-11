// Types mirroring the backend DTOs. All monetary/decimal values arrive as
// strings to preserve precision and must be parsed for display only.

export type Market = "spot" | "futures";
export type Side = "LONG" | "SHORT" | "UNKNOWN";
export type PositionStatus = "OPEN" | "CLOSED" | "UNKNOWN";

export interface AccountInfo {
  id: string;
  label: string;
  type: "main" | "subaccount";
  markets: Market[];
  enabled: boolean;
  disabledReason?: string;
}

export interface AccountSummary {
  accountId: string;
  label: string;
  enabled: boolean;
  spotEquityUSDT: string;
  futuresEquityUSDT: string;
  totalEquityUSDT: string;
  unrealizedPnLUSDT: string;
  openPositions: number;
  riskLevel: "LOW" | "MEDIUM" | "HIGH" | "UNKNOWN";
  lastSync: string;
  errors: string[];
}

export interface DashboardSummary {
  totalEquityUSDT: string;
  spotEquityUSDT: string;
  futuresEquityUSDT: string;
  unrealizedPnLUSDT: string;
  openPositions: number;
  biggestOpenLossUSDT?: string;
  biggestOpenGainUSDT?: string;
  longExposureUSDT: string;
  shortExposureUSDT: string;
  accountsWithErrors: number;
  lastSync: string;
  accounts: AccountSummary[];
}

export interface WalletAsset {
  accountId: string;
  market: Market;
  asset: string;
  free: string;
  locked: string;
  total: string;
  usdtValue: string;
}

export interface WalletResult {
  accountId: string;
  assets: WalletAsset[];
  errors: string[];
}

export interface Position {
  id: string;
  accountId: string;
  market: Market;
  symbol: string;
  side: Side;
  size: string;
  entryPrice: string;
  markPrice: string;
  liquidationPrice: string;
  stopLossPrice?: string;
  takeProfitPrice?: string;
  exitPrice?: string;
  leverage: string;
  margin: string;
  notionalUSDT: string;
  unrealizedPnl: string;
  realizedPnl?: string;
  roe: string;
  fundingRate?: string;
  openTime?: string;
  closeTime?: string;
  status: PositionStatus;
}

export interface PositionsResult {
  accountId: string;
  positions: Position[];
  errors: string[];
}

export interface Order {
  id: string;
  accountId: string;
  market: Market;
  symbol: string;
  side: string;
  type: string;
  price: string;
  quantity: string;
  filledQuantity: string;
  avgPrice: string;
  leverage: string;
  status: string;
  createdAt?: string;
  updatedAt?: string;
}

export interface OrdersResult {
  accountId: string;
  orders: Order[];
  errors: string[];
}

export interface ChartPoint {
  time: number; // unix ms
  open: string;
  high: string;
  low: string;
  close: string;
  volume: string;
  rsi14?: string;
  ema20?: string;
  ema50?: string;
}

export interface ChartIndicators {
  rsi14?: string;
  ema20?: string;
  ema50?: string;
  changeSinceEntryPct?: string;
  distanceToSLPct?: string;
  distanceToTPPct?: string;
  riskReward?: string;
}

export interface PositionChart {
  accountId: string;
  positionId: string;
  symbol: string;
  market: Market;
  interval: string;
  side: Side;
  status: PositionStatus;
  points: ChartPoint[];
  entryPrice: string;
  stopLossPrice?: string;
  takeProfitPrice?: string;
  exitPrice?: string;
  currentPrice?: string;
  openTime?: string;
  closeTime?: string;
  indicators: ChartIndicators;
}

export interface MarketKlines {
  symbol: string;
  market: Market;
  interval: string;
  points: ChartPoint[];
}
