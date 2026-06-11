package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/julianosakai/dash_mexc/backend/internal/api"
	"github.com/julianosakai/dash_mexc/backend/internal/config"
	"github.com/julianosakai/dash_mexc/backend/internal/httpserver"
	"github.com/julianosakai/dash_mexc/backend/internal/mexc"
	"github.com/julianosakai/dash_mexc/backend/internal/portfolio"
	"github.com/julianosakai/dash_mexc/backend/internal/storage"
)

const (
	leakAccessKey = "AKIA_SENSITIVE_ACCESS_999"
	leakSecretKey = "TOPSECRET_VALUE_DO_NOT_LEAK_123"
)

func testAccounts() []config.Account {
	return []config.Account{
		{
			ID: "main", Label: "Main Account", Type: config.AccountTypeMain,
			Markets: []string{mexc.MarketSpot, mexc.MarketFutures},
			Enabled: true,
			// In mock mode the access key selects the dataset; the secret is a
			// canary that must never show up in any response.
			Credentials: mexc.Credentials{AccessKey: "main", SecretKey: leakSecretKey},
		},
		{
			ID: "sub_scalp_01", Label: "Sub Scalp 01", Type: config.AccountTypeSub,
			Markets:     []string{mexc.MarketSpot, mexc.MarketFutures},
			Enabled:     true,
			Credentials: mexc.Credentials{AccessKey: "sub_scalp_01", SecretKey: leakSecretKey},
		},
	}
}

func newTestServer(t *testing.T, provider mexc.Provider, accounts []config.Account) *httptest.Server {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := portfolio.NewService(accounts, provider, storage.NewMemoryCache(), logger, 3)
	handlers := api.New(svc, logger, "mock")
	server := httpserver.New(&config.Config{Port: 0, CORSOrigins: []string{"*"}}, handlers, logger)
	ts := httptest.NewServer(server.Handler)
	t.Cleanup(ts.Close)
	return ts
}

func get(t *testing.T, ts *httptest.Server, path string) (int, string) {
	t.Helper()
	resp, err := http.Get(ts.URL + path)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(body)
}

func TestEndpointsServeJSONAndNeverLeakSecrets(t *testing.T) {
	ts := newTestServer(t, mexc.NewMockProvider(), testAccounts())

	paths := []string{
		"/health",
		"/api/accounts",
		"/api/dashboard/summary",
		"/api/accounts/main/wallet",
		"/api/accounts/main/positions/open",
		"/api/accounts/main/positions/history",
		"/api/accounts/main/orders/open",
		"/api/accounts/main/orders/history",
		"/api/accounts/main/position/1001",
		"/api/accounts/main/position/1001/chart?interval=15m&limit=100",
		"/api/market/BTC_USDT/klines?market=futures&interval=1h&limit=50",
	}
	for _, path := range paths {
		status, body := get(t, ts, path)
		assert.Equal(t, http.StatusOK, status, "GET %s", path)
		assert.True(t, json.Valid([]byte(body)), "GET %s must return JSON", path)
		assert.NotContains(t, body, leakSecretKey, "GET %s leaked the secret key", path)
		assert.NotContains(t, body, "secretKey", "GET %s exposes a secretKey field", path)
		assert.NotContains(t, body, "accessKey", "GET %s exposes an accessKey field", path)
	}
}

func TestWriteMethodsReturn403ReadOnlyMode(t *testing.T) {
	ts := newTestServer(t, mexc.NewMockProvider(), testAccounts())

	requests := []struct{ method, path string }{
		{http.MethodPost, "/api/accounts/main/orders/open"},
		{http.MethodPost, "/api/order"},
		{http.MethodPut, "/api/accounts/main/positions/open"},
		{http.MethodDelete, "/api/accounts/main/position/1001"},
		{http.MethodPatch, "/api/dashboard/summary"},
		{http.MethodPost, "/api/transfer"},
	}
	for _, req := range requests {
		httpReq, err := http.NewRequest(req.method, ts.URL+req.path, strings.NewReader("{}"))
		require.NoError(t, err)
		resp, err := http.DefaultClient.Do(httpReq)
		require.NoError(t, err)
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		assert.Equal(t, http.StatusForbidden, resp.StatusCode, "%s %s", req.method, req.path)
		var parsed map[string]string
		require.NoError(t, json.Unmarshal(body, &parsed))
		assert.Equal(t, "read_only_mode", parsed["error"], "%s %s", req.method, req.path)
	}
}

