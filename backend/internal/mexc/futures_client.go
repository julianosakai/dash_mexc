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

const DefaultFuturesBaseURL = "https://contract.mexc.com"

// FuturesClient is a read-only client for the MEXC contract (futures) V1 API.
type FuturesClient struct {
	baseURL    string
	creds      Credentials
	httpClient *http.Client
	logger     *slog.Logger
	recvWindow int64
	now        func() time.Time
}

func NewFuturesClient(baseURL string, creds Credentials, httpClient *http.Client, logger *slog.Logger, recvWindowMS int64) *FuturesClient {
	if baseURL == "" {
		baseURL = DefaultFuturesBaseURL
	}
	if httpClient == nil {
		httpClient = NewReadOnlyHTTPClient(10 * time.Second)
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &FuturesClient{
		baseURL:    baseURL,
		creds:      creds,
		httpClient: httpClient,
		logger:     logger,
		recvWindow: recvWindowMS,
		now:        time.Now,
	}
}

// signedGet signs accessKey + timestamp + sorted param string per the
// official contract API docs and sends ApiKey / Request-Time / Signature
// headers with the GET request.
func (c *FuturesClient) signedGet(ctx context.Context, path string, params url.Values, out any) error {
	if c.creds.Empty() {
		return ErrMissingCredentials
	}
	ts := c.now().UnixMilli()
	signature := SignFutures(c.creds.AccessKey, c.creds.SecretKey, ts, FuturesParamString(params))
	headers := http.Header{}
	headers.Set("ApiKey", c.creds.AccessKey)
	headers.Set("Request-Time", strconv.FormatInt(ts, 10))
	headers.Set("Signature", signature)
	headers.Set("Content-Type", "application/json")
	if c.recvWindow > 0 {
		headers.Set("Recv-Window", strconv.FormatInt(c.recvWindow, 10))
	}
	return c.get(ctx, path, params, headers, out)
}

func (c *FuturesClient) publicGet(ctx context.Context, path string, params url.Values, out any) error {
	return c.get(ctx, path, params, nil, out)
}

func (c *FuturesClient) get(ctx context.Context, path string, params url.Values, headers http.Header, out any) error {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return fmt.Errorf("parse url %s: %w", path, err)
	}
	if params != nil {
		u.RawQuery = params.Encode()
	}
	var env futuresEnvelope
	if err := doGetJSON(ctx, c.httpClient, c.logger, MarketFutures, u, headers, &env); err != nil {
		return err
	}
	if !env.Success || env.Code != 0 {
		return &APIError{Market: MarketFutures, Endpoint: path, Status: http.StatusOK, Code: env.Code, Message: env.Message}
	}
	if out == nil || len(env.Data) == 0 {
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("mexc futures %s: decode data: %w", path, err)
	}
	return nil
}

// decodeListOrPaged tolerates both response shapes used by the contract API:
// a plain JSON array or a paginated object with a resultList field.
func decodeListOrPaged[T any](data json.RawMessage) ([]T, error) {
	var list []T
	if err := json.Unmarshal(data, &list); err == nil {
		return list, nil
	}
	var paged struct {
		ResultList []T `json:"resultList"`
	}
	if err := json.Unmarshal(data, &paged); err != nil {
		return nil, err
	}
	return paged.ResultList, nil
}

// Assets returns all futures account assets.
// GET /api/v1/private/account/assets
func (c *FuturesClient) Assets(ctx context.Context) ([]FuturesAsset, error) {
	var assets []FuturesAsset
	if err := c.signedGet(ctx, "/api/v1/private/account/assets", url.Values{}, &assets); err != nil {
		return nil, err
	}
	return assets, nil
}

// OpenPositions returns currently held positions.
// GET /api/v1/private/position/open_positions
func (c *FuturesClient) OpenPositions(ctx context.Context) ([]FuturesPosition, error) {
	var positions []FuturesPosition
	if err := c.signedGet(ctx, "/api/v1/private/position/open_positions", url.Values{}, &positions); err != nil {
		return nil, err
	}
	return positions, nil
}

// HistoryPositions returns closed historical positions.
// GET /api/v1/private/position/list/history_positions
func (c *FuturesClient) HistoryPositions(ctx context.Context, pageSize int) ([]FuturesPosition, error) {
	if pageSize <= 0 {
		pageSize = 50
	}
	params := url.Values{}
	params.Set("page_num", "1")
	params.Set("page_size", strconv.Itoa(pageSize))
	var raw json.RawMessage
	if err := c.signedGet(ctx, "/api/v1/private/position/list/history_positions", params, &raw); err != nil {
		return nil, err
	}
	return decodeListOrPaged[FuturesPosition](raw)
}

