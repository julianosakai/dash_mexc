package portfolio

import (
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	"github.com/julianosakai/dash_mexc/backend/internal/mexc"
)

// NormalizeSpotBalance converts a raw spot balance into a WalletAsset valued
// in USDT at the given price (1 for stablecoins).
func NormalizeSpotBalance(accountID string, b mexc.SpotBalance, price decimal.Decimal) WalletAsset {
	total := b.Free.Add(b.Locked)
	return WalletAsset{
		AccountID: accountID,
		Market:    mexc.MarketSpot,
		Asset:     b.Asset,
		Free:      b.Free,
		Locked:    b.Locked,
		Total:     total,
		UsdtValue: total.Mul(price).Round(2),
	}
}

// NormalizeFuturesAsset converts a raw futures asset. Equity is used as the
// USDT value (futures wallets here are USDT-margined).
func NormalizeFuturesAsset(accountID string, a mexc.FuturesAsset) WalletAsset {
	locked := a.PositionMargin.Add(a.FrozenBalance)
	return WalletAsset{
		AccountID: accountID,
		Market:    mexc.MarketFutures,
		Asset:     a.Currency,
		Free:      a.AvailableBalance,
		Locked:    locked,
		Total:     a.Equity,
		UsdtValue: a.Equity.Round(2),
	}
}

// PositionContext carries the extra data needed to normalize one position.
type PositionContext struct {
	StopOrders   []mexc.FuturesStopOrder
	MarkPrice    decimal.Decimal
	ContractSize decimal.Decimal
	FundingRate  *decimal.Decimal
}

// NormalizeFuturesPosition converts a raw contract position into the internal
// Position model, attaching SL/TP from the stop order list and computing
// size, notional, unrealized PnL and ROE.
func NormalizeFuturesPosition(accountID string, p mexc.FuturesPosition, pctx PositionContext) Position {
	cs := pctx.ContractSize
	if cs.IsZero() {
		cs = decimal.NewFromInt(1)
	}

	vol := p.HoldVol
	if vol.IsZero() && !p.CloseVol.IsZero() {
		vol = p.CloseVol
	}
	size := vol.Mul(cs)

	entry := p.OpenAvgPrice
	if entry.IsZero() {
		entry = p.HoldAvgPrice
	}

	side := StatusUnknown
	switch p.PositionType {
	case mexc.FuturesPositionTypeLong:
		side = SideLong
	case mexc.FuturesPositionTypeShort:
		side = SideShort
	}

	status := StatusUnknown
	switch p.State {
	case mexc.FuturesPositionStateHolding, mexc.FuturesPositionStateAutoHolding:
		status = StatusOpen
	case mexc.FuturesPositionStateClosed:
		status = StatusClosed
	}

	pos := Position{
		ID:               strconv.FormatInt(p.PositionID, 10),
		AccountID:        accountID,
		Market:           mexc.MarketFutures,
		Symbol:           p.Symbol,
		Side:             side,
		Size:             size,
		EntryPrice:       entry,
		LiquidationPrice: p.LiquidatePrice,
		Leverage:         p.Leverage,
		Margin:           p.Im,
		Status:           status,
	}
	if p.CreateTime > 0 {
		t := time.UnixMilli(p.CreateTime).UTC()
		pos.OpenTime = &t
	}

	if status == StatusClosed {
		if !p.CloseAvgPrice.IsZero() {
			exit := p.CloseAvgPrice
			pos.ExitPrice = &exit
		}
		realized := p.Realised
		pos.RealizedPnL = &realized
		if p.UpdateTime > 0 {
			t := time.UnixMilli(p.UpdateTime).UTC()
			pos.CloseTime = &t
		}
		pos.NotionalUSDT = size.Mul(entry).Round(2)
		if !p.Im.IsZero() {
			pos.ROE = realized.Div(p.Im).Mul(hundred).Round(2)
		}
		return pos
	}

	// Open position: attach SL/TP and compute PnL against the mark price.
	for _, stop := range pctx.StopOrders {
		if stop.PositionID != p.PositionID {
			continue
		}
		if stop.StopLossPrice.IsPositive() {
			sl := stop.StopLossPrice
			pos.StopLossPrice = &sl
		}
		if stop.TakeProfitPrice.IsPositive() {
			tp := stop.TakeProfitPrice
			pos.TakeProfitPrice = &tp
		}
	}
	pos.FundingRate = pctx.FundingRate

	mark := pctx.MarkPrice
	pos.MarkPrice = mark
	refPrice := mark
	if refPrice.IsZero() {
		refPrice = entry
	}
	pos.NotionalUSDT = size.Mul(refPrice).Round(2)

	if !mark.IsZero() && !entry.IsZero() {
		diff := mark.Sub(entry)
		if side == SideShort {
			diff = entry.Sub(mark)
		}
		pos.UnrealizedPnL = diff.Mul(size).Round(2)
		if !p.Im.IsZero() {
			pos.ROE = pos.UnrealizedPnL.Div(p.Im).Mul(hundred).Round(2)
		}
	}
	return pos
}

