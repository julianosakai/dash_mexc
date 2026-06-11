package mexc

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"time"

	"github.com/shopspring/decimal"
)

// MockProvider implements Provider with deterministic fake data so the whole
// dashboard works locally without ever calling MEXC. In mock mode the
// Credentials.AccessKey carries the account id, which selects the dataset.
type MockProvider struct {
	now func() time.Time
}

var _ Provider = (*MockProvider)(nil)

func NewMockProvider() *MockProvider {
	return &MockProvider{now: time.Now}
}

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

var mockSpotPrices = map[string]decimal.Decimal{
	"BTCUSDT": d("104655.10"),
	"ETHUSDT": d("3845.70"),
	"SOLUSDT": d("209.90"),
	"MXUSDT":  d("2.45"),
}

var mockFuturesPrices = map[string]decimal.Decimal{
	"BTC_USDT": d("104650.50"),
	"ETH_USDT": d("3846.20"),
	"SOL_USDT": d("209.85"),
}

var mockFundingRates = map[string]decimal.Decimal{
	"BTC_USDT": d("0.00012"),
	"ETH_USDT": d("0.00008"),
	"SOL_USDT": d("-0.00035"),
}

var mockContractSizes = map[string]decimal.Decimal{
	"BTC_USDT": d("0.0001"),
	"ETH_USDT": d("0.01"),
	"SOL_USDT": d("0.1"),
}

var mockTrends = map[string]float64{
	"BTC_USDT": 0.00012, "BTCUSDT": 0.00012,
	"ETH_USDT": 0.00008, "ETHUSDT": 0.00008,
	"SOL_USDT": -0.00020, "SOLUSDT": -0.00020,
	"MXUSDT": 0.00002,
}

func (m *MockProvider) ago(dur time.Duration) int64 { return m.now().Add(-dur).UnixMilli() }

type mockAccountData struct {
	spotBalances      []SpotBalance
	futuresAssets     []FuturesAsset
	openPositions     []FuturesPosition
	historyPositions  []FuturesPosition
	stopOrders        []FuturesStopOrder
	spotOpenOrders    []SpotOrder
	spotHistoryOrders []SpotOrder
	futOpenOrders     []FuturesOrder
	futHistoryOrders  []FuturesOrder
}