// OpenOrders returns all current uncompleted futures orders.
// GET /api/v1/private/order/list/open_orders
func (c *FuturesClient) OpenOrders(ctx context.Context) ([]FuturesOrder, error) {
	var orders []FuturesOrder
	if err := c.signedGet(ctx, "/api/v1/private/order/list/open_orders", url.Values{}, &orders); err != nil {
		return nil, err
	}
	return orders, nil
}

// HistoryOrders returns historical futures orders.
// GET /api/v1/private/order/list/history_orders
func (c *FuturesClient) HistoryOrders(ctx context.Context, pageSize int) ([]FuturesOrder, error) {
	if pageSize <= 0 {
		pageSize = 50
	}
	params := url.Values{}
	params.Set("page_num", "1")
	params.Set("page_size", strconv.Itoa(pageSize))
	var raw json.RawMessage
	if err := c.signedGet(ctx, "/api/v1/private/order/list/history_orders", params, &raw); err != nil {
		return nil, err
	}
	return decodeListOrPaged[FuturesOrder](raw)
}

// StopOrders returns the TP/SL (stop-limit) order list. finished=false returns
// only currently active TP/SL orders.
// GET /api/v1/private/stoporder/list/orders
func (c *FuturesClient) StopOrders(ctx context.Context, finished bool, pageSize int) ([]FuturesStopOrder, error) {
	if pageSize <= 0 {
		pageSize = 200
	}
	params := url.Values{}
	if finished {
		params.Set("is_finished", "1")
	} else {
		params.Set("is_finished", "0")
	}
	params.Set("page_num", "1")
	params.Set("page_size", strconv.Itoa(pageSize))
	var raw json.RawMessage
	if err := c.signedGet(ctx, "/api/v1/private/stoporder/list/orders", params, &raw); err != nil {
		return nil, err
	}
	return decodeListOrPaged[FuturesStopOrder](raw)
}

// Ticker returns the contract ticker (last/fair/index price, funding rate).
// GET /api/v1/contract/ticker
func (c *FuturesClient) Ticker(ctx context.Context, symbol string) (*FuturesTicker, error) {
	params := url.Values{}
	params.Set("symbol", symbol)
	var ticker FuturesTicker
	if err := c.publicGet(ctx, "/api/v1/contract/ticker", params, &ticker); err != nil {
		return nil, err
	}
	return &ticker, nil
}

// ContractDetail returns contract metadata (contract size etc.).
// GET /api/v1/contract/detail
func (c *FuturesClient) ContractDetail(ctx context.Context, symbol string) (*ContractDetail, error) {
	params := url.Values{}
	params.Set("symbol", symbol)
	var detail ContractDetail
	if err := c.publicGet(ctx, "/api/v1/contract/detail", params, &detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

// futuresKlineData is the column-oriented kline payload of the contract API.
type futuresKlineData struct {
	Time  []int64           `json:"time"`
	Open  []decimal.Decimal `json:"open"`
	Close []decimal.Decimal `json:"close"`
	High  []decimal.Decimal `json:"high"`
	Low   []decimal.Decimal `json:"low"`
	Vol   []decimal.Decimal `json:"vol"`
}

// Klines returns futures candles ending at end (zero = now).
// GET /api/v1/contract/kline/{symbol}
func (c *FuturesClient) Klines(ctx context.Context, symbol, interval string, limit int, end time.Time) ([]Kline, error) {
	mexcInterval, err := futuresInterval(interval)
	if err != nil {
		return nil, err
	}
	step, _ := IntervalDuration(interval)
	if limit <= 0 {
		limit = 300
	}
	if end.IsZero() {
		end = c.now()
	}
	start := end.Add(-time.Duration(limit) * step)
	params := url.Values{}
	params.Set("interval", mexcInterval)
	params.Set("start", strconv.FormatInt(start.Unix(), 10))
	params.Set("end", strconv.FormatInt(end.Unix(), 10))
	var data futuresKlineData
	if err := c.publicGet(ctx, "/api/v1/contract/kline/"+url.PathEscape(symbol), params, &data); err != nil {
		return nil, err
	}
	klines := make([]Kline, 0, len(data.Time))
	for i, t := range data.Time {
		if i >= len(data.Open) || i >= len(data.High) || i >= len(data.Low) || i >= len(data.Close) {
			break
		}
		k := Kline{
			OpenTime: t * 1000, // contract API uses seconds
			Open:     data.Open[i],
			High:     data.High[i],
			Low:      data.Low[i],
			Close:    data.Close[i],
		}
		if i < len(data.Vol) {
			k.Volume = data.Vol[i]
		}
		klines = append(klines, k)
	}
	if len(klines) > limit {
		klines = klines[len(klines)-limit:]
	}
	return klines, nil
}
