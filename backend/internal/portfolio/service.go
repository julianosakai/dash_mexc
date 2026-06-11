package portfolio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"github.com/julianosakai/dash_mexc/backend/internal/config"
	"github.com/julianosakai/dash_mexc/backend/internal/mexc"
	"github.com/julianosakai/dash_mexc/backend/internal/storage"
)

var (
	ErrAccountNotFound  = errors.New("account_not_found")
	ErrPositionNotFound = errors.New("position_not_found")
)

// Cache TTLs (per PRD).
const (
	ttlWallet     = 15 * time.Second
	ttlOpenPos    = 10 * time.Second
	ttlHistory    = 60 * time.Second
	ttlKlines     = 30 * time.Second
	ttlTicker     = 5 * time.Second
	ttlContract   = time.Hour
	ttlOpenOrders = 10 * time.Second
)

// Service orchestrates per-account data fetching with bounded concurrency,
// caching and partial-failure isolation: one broken account never takes the
// whole dashboard down.
type Service struct {
	accounts    []config.Account
	provider    mexc.Provider
	cache       storage.Cache
	logger      *slog.Logger
	concurrency int
	now         func() time.Time
}

func NewService(accounts []config.Account, provider mexc.Provider, cache storage.Cache, logger *slog.Logger, concurrency int) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	if concurrency <= 0 {
		concurrency = 3
	}
	if cache == nil {
		cache = storage.NewMemoryCache()
	}
	return &Service{
		accounts:    accounts,
		provider:    provider,
		cache:       cache,
		logger:      logger,
		concurrency: concurrency,
		now:         time.Now,
	}
}

// getCached loads a value through the TTL cache.
func getCached[T any](c storage.Cache, key string, ttl time.Duration, load func() (T, error)) (T, error) {
	if v, ok := c.Get(key); ok {
		if typed, ok := v.(T); ok {
			return typed, nil
		}
	}
	value, err := load()
	if err != nil {
		var zero T
		return zero, err
	}
	c.Set(key, value, ttl)
	return value, nil
}

func (s *Service) account(id string) (config.Account, bool) {
	for _, a := range s.accounts {
		if a.ID == id {
			return a, true
		}
	}
	return config.Account{}, false
}