// data builds the dataset for one account. Times are relative to now so the
// dashboard always looks "alive".
func (m *MockProvider) data(creds Credentials) mockAccountData {
	h := time.Hour
	day := 24 * h
	switch creds.AccessKey {
	case "main":
		return mockAccountData{
			spotBalances: []SpotBalance{
				{Asset: "BTC", Free: d("0.4"), Locked: d("0.02")},
				{Asset: "ETH", Free: d("5.5"), Locked: d("0")},
				{Asset: "USDT", Free: d("12450.75"), Locked: d("300")},
				{Asset: "MX", Free: d("1500"), Locked: d("0")},
			},
			futuresAssets: []FuturesAsset{{
				Currency: "USDT", PositionMargin: d("8296"), AvailableBalance: d("5183.80"),
				FrozenBalance: d("0"), CashBalance: d("13479.80"), Equity: d("14500.00"), Unrealized: d("1020.20"),
			}},
			openPositions: []FuturesPosition{
				{PositionID: 1001, Symbol: "BTC_USDT", PositionType: 1, OpenType: 2, State: 1,
					HoldVol: d("5000"), HoldAvgPrice: d("103200"), OpenAvgPrice: d("103200"),
					LiquidatePrice: d("93800"), Im: d("5160"), Oim: d("5160"), Leverage: d("10"),
					CreateTime: m.ago(72 * h), UpdateTime: m.ago(2 * h)},
				{PositionID: 1002, Symbol: "ETH_USDT", PositionType: 2, OpenType: 1, State: 1,
					HoldVol: d("400"), HoldAvgPrice: d("3920"), OpenAvgPrice: d("3920"),
					LiquidatePrice: d("4690.50"), Im: d("3136"), Oim: d("3136"), Leverage: d("5"),
					CreateTime: m.ago(26 * h), UpdateTime: m.ago(1 * h)},
			},
			historyPositions: []FuturesPosition{
				{PositionID: 2001, Symbol: "BTC_USDT", PositionType: 1, State: 3,
					HoldVol: d("0"), CloseVol: d("3000"), OpenAvgPrice: d("98400"), CloseAvgPrice: d("103900"),
					Realised: d("1650"), Leverage: d("10"), Im: d("2952"),
					CreateTime: m.ago(6 * day), UpdateTime: m.ago(2 * day)},
				{PositionID: 2002, Symbol: "ETH_USDT", PositionType: 2, State: 3,
					HoldVol: d("0"), CloseVol: d("500"), OpenAvgPrice: d("4010"), CloseAvgPrice: d("3870"),
					Realised: d("700"), Leverage: d("5"), Im: d("4010"),
					CreateTime: m.ago(7 * day), UpdateTime: m.ago(5 * day)},
				{PositionID: 2003, Symbol: "SOL_USDT", PositionType: 1, State: 3,
					HoldVol: d("0"), CloseVol: d("800"), OpenAvgPrice: d("231.50"), CloseAvgPrice: d("224.80"),
					Realised: d("-536"), Leverage: d("8"), Im: d("2315"),
					CreateTime: m.ago(10 * day), UpdateTime: m.ago(8 * day)},
				{PositionID: 2004, Symbol: "BTC_USDT", PositionType: 1, State: 3,
					HoldVol: d("0"), CloseVol: d("1500"), OpenAvgPrice: d("101300"), CloseAvgPrice: d("99950"),
					Realised: d("-202.50"), Leverage: d("15"), Im: d("1013"),
					CreateTime: m.ago(13 * day), UpdateTime: m.ago(12 * day)},
			},
			stopOrders: []FuturesStopOrder{
				{ID: 9001, Symbol: "BTC_USDT", PositionID: 1001, StopLossPrice: d("99800"), TakeProfitPrice: d("112000"), State: 1, CreateTime: m.ago(72 * h)},
				{ID: 9002, Symbol: "ETH_USDT", PositionID: 1002, StopLossPrice: d("4150"), TakeProfitPrice: d("3500"), State: 1, CreateTime: m.ago(26 * h)},
			},
			spotOpenOrders: []SpotOrder{
				{Symbol: "BTCUSDT", OrderID: "MOCK-SPOT-1", Price: d("98000"), OrigQty: d("0.1"), ExecutedQty: d("0"),
					Status: "NEW", Type: "LIMIT", Side: "BUY", Time: m.ago(6 * h), UpdateTime: m.ago(6 * h)},
			},
			spotHistoryOrders: []SpotOrder{
				{Symbol: "BTCUSDT", OrderID: "MOCK-SPOT-H1", Price: d("96500"), OrigQty: d("0.2"), ExecutedQty: d("0.2"),
					Status: "FILLED", Type: "LIMIT", Side: "BUY", Time: m.ago(10 * day), UpdateTime: m.ago(10 * day)},
				{Symbol: "ETHUSDT", OrderID: "MOCK-SPOT-H2", Price: d("3450"), OrigQty: d("3"), ExecutedQty: d("3"),
					Status: "FILLED", Type: "LIMIT", Side: "BUY", Time: m.ago(20 * day), UpdateTime: m.ago(20 * day)},
				{Symbol: "BTCUSDT", OrderID: "MOCK-SPOT-H3", Price: d("110000"), OrigQty: d("0.1"), ExecutedQty: d("0"),
					Status: "CANCELED", Type: "LIMIT", Side: "SELL", Time: m.ago(7 * day), UpdateTime: m.ago(7 * day)},
			},
			futOpenOrders: []FuturesOrder{
				{OrderID: "5002", Symbol: "ETH_USDT", Price: d("3700"), Vol: d("200"), DealVol: d("0"),
					Side: 1, OrderType: 1, State: 2, Leverage: d("5"), CreateTime: m.ago(12 * h), UpdateTime: m.ago(12 * h)},
			},
			futHistoryOrders: []FuturesOrder{
				{OrderID: "5101", Symbol: "BTC_USDT", Price: d("103200"), Vol: d("5000"), DealVol: d("5000"), DealAvgPrice: d("103200"),
					Side: 1, OrderType: 5, State: 3, Leverage: d("10"), CreateTime: m.ago(72 * h), UpdateTime: m.ago(72 * h)},
				{OrderID: "5102", Symbol: "ETH_USDT", Price: d("3920"), Vol: d("400"), DealVol: d("400"), DealAvgPrice: d("3920"),
					Side: 3, OrderType: 5, State: 3, Leverage: d("5"), CreateTime: m.ago(26 * h), UpdateTime: m.ago(26 * h)},
			},
		}
	case "sub_scalp_01":
		return mockAccountData{
			spotBalances: []SpotBalance{
				{Asset: "USDT", Free: d("2200"), Locked: d("0")},
				{Asset: "BTC", Free: d("0.05"), Locked: d("0")},
			},
			futuresAssets: []FuturesAsset{{
				Currency: "USDT", PositionMargin: d("4314"), AvailableBalance: d("2100"),
				FrozenBalance: d("0"), CashBalance: d("6414"), Equity: d("6057.90"), Unrealized: d("-356.10"),
			}},
			openPositions: []FuturesPosition{
				{PositionID: 1003, Symbol: "SOL_USDT", PositionType: 1, OpenType: 1, State: 1,
					HoldVol: d("1200"), HoldAvgPrice: d("216.40"), OpenAvgPrice: d("216.40"),
					LiquidatePrice: d("192.30"), Im: d("3246"), Oim: d("3246"), Leverage: d("8"),
					CreateTime: m.ago(9 * h), UpdateTime: m.ago(30 * time.Minute)},
				{PositionID: 1004, Symbol: "BTC_USDT", PositionType: 2, OpenType: 1, State: 1,
					HoldVol: d("2000"), HoldAvgPrice: d("106800"), OpenAvgPrice: d("106800"),
					LiquidatePrice: d("111950"), Im: d("1068"), Oim: d("1068"), Leverage: d("20"),
					CreateTime: m.ago(4 * h), UpdateTime: m.ago(10 * time.Minute)},
			},
			historyPositions: []FuturesPosition{
				{PositionID: 2005, Symbol: "BTC_USDT", PositionType: 2, State: 3,
					HoldVol: d("0"), CloseVol: d("1000"), OpenAvgPrice: d("105900"), CloseAvgPrice: d("104100"),
					Realised: d("180"), Leverage: d("20"), Im: d("529.50"),
					CreateTime: m.ago(30 * h), UpdateTime: m.ago(1 * day)},
				{PositionID: 2006, Symbol: "SOL_USDT", PositionType: 2, State: 3,
					HoldVol: d("0"), CloseVol: d("2000"), OpenAvgPrice: d("218.40"), CloseAvgPrice: d("222.90"),
					Realised: d("-900"), Leverage: d("10"), Im: d("4368"),
					CreateTime: m.ago(4 * day), UpdateTime: m.ago(3 * day)},
				{PositionID: 2007, Symbol: "ETH_USDT", PositionType: 1, State: 3,
					HoldVol: d("0"), CloseVol: d("300"), OpenAvgPrice: d("3705"), CloseAvgPrice: d("3796"),
					Realised: d("273"), Leverage: d("12"), Im: d("926.25"),
					CreateTime: m.ago(8 * day), UpdateTime: m.ago(7 * day)},
				{PositionID: 2008, Symbol: "BTC_USDT", PositionType: 1, State: 3,
					HoldVol: d("0"), CloseVol: d("600"), OpenAvgPrice: d("102750"), CloseAvgPrice: d("101900"),
					Realised: d("-51"), Leverage: d("25"), Im: d("246.60"),
					CreateTime: m.ago(16 * day), UpdateTime: m.ago(15 * day)},
			},
			stopOrders: []FuturesStopOrder{
				{ID: 9003, Symbol: "SOL_USDT", PositionID: 1003, StopLossPrice: d("198"), TakeProfitPrice: d("260"), State: 1, CreateTime: m.ago(9 * h)},
				{ID: 9004, Symbol: "BTC_USDT", PositionID: 1004, StopLossPrice: d("109500"), TakeProfitPrice: d("101000"), State: 1, CreateTime: m.ago(4 * h)},
			},
			spotHistoryOrders: []SpotOrder{
				{Symbol: "BTCUSDT", OrderID: "MOCK-SPOT-H4", Price: d("99800"), OrigQty: d("0.05"), ExecutedQty: d("0.05"),
					Status: "FILLED", Type: "LIMIT", Side: "BUY", Time: m.ago(5 * day), UpdateTime: m.ago(5 * day)},
			},
			futOpenOrders: []FuturesOrder{
				{OrderID: "5001", Symbol: "BTC_USDT", Price: d("107500"), Vol: d("1000"), DealVol: d("0"),
					Side: 3, OrderType: 1, State: 2, Leverage: d("20"), CreateTime: m.ago(3 * h), UpdateTime: m.ago(3 * h)},
			},
			futHistoryOrders: []FuturesOrder{
				{OrderID: "5103", Symbol: "SOL_USDT", Price: d("216.40"), Vol: d("1200"), DealVol: d("1200"), DealAvgPrice: d("216.40"),
					Side: 1, OrderType: 5, State: 3, Leverage: d("8"), CreateTime: m.ago(9 * h), UpdateTime: m.ago(9 * h)},
				{OrderID: "5104", Symbol: "BTC_USDT", Price: d("106800"), Vol: d("2000"), DealVol: d("2000"), DealAvgPrice: d("106800"),
					Side: 3, OrderType: 5, State: 3, Leverage: d("20"), CreateTime: m.ago(4 * h), UpdateTime: m.ago(4 * h)},
				{OrderID: "5105", Symbol: "BTC_USDT", Price: d("104100"), Vol: d("1000"), DealVol: d("1000"), DealAvgPrice: d("104100"),
					Side: 2, OrderType: 5, State: 3, Leverage: d("20"), CreateTime: m.ago(1 * day), UpdateTime: m.ago(1 * day)},
			},
		}
	case "sub_swing_01":
		return mockAccountData{
			spotBalances: []SpotBalance{
				{Asset: "ETH", Free: d("12"), Locked: d("0")},
				{Asset: "MX", Free: d("5000"), Locked: d("0")},
				{Asset: "USDT", Free: d("800"), Locked: d("150")},
			},
			futuresAssets: []FuturesAsset{{
				Currency: "USDT", PositionMargin: d("3008.33"), AvailableBalance: d("1500"),
				FrozenBalance: d("0"), CashBalance: d("4508.33"), Equity: d("5098.83"), Unrealized: d("590.50"),
			}},
			openPositions: []FuturesPosition{
				{PositionID: 1005, Symbol: "ETH_USDT", PositionType: 1, OpenType: 2, State: 1,
					HoldVol: d("250"), HoldAvgPrice: d("3610"), OpenAvgPrice: d("3610"),
					LiquidatePrice: d("2480"), Im: d("3008.33"), Oim: d("3008.33"), Leverage: d("3"),
					CreateTime: m.ago(6 * day), UpdateTime: m.ago(45 * time.Minute)},
			},
			historyPositions: []FuturesPosition{
				{PositionID: 2009, Symbol: "ETH_USDT", PositionType: 1, State: 3,
					HoldVol: d("0"), CloseVol: d("1000"), OpenAvgPrice: d("3320"), CloseAvgPrice: d("3710"),
					Realised: d("3900"), Leverage: d("3"), Im: d("11066.67"),
					CreateTime: m.ago(25 * day), UpdateTime: m.ago(18 * day)},
				{PositionID: 2010, Symbol: "SOL_USDT", PositionType: 1, State: 3,
					HoldVol: d("0"), CloseVol: d("1500"), OpenAvgPrice: d("187.20"), CloseAvgPrice: d("205.60"),
					Realised: d("2760"), Leverage: d("4"), Im: d("7020"),
					CreateTime: m.ago(28 * day), UpdateTime: m.ago(25 * day)},
			},
			stopOrders: []FuturesStopOrder{
				{ID: 9005, Symbol: "ETH_USDT", PositionID: 1005, StopLossPrice: d("0"), TakeProfitPrice: d("4400"), State: 1, CreateTime: m.ago(6 * day)},
			},
			spotOpenOrders: []SpotOrder{
				{Symbol: "ETHUSDT", OrderID: "MOCK-SPOT-2", Price: d("4200"), OrigQty: d("2"), ExecutedQty: d("0"),
					Status: "NEW", Type: "LIMIT", Side: "SELL", Time: m.ago(2 * day), UpdateTime: m.ago(2 * day)},
			},
			spotHistoryOrders: []SpotOrder{
				{Symbol: "ETHUSDT", OrderID: "MOCK-SPOT-H5", Price: d("3380"), OrigQty: d("6"), ExecutedQty: d("6"),
					Status: "FILLED", Type: "LIMIT", Side: "BUY", Time: m.ago(15 * day), UpdateTime: m.ago(15 * day)},
				{Symbol: "MXUSDT", OrderID: "MOCK-SPOT-H6", Price: d("2.05"), OrigQty: d("5000"), ExecutedQty: d("5000"),
					Status: "FILLED", Type: "LIMIT", Side: "BUY", Time: m.ago(30 * day), UpdateTime: m.ago(30 * day)},
			},
			futHistoryOrders: []FuturesOrder{
				{OrderID: "5106", Symbol: "ETH_USDT", Price: d("3610"), Vol: d("250"), DealVol: d("250"), DealAvgPrice: d("3610"),
					Side: 1, OrderType: 5, State: 3, Leverage: d("3"), CreateTime: m.ago(6 * day), UpdateTime: m.ago(6 * day)},
			},
		}
	default:
		return mockAccountData{}
	}
}

