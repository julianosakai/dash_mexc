package portfolio

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func decs(vals ...float64) []decimal.Decimal {
	out := make([]decimal.Decimal, len(vals))
	for i, v := range vals {
		out[i] = decimal.NewFromFloat(v)
	}
	return out
}

func TestEMA(t *testing.T) {
	out := EMA(decs(1, 2, 3, 4, 5), 3)
	require.Len(t, out, 5)
	// Not enough data for the first period-1 entries.
	assert.Nil(t, out[0])
	assert.Nil(t, out[1])
	// Seeded with SMA(1,2,3) = 2, then k = 2/(3+1) = 0.5.
	assert.True(t, out[2].Equal(decimal.NewFromInt(2)), "got %s", out[2])
	assert.True(t, out[3].Equal(decimal.NewFromInt(3)), "got %s", out[3]) // 2 + 0.5*(4-2)
	assert.True(t, out[4].Equal(decimal.NewFromInt(4)), "got %s", out[4]) // 3 + 0.5*(5-3)
}

func TestEMA_NotEnoughData(t *testing.T) {
	out := EMA(decs(1, 2), 3)
	require.Len(t, out, 2)
	assert.Nil(t, out[0])
	assert.Nil(t, out[1])
}

func TestRSI(t *testing.T) {
	out := RSI(decs(1, 2, 3, 2), 2)
	require.Len(t, out, 4)
	// Entries without enough data are nil.
	assert.Nil(t, out[0])
	assert.Nil(t, out[1])
	// Two gains, zero losses -> RSI 100.
	require.NotNil(t, out[2])
	assert.True(t, out[2].Equal(decimal.NewFromInt(100)), "got %s", out[2])
	// Wilder smoothing: avgGain = (1*1+0)/2 = 0.5, avgLoss = (0*1+1)/2 = 0.5 -> RSI 50.
	require.NotNil(t, out[3])
	assert.True(t, out[3].Equal(decimal.NewFromInt(50)), "got %s", out[3])
}

func TestRSI_AllFalling(t *testing.T) {
	out := RSI(decs(10, 9, 8, 7), 2)
	require.NotNil(t, out[2])
	assert.True(t, out[2].Equal(decimal.Zero), "got %s", out[2])
	require.NotNil(t, out[3])
	assert.True(t, out[3].Equal(decimal.Zero), "got %s", out[3])
}

func TestRSI_Flat(t *testing.T) {
	out := RSI(decs(5, 5, 5, 5), 2)
	require.NotNil(t, out[2])
	assert.True(t, out[2].Equal(decimal.NewFromInt(50)), "flat market should be neutral, got %s", out[2])
}

func TestApplyIndicators(t *testing.T) {
	points := make([]ChartPoint, 60)
	for i := range points {
		points[i] = ChartPoint{Time: int64(i), Close: decimal.NewFromInt(int64(100 + i%7))}
	}
	ApplyIndicators(points)
	assert.Nil(t, points[10].RSI14)
	assert.NotNil(t, points[14].RSI14)
	assert.Nil(t, points[18].EMA20)
	assert.NotNil(t, points[19].EMA20)
	assert.Nil(t, points[48].EMA50)
	assert.NotNil(t, points[49].EMA50)
	assert.NotNil(t, points[59].RSI14)
}

func TestBuildChartIndicators_RiskReward(t *testing.T) {
	entry := decimal.NewFromInt(100)
	sl := decimal.NewFromInt(95)
	tp := decimal.NewFromInt(115)
	cur := decimal.NewFromInt(105)
	ind := buildChartIndicators(nil, entry, &sl, &tp, &cur)
	require.NotNil(t, ind.RiskReward)
	assert.True(t, ind.RiskReward.Equal(decimal.NewFromInt(3)), "got %s", ind.RiskReward) // 15/5
	require.NotNil(t, ind.ChangeSinceEntryPct)
	assert.True(t, ind.ChangeSinceEntryPct.Equal(decimal.NewFromInt(5)), "got %s", ind.ChangeSinceEntryPct)
	require.NotNil(t, ind.DistanceToSLPct)
	require.NotNil(t, ind.DistanceToTPPct)
}
