// Package portfolio normalizes raw MEXC data into the internal read models
// served by the API, and computes indicators and aggregated metrics.
package portfolio

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	SideLong  = "LONG"
	SideShort = "SHORT"

	StatusOpen    = "OPEN"
	StatusClosed  = "CLOSED"
	StatusUnknown = "UNKNOWN"

	RiskLow    = "LOW"
	RiskMedium = "MEDIUM"
	RiskHigh   = "HIGH"
)

type AccountInfo struct {
	ID             string   `json:"id"`
	Label          string   `json:"label"`
	Type           string   `json:"type"`
	Markets        []string `json:"markets"`
	Enabled        bool     `json:"enabled"`
	DisabledReason string   `json:"disabledReason,omitempty"`
}

type AccountSummary struct {
	AccountID         string          `json:"accountId"`
	Label             string          `json:"label"`
	Enabled           bool            `json:"enabled"`
	SpotEquityUSDT    decimal.Decimal `json:"spotEquityUSDT"`
	FuturesEquityUSDT decimal.Decimal `json:"futuresEquityUSDT"`
	TotalEquityUSDT   decimal.Decimal `json:"totalEquityUSDT"`
	UnrealizedPnLUSDT decimal.Decimal `json:"unrealizedPnLUSDT"`
	OpenPositions     int             `json:"openPositions"`
	RiskLevel         string          `json:"riskLevel"`
	LastSync          time.Time       `json:"lastSync"`
	Errors            []string        `json:"errors"`
}

type DashboardSummary struct {
	TotalEquityUSDT     decimal.Decimal  `json:"totalEquityUSDT"`
	SpotEquityUSDT      decimal.Decimal  `json:"spotEquityUSDT"`
	FuturesEquityUSDT   decimal.Decimal  `json:"futuresEquityUSDT"`
	UnrealizedPnLUSDT   decimal.Decimal  `json:"unrealizedPnLUSDT"`
	OpenPositions       int              `json:"openPositions"`
	BiggestOpenLossUSDT *decimal.Decimal `json:"biggestOpenLossUSDT,omitempty"`
	BiggestOpenGainUSDT *decimal.Decimal `json:"biggestOpenGainUSDT,omitempty"`
	LongExposureUSDT    decimal.Decimal  `json:"longExposureUSDT"`
	ShortExposureUSDT   decimal.Decimal  `json:"shortExposureUSDT"`
	AccountsWithErrors  int              `json:"accountsWithErrors"`
	LastSync            time.Time        `json:"lastSync"`
	Accounts            []AccountSummary `json:"accounts"`
}

type WalletAsset struct {
	AccountID string          `json:"accountId"`
	Market    string          `json:"market"`
	Asset     string          `json:"asset"`
	Free      decimal.Decimal `json:"free"`
	Locked    decimal.Decimal `json:"locked"`
	Total     decimal.Decimal `json:"total"`
	UsdtValue decimal.Decimal `json:"usdtValue"`
}

type Position struct {
	ID               string           `json:"id"`
	AccountID        string           `json:"accountId"`
	Market           string           `json:"market"`
	Symbol           string           `json:"symbol"`
	Side             string           `json:"side"`
	Size             decimal.Decimal  `json:"size"`
	EntryPrice       decimal.Decimal  `json:"entryPrice"`
	MarkPrice        decimal.Decimal  `json:"markPrice"`
	LiquidationPrice decimal.Decimal  `json:"liquidationPrice"`
	StopLossPrice    *decimal.Decimal `json:"stopLossPrice,omitempty"`
	TakeProfitPrice  *decimal.Decimal `json:"takeProfitPrice,omitempty"`
	ExitPrice        *decimal.Decimal `json:"exitPrice,omitempty"`
	Leverage         decimal.Decimal  `json:"leverage"`
	Margin           decimal.Decimal  `json:"margin"`
	NotionalUSDT     decimal.Decimal  `json:"notionalUSDT"`
	UnrealizedPnL    decimal.Decimal  `json:"unrealizedPnl"`
	RealizedPnL      *decimal.Decimal `json:"realizedPnl,omitempty"`
	ROE              decimal.Decimal  `json:"roe"`
	FundingRate      *decimal.Decimal `json:"fundingRate,omitempty"`
	OpenTime         *time.Time       `json:"openTime,omitempty"`
	CloseTime        *time.Time       `json:"closeTime,omitempty"`
	Status           string           `json:"status"`
}

type Order struct {
	ID             string          `json:"id"`
	AccountID      string          `json:"accountId"`
	Market         string          `json:"market"`
	Symbol         string          `json:"symbol"`
	Side           string          `json:"side"`
	Type           string          `json:"type"`
	Price          decimal.Decimal `json:"price"`
	Quantity       decimal.Decimal `json:"quantity"`
	FilledQuantity decimal.Decimal `json:"filledQuantity"`
	AvgPrice       decimal.Decimal `json:"avgPrice"`
	Leverage       decimal.Decimal `json:"leverage"`
	Status         string          `json:"status"`
	CreatedAt      *time.Time      `json:"createdAt,omitempty"`
	UpdatedAt      *time.Time      `json:"updatedAt,omitempty"`
}

type ChartPoint struct {
	Time   int64            `json:"time"` // unix milliseconds
	Open   decimal.Decimal  `json:"open"`
	High   decimal.Decimal  `json:"high"`
	Low    decimal.Decimal  `json:"low"`
	Close  decimal.Decimal  `json:"close"`
	Volume decimal.Decimal  `json:"volume"`
	RSI14  *decimal.Decimal `json:"rsi14,omitempty"`
	EMA20  *decimal.Decimal `json:"ema20,omitempty"`
	EMA50  *decimal.Decimal `json:"ema50,omitempty"`
}

// ChartIndicators summarizes the latest indicator values plus position-aware
// metrics (distance to SL/TP, risk-reward, change since entry).
type ChartIndicators struct {
	RSI14               *decimal.Decimal `json:"rsi14,omitempty"`
	EMA20               *decimal.Decimal `json:"ema20,omitempty"`
	EMA50               *decimal.Decimal `json:"ema50,omitempty"`
	ChangeSinceEntryPct *decimal.Decimal `json:"changeSinceEntryPct,omitempty"`
	DistanceToSLPct     *decimal.Decimal `json:"distanceToSLPct,omitempty"`
	DistanceToTPPct     *decimal.Decimal `json:"distanceToTPPct,omitempty"`
	RiskReward          *decimal.Decimal `json:"riskReward,omitempty"`
}

type PositionChart struct {
	AccountID       string           `json:"accountId"`
	PositionID      string           `json:"positionId"`
	Symbol          string           `json:"symbol"`
	Market          string           `json:"market"`
	Interval        string           `json:"interval"`
	Side            string           `json:"side"`
	Status          string           `json:"status"`
	Points          []ChartPoint     `json:"points"`
	EntryPrice      decimal.Decimal  `json:"entryPrice"`
	StopLossPrice   *decimal.Decimal `json:"stopLossPrice,omitempty"`
	TakeProfitPrice *decimal.Decimal `json:"takeProfitPrice,omitempty"`
	ExitPrice       *decimal.Decimal `json:"exitPrice,omitempty"`
	CurrentPrice    *decimal.Decimal `json:"currentPrice,omitempty"`
	OpenTime        *time.Time       `json:"openTime,omitempty"`
	CloseTime       *time.Time       `json:"closeTime,omitempty"`
	Indicators      ChartIndicators  `json:"indicators"`
}
