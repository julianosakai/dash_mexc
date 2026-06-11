package mexc

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// LiveProvider implements Provider against the real MEXC APIs, building one
// ReadOnlyMexcClient per API key pair (plus a key-less client for public
// market data).
type LiveProvider struct {
	cfg    ClientConfig
	logger *slog.Logger

	mu      sync.Mutex
	clients map[string]*ReadOnlyMexcClient

	public *ReadOnlyMexcClient
}

var _ Provider = (*LiveProvider)(nil)

func NewLiveProvider(cfg ClientConfig, logger *slog.Logger) *LiveProvider {
	if logger == nil {
		logger = slog.Default()
	}
	return &LiveProvider{
		cfg:     cfg,
		logger:  logger,
		clients: make(map[string]*ReadOnlyMexcClient),
		public:  NewReadOnlyMexcClient(cfg, Credentials{}, logger),
	}
}

func (p *LiveProvider) client(creds Credentials) *ReadOnlyMexcClient {
	p.mu.Lock()
	defer p.mu.Unlock()
	if c, ok := p.clients[creds.AccessKey]; ok {
		return c
	}
	c := NewReadOnlyMexcClient(p.cfg, creds, p.logger)
	p.clients[creds.AccessKey] = c
	return c
}

func (p *LiveProvider) SpotBalances(ctx context.Context, creds Credentials) ([]SpotBalance, error) {
	acc, err := p.client(creds).Spot.Account(ctx)
	if err != nil {
		return nil, err
	}
	return acc.Balances, nil
}

func (p *LiveProvider) SpotOpenOrders(ctx context.Context, creds Credentials, symbol string) ([]SpotOrder, error) {
	return p.client(creds).Spot.OpenOrders(ctx, symbol)
}

func (p *LiveProvider) SpotOrderHistory(ctx context.Context, creds Credentials, symbol string, limit int) ([]SpotOrder, error) {
	return p.client(creds).Spot.AllOrders(ctx, symbol, limit)
}

func (p *LiveProvider) FuturesAssets(ctx context.Context, creds Credentials) ([]FuturesAsset, error) {
	return p.client(creds).Futures.Assets(ctx)
}

func (p *LiveProvider) FuturesOpenPositions(ctx context.Context, creds Credentials) ([]FuturesPosition, error) {
	return p.client(creds).Futures.OpenPositions(ctx)
}

func (p *LiveProvider) FuturesHistoryPositions(ctx context.Context, creds Credentials, limit int) ([]FuturesPosition, error) {
	return p.client(creds).Futures.HistoryPositions(ctx, limit)
}

func (p *LiveProvider) FuturesOpenOrders(ctx context.Context, creds Credentials) ([]FuturesOrder, error) {
	return p.client(creds).Futures.OpenOrders(ctx)
}

func (p *LiveProvider) FuturesHistoryOrders(ctx context.Context, creds Credentials, limit int) ([]FuturesOrder, error) {
	return p.client(creds).Futures.HistoryOrders(ctx, limit)
}

func (p *LiveProvider) FuturesStopOrders(ctx context.Context, creds Credentials, finished bool) ([]FuturesStopOrder, error) {
	return p.client(creds).Futures.StopOrders(ctx, finished, 0)
}

func (p *LiveProvider) SpotPrice(ctx context.Context, symbol string) (decimal.Decimal, error) {
	return p.public.Spot.TickerPrice(ctx, symbol)
}

func (p *LiveProvider) FuturesTicker(ctx context.Context, symbol string) (*FuturesTicker, error) {
	return p.public.Futures.Ticker(ctx, symbol)
}

func (p *LiveProvider) ContractSize(ctx context.Context, symbol string) (decimal.Decimal, error) {
	detail, err := p.public.Futures.ContractDetail(ctx, symbol)
	if err != nil {
		return decimal.Zero, err
	}
	if detail.ContractSize.IsZero() {
		return decimal.NewFromInt(1), nil
	}
	return detail.ContractSize, nil
}

func (p *LiveProvider) Klines(ctx context.Context, market, symbol, interval string, limit int, end time.Time) ([]Kline, error) {
	if market == MarketFutures {
		return p.public.Futures.Klines(ctx, symbol, interval, limit, end)
	}
	return p.public.Spot.Klines(ctx, symbol, interval, limit, end)
}
