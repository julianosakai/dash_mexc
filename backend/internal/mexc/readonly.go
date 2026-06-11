package mexc

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// ErrReadOnly is returned whenever anything attempts a non read-only call
// against MEXC. The HTTP transport enforces this at the lowest level, so even
// a future coding mistake cannot place orders, transfer funds or change TP/SL.
var ErrReadOnly = errors.New("read_only_mode: write operations against MEXC are not permitted")

// ErrMissingCredentials is returned when a signed endpoint is called for an
// account without configured API keys.
var ErrMissingCredentials = errors.New("missing MEXC API credentials for this account")

// writeEndpointDenylist blocks well-known MEXC write endpoints regardless of
// the HTTP method, as defense in depth on top of the GET-only rule.
var writeEndpointDenylist = []string{
	"/api/v3/order",   // spot place/cancel order
	"/api/v3/capital", // withdraw / transfer
	"/api/v3/margin",
	"/api/v3/sub-account/futures",
	"/api/v1/private/order/submit",
	"/api/v1/private/order/cancel",
	"/api/v1/private/planorder/place",
	"/api/v1/private/planorder/cancel",
	"/api/v1/private/stoporder/change",
	"/api/v1/private/stoporder/cancel",
	"/api/v1/private/position/change_margin",
	"/api/v1/private/position/change_leverage",
	"/api/v1/private/position/close",
	"/api/v1/private/account/transfer",
}

type readOnlyTransport struct {
	base http.RoundTripper
}

func (t readOnlyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		return nil, fmt.Errorf("%w: blocked %s %s", ErrReadOnly, req.Method, req.URL.Path)
	}
	for _, blocked := range writeEndpointDenylist {
		if strings.Contains(req.URL.Path, blocked) {
			return nil, fmt.Errorf("%w: blocked path %s", ErrReadOnly, req.URL.Path)
		}
	}
	return t.base.RoundTrip(req)
}

// NewReadOnlyHTTPClient returns an *http.Client that physically refuses to
// perform anything but GET/HEAD requests, before any bytes hit the network.
func NewReadOnlyHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: readOnlyTransport{base: http.DefaultTransport},
	}
}

// ClientConfig carries the shared settings for building MEXC clients.
type ClientConfig struct {
	SpotBaseURL    string
	FuturesBaseURL string
	Timeout        time.Duration
	RecvWindowMS   int64
}

// ReadOnlyMexcClient bundles the spot and futures read-only clients for a
// single API key pair. This is the only client layer exposed to the rest of
// the application.
type ReadOnlyMexcClient struct {
	Spot    *SpotClient
	Futures *FuturesClient
}

func NewReadOnlyMexcClient(cfg ClientConfig, creds Credentials, logger *slog.Logger) *ReadOnlyMexcClient {
	httpClient := NewReadOnlyHTTPClient(cfg.Timeout)
	return &ReadOnlyMexcClient{
		Spot:    NewSpotClient(cfg.SpotBaseURL, creds, httpClient, logger, cfg.RecvWindowMS),
		Futures: NewFuturesClient(cfg.FuturesBaseURL, creds, httpClient, logger, cfg.RecvWindowMS),
	}
}
