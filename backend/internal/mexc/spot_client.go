package mexc

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
)

const DefaultSpotBaseURL = "https://api.mexc.com"

// SpotClient is a read-only client for the MEXC Spot V3 API.
type SpotClient struct {
	baseURL    string
	creds      Credentials
	httpClient *http.Client
	logger     *slog.Logger
	recvWindow int64
	now        func() time.Time
}

func NewSpotClient(baseURL string, creds Credentials, httpClient *http.Client, logger *slog.Logger, recvWindowMS int64) *SpotClient {
	if baseURL == "" {
		baseURL = DefaultSpotBaseURL
	}
	if httpClient == nil {
		httpClient = NewReadOnlyHTTPClient(10 * time.Second)
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &SpotClient{
		baseURL:    baseURL,
		creds:      creds,
		httpClient: httpClient,
		logger:     logger,
		recvWindow: recvWindowMS,
		now:        time.Now,
	}
}

// signedGet adds timestamp + recvWindow, signs the query string with the
// account secret, sets the API key header and performs the GET request.
func (c *SpotClient) signedGet(ctx context.Context, path string, params url.Values, out any) error {
	if c.creds.Empty() {
		return ErrMissingCredentials
	}
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return fmt.Errorf("parse url %s: %w", path, err)
	}
	u.RawQuery = BuildSignedSpotQuery(c.creds.SecretKey, params, c.now().UnixMilli(), c.recvWindow)
	headers := http.Header{}
	headers.Set("X-MEXC-APIKEY", c.creds.AccessKey)
	headers.Set("Content-Type", "application/json")
	return doGetJSON(ctx, c.httpClient, c.logger, MarketSpot, u, headers, out)
}

func (c *SpotClient) publicGet(ctx context.Context, path string, params url.Values, out any) error {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return fmt.Errorf("parse url %s: %w", path, err)
	}
	if params != nil {
		u.RawQuery = params.Encode()
	}
	return doGetJSON(ctx, c.httpClient, c.logger, MarketSpot, u, nil, out)
}

// Account returns account information including all spot balances.
// GET /api/v3/account
func (c *SpotClient) Account(ctx context.Context) (*SpotAccount, error) {
	var acc SpotAccount
	if err := c.signedGet(ctx, "/api/v3/account", url.Values{}, &acc); err != nil {
		return nil, err
	}
	return &acc, nil
}

// OpenOrders returns current open spot orders. Symbol is optional but some
// MEXC deployments require it; callers should tolerate an error here.
// GET /api/v3/openOrders
func (c *SpotClient) OpenOrders(ctx context.Context, symbol string) ([]SpotOrder, error) {
	params := url.Values{}
	if symbol != "" {
		params.Set("symbol", symbol)
	}
	var orders []SpotOrder
	if err := c.signedGet(ctx, "/api/v3/openOrders", params, &orders); err != nil {
		return nil, err
	}
	return orders, nil
}

// AllOrders returns historical spot orders for one symbol (required by MEXC).
// GET /api/v3/allOrders
func (c *SpotClient) AllOrders(ctx context.Context, symbol string, limit int) ([]SpotOrder, error) {
	if symbol == "" {
		return nil, fmt.Errorf("spot order history: %w", errSymbolRequired)
	}
	params := url.Values{}
	params.Set("symbol", symbol)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	var orders []SpotOrder
	if err := c.signedGet(ctx, "/api/v3/allOrders", params, &orders); err != nil {
		return nil, err
	}
	return orders, nil
}

// MyTrades returns the account trade list for one symbol.
// GET /api/v3/myTrades
func (c *SpotClient) MyTrades(ctx context.Context, symbol string, limit int) ([]SpotTrade, error) {
	if symbol == "" {
		return nil, fmt.Errorf("spot trades: %w", errSymbolRequired)
	}
	params := url.Values{}
	params.Set("symbol", symbol)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	var trades []SpotTrade
	if err := c.signedGet(ctx, "/api/v3/myTrades", params, &trades); err != nil {
		return nil, err
	}
	return trades, nil
}

// TickerPrice returns the latest price for a spot symbol (e.g. BTCUSDT).
// GET /api/v3/ticker/price
func (c *SpotClient) TickerPrice(ctx context.Context, symbol string) (decimal.Decimal, error) {
	params := url.Values{}
	params.Set("symbol", symbol)
	var out struct {
		Symbol string          `json:"symbol"`
		Price  decimal.Decimal `json:"price"`
	}
	if err := c.publicGet(ctx, "/api/v3/ticker/price", params, &out); err != nil {
		return decimal.Zero, err
	}
	return out.Price, nil
}

// Klines returns spot candles. Rows come back as JSON arrays:
// [openTime, open, high, low, close, volume, closeTime, quoteVolume].
// GET /api/v3/klines
func (c *SpotClient) Klines(ctx context.Context, symbol, interval string, limit int, end time.Time) ([]Kline, error) {
	mexcInterval, err := spotInterval(interval)
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("interval", mexcInterval)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if !end.IsZero() {
		params.Set("endTime", strconv.FormatInt(end.UnixMilli(), 10))
	}
	var rows [][]json.RawMessage
	if err := c.publicGet(ctx, "/api/v3/klines", params, &rows); err != nil {
		return nil, err
	}
	klines := make([]Kline, 0, len(rows))
	for _, row := range rows {
		if len(row) < 6 {
			continue
		}
		openTime, err := flexInt64(row[0])
		if err != nil {
			return nil, fmt.Errorf("spot klines: bad open time: %w", err)
		}
		k := Kline{OpenTime: openTime}
		fields := []*decimal.Decimal{&k.Open, &k.High, &k.Low, &k.Close, &k.Volume}
		for i, dst := range fields {
			v, err := flexDecimal(row[i+1])
			if err != nil {
				return nil, fmt.Errorf("spot klines: bad value at index %d: %w", i+1, err)
			}
			*dst = v
		}
		klines = append(klines, k)
	}
	return klines, nil
}

var errSymbolRequired = fmt.Errorf("symbol parameter is required by the MEXC API")