var futuresOrderSides = map[int]string{
	1: "OPEN_LONG",
	2: "CLOSE_SHORT",
	3: "OPEN_SHORT",
	4: "CLOSE_LONG",
}

var futuresOrderStates = map[int]string{
	1: "NEW",
	2: "OPEN",
	3: "FILLED",
	4: "CANCELED",
	5: "INVALID",
}

var futuresOrderTypes = map[int]string{
	1: "LIMIT",
	2: "POST_ONLY",
	3: "IOC",
	4: "FOK",
	5: "MARKET",
	6: "MARKET_TO_LIMIT",
}

// NormalizeFuturesOrder converts a raw futures order.
func NormalizeFuturesOrder(accountID string, o mexc.FuturesOrder, contractSize decimal.Decimal) Order {
	cs := contractSize
	if cs.IsZero() {
		cs = decimal.NewFromInt(1)
	}
	ord := Order{
		ID:             o.OrderID.String(),
		AccountID:      accountID,
		Market:         mexc.MarketFutures,
		Symbol:         o.Symbol,
		Side:           orDefault(futuresOrderSides[o.Side], StatusUnknown),
		Type:           orDefault(futuresOrderTypes[o.OrderType], StatusUnknown),
		Price:          o.Price,
		Quantity:       o.Vol.Mul(cs),
		FilledQuantity: o.DealVol.Mul(cs),
		AvgPrice:       o.DealAvgPrice,
		Leverage:       o.Leverage,
		Status:         orDefault(futuresOrderStates[o.State], StatusUnknown),
	}
	if o.CreateTime > 0 {
		t := time.UnixMilli(o.CreateTime).UTC()
		ord.CreatedAt = &t
	}
	if o.UpdateTime > 0 {
		t := time.UnixMilli(o.UpdateTime).UTC()
		ord.UpdatedAt = &t
	}
	return ord
}

// NormalizeSpotOrder converts a raw spot order.
func NormalizeSpotOrder(accountID string, o mexc.SpotOrder) Order {
	ord := Order{
		ID:             o.OrderID,
		AccountID:      accountID,
		Market:         mexc.MarketSpot,
		Symbol:         o.Symbol,
		Side:           o.Side,
		Type:           o.Type,
		Price:          o.Price,
		Quantity:       o.OrigQty,
		FilledQuantity: o.ExecutedQty,
		Status:         o.Status,
	}
	if o.Time > 0 {
		t := time.UnixMilli(o.Time).UTC()
		ord.CreatedAt = &t
	}
	if o.UpdateTime > 0 {
		t := time.UnixMilli(o.UpdateTime).UTC()
		ord.UpdatedAt = &t
	}
	return ord
}

// KlinesToChartPoints converts raw candles into chart points (indicators are
// applied separately).
func KlinesToChartPoints(klines []mexc.Kline) []ChartPoint {
	points := make([]ChartPoint, len(klines))
	for i, k := range klines {
		points[i] = ChartPoint{
			Time:   k.OpenTime,
			Open:   k.Open,
			High:   k.High,
			Low:    k.Low,
			Close:  k.Close,
			Volume: k.Volume,
		}
	}
	return points
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