func (m *MockProvider) SpotBalances(_ context.Context, creds Credentials) ([]SpotBalance, error) {
	return m.data(creds).spotBalances, nil
}

func (m *MockProvider) SpotOpenOrders(_ context.Context, creds Credentials, symbol string) ([]SpotOrder, error) {
	return filterSpotOrders(m.data(creds).spotOpenOrders, symbol), nil
}

func (m *MockProvider) SpotOrderHistory(_ context.Context, creds Credentials, symbol string, _ int) ([]SpotOrder, error) {
	return filterSpotOrders(m.data(creds).spotHistoryOrders, symbol), nil
}

func filterSpotOrders(orders []SpotOrder, symbol string) []SpotOrder {
	if symbol == "" {
		return orders
	}
	out := make([]SpotOrder, 0, len(orders))
	for _, o := range orders {
		if o.Symbol == symbol {
			out = append(out, o)
		}
	}
	return out
}

func (m *MockProvider) FuturesAssets(_ context.Context, creds Credentials) ([]FuturesAsset, error) {
	return m.data(creds).futuresAssets, nil
}

func (m *MockProvider) FuturesOpenPositions(_ context.Context, creds Credentials) ([]FuturesPosition, error) {
	return m.data(creds).openPositions, nil
}

func (m *MockProvider) FuturesHistoryPositions(_ context.Context, creds Credentials, _ int) ([]FuturesPosition, error) {
	return m.data(creds).historyPositions, nil
}

