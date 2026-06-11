package portfolio

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/julianosakai/dash_mexc/backend/internal/mexc"
)

func dd(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func TestNormalizeFuturesPosition_OpenLong(t *testing.T) {
	raw := mexc.FuturesPosition{
		PositionID:     42,
		Symbol:         "BTC_USDT",
		PositionType:   mexc.FuturesPositionTypeLong,
		State:          mexc.FuturesPositionStateHolding,
		HoldVol:        dd("10"),
		OpenAvgPrice:   dd("100"),
		LiquidatePrice: dd("80"),
		Im:             dd("50"),
		Leverage:       dd("10"),
		CreateTime:     time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC).UnixMilli(),
	}
	stops := []mexc.FuturesStopOrder{
		{ID: 1, PositionID: 42, Symbol: "BTC_USDT", StopLossPrice: dd("90"), TakeProfitPrice: dd("130"), State: 1},
		{ID: 2, PositionID: 99, Symbol: "BTC_USDT", StopLossPrice: dd("1"), TakeProfitPrice: dd("2"), State: 1}, // other position
	}
	fr := dd("0.0001")
	pos := NormalizeFuturesPosition("acc1", raw, PositionContext{
		StopOrders:   stops,
		MarkPrice:    dd("110"),
		ContractSize: dd("0.1"),
		FundingRate:  &fr,
	})

	assert.Equal(t, "42", pos.ID)
	assert.Equal(t, "acc1", pos.AccountID)
	assert.Equal(t, SideLong, pos.Side)
	assert.Equal(t, StatusOpen, pos.Status)
	assert.True(t, pos.Size.Equal(dd("1")), "size = holdVol * contractSize, got %s", pos.Size)
	assert.True(t, pos.EntryPrice.Equal(dd("100")))
	assert.True(t, pos.MarkPrice.Equal(dd("110")))
	// (110-100) * 1 = 10
	assert.True(t, pos.UnrealizedPnL.Equal(dd("10")), "got %s", pos.UnrealizedPnL)
	// 10 / 50 * 100 = 20%
	assert.True(t, pos.ROE.Equal(dd("20")), "got %s", pos.ROE)
	require.NotNil(t, pos.StopLossPrice)
	assert.True(t, pos.StopLossPrice.Equal(dd("90")))
	require.NotNil(t, pos.TakeProfitPrice)
	assert.True(t, pos.TakeProfitPrice.Equal(dd("130")))
	require.NotNil(t, pos.OpenTime)
	assert.Nil(t, pos.ExitPrice)
	assert.Nil(t, pos.RealizedPnL)
	require.NotNil(t, pos.FundingRate)
	assert.True(t, pos.NotionalUSDT.Equal(dd("110")))
}

func TestNormalizeFuturesPosition_OpenShortProfit(t *testing.T) {
	raw := mexc.FuturesPosition{
		PositionID:   7,
		Symbol:       "ETH_USDT",
		PositionType: mexc.FuturesPositionTypeShort,
		State:        mexc.FuturesPositionStateHolding,
		HoldVol:      dd("100"),
		OpenAvgPrice: dd("4000"),
		Im:           dd("1000"),
		Leverage:     dd("4"),
	}
	pos := NormalizeFuturesPosition("acc1", raw, PositionContext{
		MarkPrice:    dd("3900"),
		ContractSize: dd("0.01"),
	})
	assert.Equal(t, SideShort, pos.Side)
	assert.True(t, pos.Size.Equal(dd("1")))
	// Short profit when price drops: (4000-3900) * 1 = 100
	assert.True(t, pos.UnrealizedPnL.Equal(dd("100")), "got %s", pos.UnrealizedPnL)
	assert.Nil(t, pos.StopLossPrice, "no stop order configured")
	assert.Nil(t, pos.TakeProfitPrice)
}

func TestNormalizeFuturesPosition_Closed(t *testing.T) {
	closeTime := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	raw := mexc.FuturesPosition{
		PositionID:    9,
		Symbol:        "SOL_USDT",
		PositionType:  mexc.FuturesPositionTypeLong,
		State:         mexc.FuturesPositionStateClosed,
		HoldVol:       dd("0"),
		CloseVol:      dd("100"),
		OpenAvgPrice:  dd("200"),
		CloseAvgPrice: dd("210"),
		Realised:      dd("100"),
		Im:            dd("500"),
		Leverage:      dd("4"),
		CreateTime:    closeTime.Add(-24 * time.Hour).UnixMilli(),
		UpdateTime:    closeTime.UnixMilli(),
	}
	pos := NormalizeFuturesPosition("acc1", raw, PositionContext{ContractSize: dd("0.1")})

	assert.Equal(t, StatusClosed, pos.Status)
	assert.True(t, pos.Size.Equal(dd("10")), "size from closeVol, got %s", pos.Size)
	require.NotNil(t, pos.ExitPrice)
	assert.True(t, pos.ExitPrice.Equal(dd("210")))
	require.NotNil(t, pos.RealizedPnL)
	assert.True(t, pos.RealizedPnL.Equal(dd("100")))
	require.NotNil(t, pos.CloseTime)
	assert.True(t, pos.CloseTime.Equal(closeTime))
	assert.True(t, pos.UnrealizedPnL.IsZero())
	// ROE from realized: 100/500*100 = 20%
	assert.True(t, pos.ROE.Equal(dd("20")), "got %s", pos.ROE)
}

func TestNormalizeFuturesPosition_DefaultContractSize(t *testing.T) {
	raw := mexc.FuturesPosition{
		PositionID: 1, Symbol: "X_USDT", PositionType: 1, State: 1,
		HoldVol: dd("5"), OpenAvgPrice: dd("10"),
	}
	pos := NormalizeFuturesPosition("a", raw, PositionContext{})
	assert.True(t, pos.Size.Equal(dd("5")), "contract size defaults to 1")
}

func TestNormalizeSpotBalance(t *testing.T) {
	w := NormalizeSpotBalance("acc1", mexc.SpotBalance{Asset: "BTC", Free: dd("0.4"), Locked: dd("0.1")}, dd("100000"))
	assert.Equal(t, "BTC", w.Asset)
	assert.Equal(t, mexc.MarketSpot, w.Market)
	assert.True(t, w.Total.Equal(dd("0.5")))
	assert.True(t, w.UsdtValue.Equal(dd("50000")))
}

func TestNormalizeFuturesAsset(t *testing.T) {
	w := NormalizeFuturesAsset("acc1", mexc.FuturesAsset{
		Currency: "USDT", AvailableBalance: dd("100"), PositionMargin: dd("40"),
		FrozenBalance: dd("10"), Equity: dd("155"),
	})
	assert.Equal(t, mexc.MarketFutures, w.Market)
	assert.True(t, w.Free.Equal(dd("100")))
	assert.True(t, w.Locked.Equal(dd("50")))
	assert.True(t, w.Total.Equal(dd("155")))
	assert.True(t, w.UsdtValue.Equal(dd("155")))
}