func TestUnknownAccountAndPositionReturn404(t *testing.T) {
	ts := newTestServer(t, mexc.NewMockProvider(), testAccounts())

	status, body := get(t, ts, "/api/accounts/nope/wallet")
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "account_not_found")

	status, body = get(t, ts, "/api/accounts/main/position/999999")
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "position_not_found")
}

// failingProvider makes every signed futures call fail for one access key,
// simulating e.g. a rate-limited subaccount.
type failingProvider struct {
	mexc.Provider
	failKey string
}

var errRateLimit = errors.New("rate limit")

func (f failingProvider) FuturesOpenPositions(ctx context.Context, creds mexc.Credentials) ([]mexc.FuturesPosition, error) {
	if creds.AccessKey == f.failKey {
		return nil, errRateLimit
	}
	return f.Provider.FuturesOpenPositions(ctx, creds)
}

func (f failingProvider) FuturesAssets(ctx context.Context, creds mexc.Credentials) ([]mexc.FuturesAsset, error) {
	if creds.AccessKey == f.failKey {
		return nil, errRateLimit
	}
	return f.Provider.FuturesAssets(ctx, creds)
}

func TestOneFailingAccountDoesNotBreakTheDashboard(t *testing.T) {
	provider := failingProvider{Provider: mexc.NewMockProvider(), failKey: "sub_scalp_01"}
	ts := newTestServer(t, provider, testAccounts())

	status, body := get(t, ts, "/api/dashboard/summary")
	require.Equal(t, http.StatusOK, status)

	var summary struct {
		AccountsWithErrors int `json:"accountsWithErrors"`
		Accounts           []struct {
			AccountID     string   `json:"accountId"`
			Errors        []string `json:"errors"`
			OpenPositions int      `json:"openPositions"`
		} `json:"accounts"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &summary))
	require.Len(t, summary.Accounts, 2)
	assert.Equal(t, 1, summary.AccountsWithErrors)

	byID := map[string]struct {
		errors    []string
		positions int
	}{}
	for _, a := range summary.Accounts {
		byID[a.AccountID] = struct {
			errors    []string
			positions int
		}{a.Errors, a.OpenPositions}
	}
	// The healthy account still has its data.
	assert.Empty(t, byID["main"].errors)
	assert.Equal(t, 2, byID["main"].positions)
	// The broken account reports partial errors instead of breaking the response.
	require.NotEmpty(t, byID["sub_scalp_01"].errors)
	assert.Contains(t, strings.Join(byID["sub_scalp_01"].errors, " | "), "rate limit")
}

func TestDisabledAccountIsReportedNotFatal(t *testing.T) {
	accounts := testAccounts()
	accounts[1].Enabled = false
	accounts[1].DisabledReason = config.SubaccountFuturesNotice
	accounts[1].Credentials = mexc.Credentials{}
	ts := newTestServer(t, mexc.NewMockProvider(), accounts)

	status, body := get(t, ts, "/api/dashboard/summary")
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, config.SubaccountFuturesNotice)

	status, body = get(t, ts, "/api/accounts/sub_scalp_01/positions/open")
	require.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, config.SubaccountFuturesNotice)
}

func TestInvalidParamsReturn400(t *testing.T) {
	ts := newTestServer(t, mexc.NewMockProvider(), testAccounts())

	status, body := get(t, ts, "/api/accounts/main/position/1001/chart?interval=2m")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, body, "invalid_params")

	status, body = get(t, ts, "/api/market/BTC_USDT/klines?market=banana")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Contains(t, body, "invalid_params")
}