func (m *MockProvider) FuturesOpenOrders(_ context.Context, creds Credentials) ([]FuturesOrder, error) {
	return m.data(creds).futOpenOrders, nil
}

func (m *MockProvider) FuturesHistoryOrders(_ context.Context, creds Credentials, _ int) ([]FuturesOrder, error) {
	return m.data(creds).futHistoryOrders, nil
}

func (m *MockProvider) FuturesStopOrders(_ context.Context, creds Credentials, finished bool) ([]FuturesStopOrder, error) {
	if finished {
		return nil, nil
	}
	return m.data(creds).stopOrders, nil
}

func (m *MockProvider) SpotPrice(_ context.Context, symbol string) (decimal.Decimal, error) {
	if p, ok := mockSpotPrices[symbol]; ok {
		return p, nil
	}
	return decimal.Zero, fmt.Errorf("mock: unknown spot symbol %q", symbol)
}

func (m *MockProvider) FuturesTicker(_ context.Context, symbol string) (*FuturesTicker, error) {
	p, ok := mockFuturesPrices[symbol]
	if !ok {
		return nil, fmt.Errorf("mock: unknown futures symbol %q", symbol)
	}
	return &FuturesTicker{
		Symbol:      symbol,
		LastPrice:   p,
		FairPrice:   p,
		IndexPrice:  p,
		FundingRate: mockFundingRates[symbol],
		Timestamp:   m.now().UnixMilli(),
	}, nil
}

