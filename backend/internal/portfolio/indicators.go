package portfolio

import (
	"github.com/shopspring/decimal"
)

var (
	hundred = decimal.NewFromInt(100)
	two     = decimal.NewFromInt(2)
)

// EMA computes the exponential moving average. The first period-1 entries are
// nil; the value at index period-1 is seeded with the SMA of the first
// period closes, then the standard recursive formula applies.
func EMA(values []decimal.Decimal, period int) []*decimal.Decimal {
	out := make([]*decimal.Decimal, len(values))
	if period <= 0 || len(values) < period {
		return out
	}
	sum := decimal.Zero
	for i := 0; i < period; i++ {
		sum = sum.Add(values[i])
	}
	prev := sum.Div(decimal.NewFromInt(int64(period)))
	seed := prev
	out[period-1] = &seed
	k := two.Div(decimal.NewFromInt(int64(period + 1)))
	for i := period; i < len(values); i++ {
		prev = values[i].Sub(prev).Mul(k).Add(prev)
		v := prev
		out[i] = &v
	}
	return out
}

// RSI computes Wilder's RSI. Entries before index `period` are nil (not
// enough data). avgLoss == 0 yields RSI 100, avgGain == 0 yields RSI 0.
func RSI(values []decimal.Decimal, period int) []*decimal.Decimal {
	out := make([]*decimal.Decimal, len(values))
	if period <= 0 || len(values) <= period {
		return out
	}
	p := decimal.NewFromInt(int64(period))
	pMinus1 := decimal.NewFromInt(int64(period - 1))

	gainSum, lossSum := decimal.Zero, decimal.Zero
	for i := 1; i <= period; i++ {
		delta := values[i].Sub(values[i-1])
		if delta.IsPositive() {
			gainSum = gainSum.Add(delta)
		} else {
			lossSum = lossSum.Add(delta.Neg())
		}
	}
	avgGain := gainSum.Div(p)
	avgLoss := lossSum.Div(p)
	out[period] = rsiValue(avgGain, avgLoss)

	for i := period + 1; i < len(values); i++ {
		delta := values[i].Sub(values[i-1])
		gain, loss := decimal.Zero, decimal.Zero
		if delta.IsPositive() {
			gain = delta
		} else {
			loss = delta.Neg()
		}
		avgGain = avgGain.Mul(pMinus1).Add(gain).Div(p)
		avgLoss = avgLoss.Mul(pMinus1).Add(loss).Div(p)
		out[i] = rsiValue(avgGain, avgLoss)
	}
	return out
}

func rsiValue(avgGain, avgLoss decimal.Decimal) *decimal.Decimal {
	var v decimal.Decimal
	switch {
	case avgLoss.IsZero() && avgGain.IsZero():
		v = decimal.NewFromInt(50)
	case avgLoss.IsZero():
		v = hundred
	default:
		rs := avgGain.Div(avgLoss)
		v = hundred.Sub(hundred.Div(decimal.NewFromInt(1).Add(rs)))
	}
	v = v.Round(2)
	return &v
}

// ApplyIndicators fills RSI14 / EMA20 / EMA50 on the chart points in place,
// based on closes.
func ApplyIndicators(points []ChartPoint) {
	closes := make([]decimal.Decimal, len(points))
	for i, p := range points {
		closes[i] = p.Close
	}
	rsi := RSI(closes, 14)
	ema20 := EMA(closes, 20)
	ema50 := EMA(closes, 50)
	for i := range points {
		points[i].RSI14 = rsi[i]
		points[i].EMA20 = roundPtr(ema20[i], 6)
		points[i].EMA50 = roundPtr(ema50[i], 6)
	}
}

func roundPtr(v *decimal.Decimal, places int32) *decimal.Decimal {
	if v == nil {
		return nil
	}
	r := v.Round(places)
	return &r
}

// changePct returns (to-from)/from*100, or nil when from is zero.
func changePct(from, to decimal.Decimal) *decimal.Decimal {
	if from.IsZero() {
		return nil
	}
	v := to.Sub(from).Div(from).Mul(hundred).Round(2)
	return &v
}

// buildChartIndicators derives the summary block shown on the position
// detail view. Distances are relative to the current price; risk/reward uses
// entry vs SL/TP when both exist.
func buildChartIndicators(points []ChartPoint, entry decimal.Decimal, sl, tp, current *decimal.Decimal) ChartIndicators {
	ind := ChartIndicators{}
	for i := len(points) - 1; i >= 0; i-- {
		if ind.RSI14 == nil && points[i].RSI14 != nil {
			ind.RSI14 = points[i].RSI14
		}
		if ind.EMA20 == nil && points[i].EMA20 != nil {
			ind.EMA20 = points[i].EMA20
		}
		if ind.EMA50 == nil && points[i].EMA50 != nil {
			ind.EMA50 = points[i].EMA50
		}
		if ind.RSI14 != nil && ind.EMA20 != nil && ind.EMA50 != nil {
			break
		}
	}
	ref := current
	if ref == nil && len(points) > 0 {
		last := points[len(points)-1].Close
		ref = &last
	}
	if ref != nil {
		ind.ChangeSinceEntryPct = changePct(entry, *ref)
		if sl != nil && !ref.IsZero() {
			ind.DistanceToSLPct = changePct(*ref, *sl)
		}
		if tp != nil && !ref.IsZero() {
			ind.DistanceToTPPct = changePct(*ref, *tp)
		}
	}
	if sl != nil && tp != nil {
		risk := entry.Sub(*sl).Abs()
		reward := tp.Sub(entry).Abs()
		if !risk.IsZero() {
			rr := reward.Div(risk).Round(2)
			ind.RiskReward = &rr
		}
	}
	return ind
}