// AccountsInfo lists configured accounts (no key material whatsoever).
func (s *Service) AccountsInfo() []AccountInfo {
	out := make([]AccountInfo, len(s.accounts))
	for i, a := range s.accounts {
		out[i] = AccountInfo{
			ID:             a.ID,
			Label:          a.Label,
			Type:           a.Type,
			Markets:        a.Markets,
			Enabled:        a.Enabled,
			DisabledReason: a.DisabledReason,
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Wallet
// ---------------------------------------------------------------------------

type WalletResult struct {
	AccountID string        `json:"accountId"`
	Assets    []WalletAsset `json:"assets"`
	Errors    []string      `json:"errors"`
}

func (s *Service) Wallet(ctx context.Context, accountID string) (WalletResult, error) {
	acc, ok := s.account(accountID)
	if !ok {
		return WalletResult{}, ErrAccountNotFound
	}
	return getCached(s.cache, "wallet:"+accountID, ttlWallet, func() (WalletResult, error) {
		return s.fetchWallet(ctx, acc), nil
	})
}

func (s *Service) fetchWallet(ctx context.Context, acc config.Account) WalletResult {
	res := WalletResult{AccountID: acc.ID, Assets: []WalletAsset{}, Errors: []string{}}
	if !acc.Enabled {
		res.Errors = append(res.Errors, acc.DisabledReason)
		return res
	}
	if acc.HasMarket(mexc.MarketSpot) {
		balances, err := s.provider.SpotBalances(ctx, acc.Credentials)
		if err != nil {
			res.Errors = append(res.Errors, "spot balances failed: "+err.Error())
		} else {
			for _, b := range balances {
				if b.Free.IsZero() && b.Locked.IsZero() {
					continue
				}
				price := s.assetPrice(ctx, b.Asset, &res.Errors)
				res.Assets = append(res.Assets, NormalizeSpotBalance(acc.ID, b, price))
			}
		}
	}
	if acc.HasMarket(mexc.MarketFutures) {
		assets, err := s.provider.FuturesAssets(ctx, acc.Credentials)
		if err != nil {
			res.Errors = append(res.Errors, "futures assets failed: "+err.Error())
		} else {
			for _, a := range assets {
				if a.Equity.IsZero() && a.AvailableBalance.IsZero() && a.PositionMargin.IsZero() {
					continue
				}
				res.Assets = append(res.Assets, NormalizeFuturesAsset(acc.ID, a))
			}
		}
	}
	sort.SliceStable(res.Assets, func(i, j int) bool {
		return res.Assets[i].UsdtValue.GreaterThan(res.Assets[j].UsdtValue)
	})
	return res
}

// assetPrice resolves the USDT price of a spot asset via the cached ticker.
func (s *Service) assetPrice(ctx context.Context, asset string, errs *[]string) decimal.Decimal {
	if asset == "USDT" || asset == "USDC" {
		return decimal.NewFromInt(1)
	}
	symbol := asset + "USDT"
	price, err := getCached(s.cache, "ticker:spot:"+symbol, ttlTicker, func() (decimal.Decimal, error) {
		return s.provider.SpotPrice(ctx, symbol)
	})
	if err != nil {
		*errs = append(*errs, fmt.Sprintf("preço USDT indisponível para %s", asset))
		return decimal.Zero
	}
	return price
}

// ---------------------------------------------------------------------------
// Positions
// ---------------------------------------------------------------------------

type PositionsResult struct {
	AccountID string     `json:"accountId"`
	Positions []Position `json:"positions"`
	Errors    []string   `json:"errors"`
}

func (s *Service) OpenPositions(ctx context.Context, accountID string) (PositionsResult, error) {
	acc, ok := s.account(accountID)
	if !ok {
		return PositionsResult{}, ErrAccountNotFound
	}
	return getCached(s.cache, "positions:open:"+accountID, ttlOpenPos, func() (PositionsResult, error) {
		return s.fetchOpenPositions(ctx, acc), nil
	})
}

func (s *Service) fetchOpenPositions(ctx context.Context, acc config.Account) PositionsResult {
	res := PositionsResult{AccountID: acc.ID, Positions: []Position{}, Errors: []string{}}
	if !acc.Enabled {
		res.Errors = append(res.Errors, acc.DisabledReason)
		return res
	}
	if !acc.HasMarket(mexc.MarketFutures) {
		return res
	}
	raws, err := s.provider.FuturesOpenPositions(ctx, acc.Credentials)
	if err != nil {
		res.Errors = append(res.Errors, "futures positions failed: "+err.Error())
		return res
	}
	stops, err := s.provider.FuturesStopOrders(ctx, acc.Credentials, false)
	if err != nil {
		res.Errors = append(res.Errors, "tp/sl orders failed: "+err.Error())
	}
	warned := map[string]bool{}
	for _, raw := range raws {
		pctx := PositionContext{StopOrders: stops, ContractSize: s.contractSize(ctx, raw.Symbol)}
		if ticker := s.futuresTicker(ctx, raw.Symbol); ticker != nil {
			pctx.MarkPrice = ticker.FairPrice
			if pctx.MarkPrice.IsZero() {
				pctx.MarkPrice = ticker.LastPrice
			}
			fr := ticker.FundingRate
			pctx.FundingRate = &fr
		} else if !warned[raw.Symbol] {
			warned[raw.Symbol] = true
			res.Errors = append(res.Errors, fmt.Sprintf("mark price indisponível para %s", raw.Symbol))
		}
		res.Positions = append(res.Positions, NormalizeFuturesPosition(acc.ID, raw, pctx))
	}
	// Worst PnL first so the riskiest positions surface at the top.
	sort.SliceStable(res.Positions, func(i, j int) bool {
		return res.Positions[i].UnrealizedPnL.LessThan(res.Positions[j].UnrealizedPnL)
	})
	return res
}

func (s *Service) HistoryPositions(ctx context.Context, accountID string, limit int) (PositionsResult, error) {
	acc, ok := s.account(accountID)
	if !ok {
		return PositionsResult{}, ErrAccountNotFound
	}
	if limit <= 0 {
		limit = 50
	}
	key := fmt.Sprintf("positions:history:%s:%d", accountID, limit)
	return getCached(s.cache, key, ttlHistory, func() (PositionsResult, error) {
		return s.fetchHistoryPositions(ctx, acc, limit), nil
	})
}

func (s *Service) fetchHistoryPositions(ctx context.Context, acc config.Account, limit int) PositionsResult {
	res := PositionsResult{AccountID: acc.ID, Positions: []Position{}, Errors: []string{}}
	if !acc.Enabled {
		res.Errors = append(res.Errors, acc.DisabledReason)
		return res
	}
	if !acc.HasMarket(mexc.MarketFutures) {
		return res
	}
	raws, err := s.provider.FuturesHistoryPositions(ctx, acc.Credentials, limit)
	if err != nil {
		res.Errors = append(res.Errors, "futures position history failed: "+err.Error())
		return res
	}
	for _, raw := range raws {
		pctx := PositionContext{ContractSize: s.contractSize(ctx, raw.Symbol)}
		res.Positions = append(res.Positions, NormalizeFuturesPosition(acc.ID, raw, pctx))
	}
	sort.SliceStable(res.Positions, func(i, j int) bool {
		ti, tj := time.Time{}, time.Time{}
		if res.Positions[i].CloseTime != nil {
			ti = *res.Positions[i].CloseTime
		}
		if res.Positions[j].CloseTime != nil {
			tj = *res.Positions[j].CloseTime
		}
		return ti.After(tj)
	})
	return res
}

func (s *Service) futuresTicker(ctx context.Context, symbol string) *mexc.FuturesTicker {
	ticker, err := getCached(s.cache, "ticker:futures:"+symbol, ttlTicker, func() (*mexc.FuturesTicker, error) {
		return s.provider.FuturesTicker(ctx, symbol)
	})
	if err != nil {
		s.logger.Warn("futures ticker unavailable", "symbol", symbol, "err", err.Error())
		return nil
	}
	return ticker
}

func (s *Service) contractSize(ctx context.Context, symbol string) decimal.Decimal {
	cs, err := getCached(s.cache, "contract:size:"+symbol, ttlContract, func() (decimal.Decimal, error) {
		return s.provider.ContractSize(ctx, symbol)
	})
	if err != nil || cs.IsZero() {
		return decimal.NewFromInt(1)
	}
	return cs
}

// ---------------------------------------------------------------------------
// Orders
// ---------------------------------------------------------------------------

type OrdersResult struct {
	AccountID string   `json:"accountId"`
	Orders    []Order  `json:"orders"`
	Errors    []string `json:"errors"`
}

func (s *Service) OpenOrders(ctx context.Context, accountID string) (OrdersResult, error) {
	acc, ok := s.account(accountID)
	if !ok {
		return OrdersResult{}, ErrAccountNotFound
	}
	return getCached(s.cache, "orders:open:"+accountID, ttlOpenOrders, func() (OrdersResult, error) {
		return s.fetchOrders(ctx, acc, true, ""), nil
	})
}

func (s *Service) OrderHistory(ctx context.Context, accountID, spotSymbol string) (OrdersResult, error) {
	acc, ok := s.account(accountID)
	if !ok {
		return OrdersResult{}, ErrAccountNotFound
	}
	key := "orders:history:" + accountID + ":" + spotSymbol
	return getCached(s.cache, key, ttlHistory, func() (OrdersResult, error) {
		return s.fetchOrders(ctx, acc, false, spotSymbol), nil
	})
}

func (s *Service) fetchOrders(ctx context.Context, acc config.Account, open bool, spotSymbol string) OrdersResult {
	res := OrdersResult{AccountID: acc.ID, Orders: []Order{}, Errors: []string{}}
	if !acc.Enabled {
		res.Errors = append(res.Errors, acc.DisabledReason)
		return res
	}
	if acc.HasMarket(mexc.MarketSpot) {
		var orders []mexc.SpotOrder
		var err error
		if open {
			orders, err = s.provider.SpotOpenOrders(ctx, acc.Credentials, spotSymbol)
		} else if spotSymbol != "" {
			orders, err = s.provider.SpotOrderHistory(ctx, acc.Credentials, spotSymbol, 50)
		} else {
			res.Errors = append(res.Errors, "histórico spot requer o parâmetro ?symbol= (limitação da API MEXC)")
		}
		if err != nil {
			res.Errors = append(res.Errors, "spot orders failed: "+err.Error())
		} else {
			for _, o := range orders {
				res.Orders = append(res.Orders, NormalizeSpotOrder(acc.ID, o))
			}
		}
	}
	if acc.HasMarket(mexc.MarketFutures) {
		var orders []mexc.FuturesOrder
		var err error
		if open {
			orders, err = s.provider.FuturesOpenOrders(ctx, acc.Credentials)
		} else {
			orders, err = s.provider.FuturesHistoryOrders(ctx, acc.Credentials, 50)
		}
		if err != nil {
			res.Errors = append(res.Errors, "futures orders failed: "+err.Error())
		} else {
			for _, o := range orders {
				res.Orders = append(res.Orders, NormalizeFuturesOrder(acc.ID, o, s.contractSize(ctx, o.Symbol)))
			}
		}
	}
	sort.SliceStable(res.Orders, func(i, j int) bool {
		ti, tj := time.Time{}, time.Time{}
		if res.Orders[i].CreatedAt != nil {
			ti = *res.Orders[i].CreatedAt
		}
		if res.Orders[j].CreatedAt != nil {
			tj = *res.Orders[j].CreatedAt
		}
		return ti.After(tj)
	})
	return res
}

// ---------------------------------------------------------------------------
// Summary
// ---------------------------------------------------------------------------

func (s *Service) Summary(ctx context.Context) DashboardSummary {
	type accResult struct {
		summary   AccountSummary
		positions []Position
	}
	results := make([]accResult, len(s.accounts))
	sem := make(chan struct{}, s.concurrency)
	var wg sync.WaitGroup
	for i, acc := range s.accounts {
		wg.Add(1)
		go func(i int, acc config.Account) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			summary, positions := s.accountSummary(ctx, acc)
			results[i] = accResult{summary: summary, positions: positions}
		}(i, acc)
	}
	wg.Wait()

	out := DashboardSummary{
		LastSync: s.now().UTC(),
		Accounts: make([]AccountSummary, 0, len(results)),
	}
	var biggestLoss, biggestGain *decimal.Decimal
	for _, r := range results {
		out.Accounts = append(out.Accounts, r.summary)
		out.TotalEquityUSDT = out.TotalEquityUSDT.Add(r.summary.TotalEquityUSDT)
		out.SpotEquityUSDT = out.SpotEquityUSDT.Add(r.summary.SpotEquityUSDT)
		out.FuturesEquityUSDT = out.FuturesEquityUSDT.Add(r.summary.FuturesEquityUSDT)
		out.UnrealizedPnLUSDT = out.UnrealizedPnLUSDT.Add(r.summary.UnrealizedPnLUSDT)
		out.OpenPositions += r.summary.OpenPositions
		if len(r.summary.Errors) > 0 {
			out.AccountsWithErrors++
		}
		for _, p := range r.positions {
			if p.Side == SideLong {
				out.LongExposureUSDT = out.LongExposureUSDT.Add(p.NotionalUSDT)
			} else if p.Side == SideShort {
				out.ShortExposureUSDT = out.ShortExposureUSDT.Add(p.NotionalUSDT)
			}
			pnl := p.UnrealizedPnL
			if pnl.IsNegative() && (biggestLoss == nil || pnl.LessThan(*biggestLoss)) {
				v := pnl
				biggestLoss = &v
			}
			if pnl.IsPositive() && (biggestGain == nil || pnl.GreaterThan(*biggestGain)) {
				v := pnl
				biggestGain = &v
			}
		}
	}
	out.BiggestOpenLossUSDT = biggestLoss
	out.BiggestOpenGainUSDT = biggestGain
	return out
}

func (s *Service) accountSummary(ctx context.Context, acc config.Account) (AccountSummary, []Position) {
	sum := AccountSummary{
		AccountID: acc.ID,
		Label:     acc.Label,
		Enabled:   acc.Enabled,
		RiskLevel: RiskLow,
		LastSync:  s.now().UTC(),
		Errors:    []string{},
	}
	if !acc.Enabled {
		sum.RiskLevel = StatusUnknown
		sum.Errors = append(sum.Errors, acc.DisabledReason)
		return sum, nil
	}
	wallet, err := s.Wallet(ctx, acc.ID)
	if err != nil {
		sum.Errors = append(sum.Errors, "wallet failed: "+err.Error())
	} else {
		sum.Errors = append(sum.Errors, wallet.Errors...)
		for _, a := range wallet.Assets {
			switch a.Market {
			case mexc.MarketSpot:
				sum.SpotEquityUSDT = sum.SpotEquityUSDT.Add(a.UsdtValue)
			case mexc.MarketFutures:
				sum.FuturesEquityUSDT = sum.FuturesEquityUSDT.Add(a.UsdtValue)
			}
		}
	}
	var positions []Position
	posRes, err := s.OpenPositions(ctx, acc.ID)
	if err != nil {
		sum.Errors = append(sum.Errors, "positions failed: "+err.Error())
	} else {
		sum.Errors = append(sum.Errors, posRes.Errors...)
		positions = posRes.Positions
		sum.OpenPositions = len(positions)
		for _, p := range positions {
			sum.UnrealizedPnLUSDT = sum.UnrealizedPnLUSDT.Add(p.UnrealizedPnL)
		}
	}
	sum.SpotEquityUSDT = sum.SpotEquityUSDT.Round(2)
	sum.FuturesEquityUSDT = sum.FuturesEquityUSDT.Round(2)
	sum.TotalEquityUSDT = sum.SpotEquityUSDT.Add(sum.FuturesEquityUSDT)
	sum.UnrealizedPnLUSDT = sum.UnrealizedPnLUSDT.Round(2)
	sum.RiskLevel = riskLevel(positions, sum.FuturesEquityUSDT)
	return sum, positions
}

// riskLevel grades the account by liquidation proximity and margin usage.
func riskLevel(positions []Position, futuresEquity decimal.Decimal) string {
	if len(positions) == 0 {
		return RiskLow
	}
	level := RiskLow
	marginSum := decimal.Zero
	for _, p := range positions {
		marginSum = marginSum.Add(p.Margin)
		if p.LiquidationPrice.IsZero() || p.MarkPrice.IsZero() {
			continue
		}
		dist := p.MarkPrice.Sub(p.LiquidationPrice).Abs().Div(p.MarkPrice)
		if dist.LessThan(decimal.NewFromFloat(0.10)) {
			return RiskHigh
		}
		if dist.LessThan(decimal.NewFromFloat(0.20)) {
			level = RiskMedium
		}
	}
	if futuresEquity.IsPositive() {
		ratio := marginSum.Div(futuresEquity)
		if ratio.GreaterThan(decimal.NewFromFloat(0.6)) {
			return RiskHigh
		}
		if ratio.GreaterThan(decimal.NewFromFloat(0.35)) && level == RiskLow {
			level = RiskMedium
		}
	}
	return level
}

// ---------------------------------------------------------------------------
// Position detail + charts
// ---------------------------------------------------------------------------

func (s *Service) Position(ctx context.Context, accountID, positionID string) (Position, error) {
	open, err := s.OpenPositions(ctx, accountID)
	if err != nil {
		return Position{}, err
	}
	for _, p := range open.Positions {
		if p.ID == positionID {
			return p, nil
		}
	}
	hist, err := s.HistoryPositions(ctx, accountID, 100)
	if err != nil {
		return Position{}, err
	}
	for _, p := range hist.Positions {
		if p.ID == positionID {
			return p, nil
		}
	}
	return Position{}, ErrPositionNotFound
}

func (s *Service) PositionChart(ctx context.Context, accountID, positionID, interval string, limit int) (PositionChart, error) {
	pos, err := s.Position(ctx, accountID, positionID)
	if err != nil {
		return PositionChart{}, err
	}
	step, ok := mexc.IntervalDuration(interval)
	if !ok {
		return PositionChart{}, fmt.Errorf("unsupported interval %q", interval)
	}
	if limit <= 0 {
		limit = 300
	}

	// For closed positions, end the window shortly after the close so the
	// exit point is visible; for open positions chart up to now.
	var end time.Time
	if pos.Status == StatusClosed && pos.CloseTime != nil {
		pad := limit / 5
		if pad > 30 {
			pad = 30
		}
		end = pos.CloseTime.Add(time.Duration(pad) * step)
		if now := s.now(); end.After(now) {
			end = now
		}
	}

	points, err := s.chartPoints(ctx, pos.Market, pos.Symbol, interval, limit, end)
	if err != nil {
		return PositionChart{}, err
	}

	var current *decimal.Decimal
	if pos.Status == StatusOpen && !pos.MarkPrice.IsZero() {
		v := pos.MarkPrice
		current = &v
	}

	chart := PositionChart{
		AccountID:       accountID,
		PositionID:      pos.ID,
		Symbol:          pos.Symbol,
		Market:          pos.Market,
		Interval:        interval,
		Side:            pos.Side,
		Status:          pos.Status,
		Points:          points,
		EntryPrice:      pos.EntryPrice,
		StopLossPrice:   pos.StopLossPrice,
		TakeProfitPrice: pos.TakeProfitPrice,
		ExitPrice:       pos.ExitPrice,
		CurrentPrice:    current,
		OpenTime:        pos.OpenTime,
		CloseTime:       pos.CloseTime,
	}
	chart.Indicators = buildChartIndicators(points, pos.EntryPrice, pos.StopLossPrice, pos.TakeProfitPrice, current)
	return chart, nil
}

func (s *Service) MarketChart(ctx context.Context, market, symbol, interval string, limit int) ([]ChartPoint, error) {
	if market != mexc.MarketSpot && market != mexc.MarketFutures {
		return nil, fmt.Errorf("invalid market %q", market)
	}
	if limit <= 0 {
		limit = 300
	}
	return s.chartPoints(ctx, market, symbol, interval, limit, time.Time{})
}

func (s *Service) chartPoints(ctx context.Context, market, symbol, interval string, limit int, end time.Time) ([]ChartPoint, error) {
	step, ok := mexc.IntervalDuration(interval)
	if !ok {
		return nil, fmt.Errorf("unsupported interval %q", interval)
	}
	endBucket := int64(0)
	if !end.IsZero() {
		endBucket = end.Truncate(step).Unix()
	}
	key := fmt.Sprintf("klines:%s:%s:%s:%d:%d", market, symbol, interval, limit, endBucket)
	klines, err := getCached(s.cache, key, ttlKlines, func() ([]mexc.Kline, error) {
		return s.provider.Klines(ctx, market, symbol, interval, limit, end)
	})
	if err != nil {
		return nil, err
	}
	points := KlinesToChartPoints(klines)
	ApplyIndicators(points)
	return points, nil
}
