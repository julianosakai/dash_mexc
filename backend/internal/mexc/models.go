// Package mexc contains a strictly read-only client for the official MEXC
// spot (V3) and futures/contract (V1) REST APIs, plus a mock implementation
// used for local development without touching the real exchange.
package mexc

import (
	"context"
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

const (
	MarketSpot    = "spot"
	MarketFutures = "futures"
)

// Credentials holds one MEXC API key pair. The secret is never serialized:
// both fields are excluded from JSON and the Stringer is redacted so that
// accidental logging cannot leak key material.
type Credentials struct {
	AccessKey string `json:"-" yaml:"-"`
	SecretKey string `json:"-" yaml:"-"`
}

func (c Credentials) Empty() bool { return c.AccessKey == "" || c.SecretKey == "" }

func (c Credentials) String() string   { return "mexc.Credentials(redacted)" }
func (c Credentials) GoString() string { return c.String() }

// MarshalJSON makes sure a Credentials value embedded anywhere serializes to
// an empty object instead of leaking keys.
func (c Credentials) MarshalJSON() ([]byte, error) { return []byte("{}"), nil }

// ---------------------------------------------------------------------------
// Spot V3 raw models (https://api.mexc.com)
// ---------------------------------------------------------------------------

type SpotAccount struct {
	Balances []SpotBalance `json:"balances"`
}

type SpotBalance struct {
	Asset  string          `json:"asset"`
	Free   decimal.Decimal `json:"free"`
	Locked decimal.Decimal `json:"locked"`
}

type SpotOrder struct {
	Symbol      string          `json:"symbol"`
	OrderID     string          `json:"orderId"`
	Price       decimal.Decimal `json:"price"`
	OrigQty     decimal.Decimal `json:"origQty"`
	ExecutedQty decimal.Decimal `json:"executedQty"`
	Status      string          `json:"status"`
	Type        string          `json:"type"`
	Side        string          `json:"side"`
	Time        int64           `json:"time"`
	UpdateTime  int64           `json:"updateTime"`
}

type SpotTrade struct {
	Symbol          string          `json:"symbol"`
	ID              string          `json:"id"`
	OrderID         string          `json:"orderId"`
	Price           decimal.Decimal `json:"price"`
	Qty             decimal.Decimal `json:"qty"`
	QuoteQty        decimal.Decimal `json:"quoteQty"`
	Commission      decimal.Decimal `json:"commission"`
	CommissionAsset string          `json:"commissionAsset"`
	Time            int64           `json:"time"`
	IsBuyer         bool            `json:"isBuyer"`
	IsMaker         bool            `json:"isMaker"`
}

// ---------------------------------------------------------------------------
// Futures (contract) V1 raw models (https://contract.mexc.com)
// ---------------------------------------------------------------------------

// futuresEnvelope is the standard wrapper of every contract API response.
type futuresEnvelope struct {
	Success bool            `json:"success"`
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type FuturesAsset struct {
	Currency         string          `json:"currency"`
	PositionMargin   decimal.Decimal `json:"positionMargin"`
	AvailableBalance decimal.Decimal `json:"availableBalance"`
	CashBalance      decimal.Decimal `json:"cashBalance"`
	FrozenBalance    decimal.Decimal `json:"frozenBalance"`
	Equity           decimal.Decimal `json:"equity"`
	Unrealized       decimal.Decimal `json:"unrealized"`
}

// Position type/state enums as documented by MEXC.
const (
	FuturesPositionTypeLong  = 1
	FuturesPositionTypeShort = 2

	FuturesPositionStateHolding     = 1
	FuturesPositionStateAutoHolding = 2
	FuturesPositionStateClosed      = 3
)

type FuturesPosition struct {
	PositionID     int64           `json:"positionId"`
	Symbol         string          `json:"symbol"`
	PositionType   int             `json:"positionType"`
	OpenType       int             `json:"openType"`
	State          int             `json:"state"`
	HoldVol        decimal.Decimal `json:"holdVol"`
	FrozenVol      decimal.Decimal `json:"frozenVol"`
	CloseVol       decimal.Decimal `json:"closeVol"`
	HoldAvgPrice   decimal.Decimal `json:"holdAvgPrice"`
	OpenAvgPrice   decimal.Decimal `json:"openAvgPrice"`
	CloseAvgPrice  decimal.Decimal `json:"closeAvgPrice"`
	LiquidatePrice decimal.Decimal `json:"liquidatePrice"`
	Oim            decimal.Decimal `json:"oim"`
	Im             decimal.Decimal `json:"im"`
	HoldFee        decimal.Decimal `json:"holdFee"`
	Realised       decimal.Decimal `json:"realised"`
	Leverage       decimal.Decimal `json:"leverage"`
	CreateTime     int64           `json:"createTime"`
	UpdateTime     int64           `json:"updateTime"`
}

type FuturesOrder struct {
	OrderID      json.Number     `json:"orderId"`
	Symbol       string          `json:"symbol"`
	PositionID   int64           `json:"positionId"`
	Price        decimal.Decimal `json:"price"`
	Vol          decimal.Decimal `json:"vol"`
	DealVol      decimal.Decimal `json:"dealVol"`
	DealAvgPrice decimal.Decimal `json:"dealAvgPrice"`
	Side         int             `json:"side"`
	OrderType    int             `json:"orderType"`
	Leverage     decimal.Decimal `json:"leverage"`
	State        int             `json:"state"`
	Category     int             `json:"category"`
	CreateTime   int64           `json:"createTime"`
	UpdateTime   int64           `json:"updateTime"`
}

// FuturesStopOrder represents an entry of the TP/SL (stoporder) list.
type FuturesStopOrder struct {
	ID              int64           `json:"id"`
	Symbol          string          `json:"symbol"`
	PositionID      int64           `json:"positionId"`
	StopLossPrice   decimal.Decimal `json:"stopLossPrice"`
	TakeProfitPrice decimal.Decimal `json:"takeProfitPrice"`
	State           int             `json:"state"`
	CreateTime      int64           `json:"createTime"`
	UpdateTime      int64           `json:"updateTime"`
}

type FuturesTicker struct {
	Symbol      string          `json:"symbol"`
	LastPrice   decimal.Decimal `json:"lastPrice"`
	FairPrice   decimal.Decimal `json:"fairPrice"`
	IndexPrice  decimal.Decimal `json:"indexPrice"`
	FundingRate decimal.Decimal `json:"fundingRate"`
	Timestamp   int64           `json:"timestamp"`
}

type ContractDetail struct {
	Symbol       string          `json:"symbol"`
	ContractSize decimal.Decimal `json:"contractSize"`
	PriceScale   int             `json:"priceScale"`
	VolScale     int             `json:"volScale"`
	MaxLeverage  decimal.Decimal `json:"maxLeverage"`
}

// ---------------------------------------------------------------------------
// Normalized market data shared by spot and futures
// ---------------------------------------------------------------------------

// Kline is a single candle, normalized across spot and futures endpoints.
type Kline struct {
	OpenTime int64 // unix milliseconds
	Open     decimal.Decimal
	High     decimal.Decimal
	Low      decimal.Decimal
	Close    decimal.Decimal
	Volume   decimal.Decimal
}

// ---------------------------------------------------------------------------
// Provider: the read-only surface the rest of the app is allowed to use.
// Implemented by LiveProvider (real MEXC) and MockProvider (fake data).
// There are intentionally NO write methods on this interface.
// ---------------------------------------------------------------------------

type Provider interface {
	// Spot (signed)
	SpotBalances(ctx context.Context, creds Credentials) ([]SpotBalance, error)
	SpotOpenOrders(ctx context.Context, creds Credentials, symbol string) ([]SpotOrder, error)
	SpotOrderHistory(ctx context.Context, creds Credentials, symbol string, limit int) ([]SpotOrder, error)

	// Futures (signed)
	FuturesAssets(ctx context.Context, creds Credentials) ([]FuturesAsset, error)
	FuturesOpenPositions(ctx context.Context, creds Credentials) ([]FuturesPosition, error)
	FuturesHistoryPositions(ctx context.Context, creds Credentials, limit int) ([]FuturesPosition, error)
	FuturesOpenOrders(ctx context.Context, creds Credentials) ([]FuturesOrder, error)
	FuturesHistoryOrders(ctx context.Context, creds Credentials, limit int) ([]FuturesOrder, error)
	FuturesStopOrders(ctx context.Context, creds Credentials, finished bool) ([]FuturesStopOrder, error)

	// Public market data
	SpotPrice(ctx context.Context, symbol string) (decimal.Decimal, error)
	FuturesTicker(ctx context.Context, symbol string) (*FuturesTicker, error)
	ContractSize(ctx context.Context, symbol string) (decimal.Decimal, error)
	// Klines returns up to limit candles ending at end (zero time = now).
	Klines(ctx context.Context, market, symbol, interval string, limit int, end time.Time) ([]Kline, error)
}