func (m *MockProvider) ContractSize(_ context.Context, symbol string) (decimal.Decimal, error) {
	if cs, ok := mockContractSizes[symbol]; ok {
		return cs, nil
	}
	return decimal.NewFromInt(1), nil
}

// Klines generates a deterministic pseudo-random walk anchored so the most
// recent candle closes at the current mock price. The noise depends only on
// (symbol, candle time), so overlapping requests return consistent data.
func (m *MockProvider) Klines(_ context.Context, market, symbol, interval string, limit int, end time.Time) ([]Kline, error) {
	step, ok := IntervalDuration(interval)
	if !ok {
		return nil, fmt.Errorf("unsupported interval %q", interval)
	}
	if limit <= 0 {
		limit = 300
	}
	if limit > 1000 {
		limit = 1000
	}
	if end.IsZero() {
		end = m.now()
	}
	endAligned := end.Truncate(step)

	var base decimal.Decimal
	if market == MarketFutures {
		base = mockFuturesPrices[symbol]
	} else {
		base = mockSpotPrices[symbol]
	}
	if base.IsZero() {
		base = decimal.NewFromInt(100)
	}
	anchor, _ := base.Float64()

	closes := make([]float64, limit)
	closes[limit-1] = anchor
	trend := mockTrends[symbol]
	for i := limit - 1; i > 0; i-- {
		t := endAligned.Add(-time.Duration(limit-1-i) * step)
		pct := mockNoise(symbol, t.Unix(), 0)*0.004 + trend
		closes[i-1] = closes[i] / (1 + pct)
	}

	klines := make([]Kline, limit)
	for i := 0; i < limit; i++ {
		t := endAligned.Add(-time.Duration(limit-1-i) * step)
		var open float64
		if i == 0 {
			open = closes[0] / (1 + mockNoise(symbol, t.Unix(), 1)*0.002)
		} else {
			open = closes[i-1]
		}
		c := closes[i]
		hi := math.Max(open, c) * (1 + math.Abs(mockNoise(symbol, t.Unix(), 2))*0.0018)
		lo := math.Min(open, c) * (1 - math.Abs(mockNoise(symbol, t.Unix(), 3))*0.0018)
		vol := anchor / 50 * (0.6 + math.Abs(mockNoise(symbol, t.Unix(), 4)))
		scale := priceScale(anchor)
		klines[i] = Kline{
			OpenTime: t.UnixMilli(),
			Open:     decimal.NewFromFloat(open).Round(scale),
			High:     decimal.NewFromFloat(hi).Round(scale),
			Low:      decimal.NewFromFloat(lo).Round(scale),
			Close:    decimal.NewFromFloat(c).Round(scale),
			Volume:   decimal.NewFromFloat(vol).Round(3),
		}
	}
	return klines, nil
}

// mockNoise maps (symbol, time, salt) to a stable value in [-1, 1].
func mockNoise(symbol string, unix int64, salt int) float64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%d|%d", symbol, unix, salt)
	v := int64(h.Sum64() % 2001)
	return float64(v-1000) / 1000
}

func priceScale(price float64) int32 {
	switch {
	case price >= 1000:
		return 1
	case price >= 100:
		return 2
	case price >= 1:
		return 3
	default:
		return 6
	}
}
