package mexc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadOnlyTransport_BlocksWrites(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewReadOnlyHTTPClient(5 * time.Second)

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		req, err := http.NewRequest(method, server.URL+"/api/v3/account", nil)
		require.NoError(t, err)
		resp, err := client.Do(req) //nolint:bodyclose
		require.Error(t, err, "method %s must be blocked", method)
		assert.ErrorIs(t, err, ErrReadOnly)
		assert.Nil(t, resp)
	}

	// GET to a read endpoint passes.
	resp, err := client.Get(server.URL + "/api/v3/account")
	require.NoError(t, err)
	resp.Body.Close()
}

func TestReadOnlyTransport_BlocksDenylistedPathsEvenOnGET(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewReadOnlyHTTPClient(5 * time.Second)
	blocked := []string{
		"/api/v1/private/order/submit",
		"/api/v1/private/order/cancel",
		"/api/v1/private/position/change_leverage",
		"/api/v1/private/position/change_margin",
		"/api/v1/private/stoporder/change_price",
		"/api/v1/private/account/transfer",
		"/api/v3/order",
		"/api/v3/capital/withdraw",
	}
	for _, path := range blocked {
		_, err := client.Get(server.URL + path) //nolint:bodyclose
		require.Error(t, err, "path %s must be blocked", path)
		assert.ErrorIs(t, err, ErrReadOnly)
	}

	// Read endpoints with "order" in the name are NOT blocked.
	allowed := []string{
		"/api/v3/openOrders",
		"/api/v3/allOrders",
		"/api/v1/private/order/list/open_orders",
		"/api/v1/private/stoporder/list/orders",
	}
	for _, path := range allowed {
		resp, err := client.Get(server.URL + path)
		require.NoError(t, err, "path %s must be allowed", path)
		resp.Body.Close()
	}
}

// forbiddenVerbs are method-name prefixes that would indicate a write
// operation. No client type may expose any method matching them.
var forbiddenVerbs = []string{
	"Place", "Create", "Cancel", "Close", "Transfer", "Withdraw",
	"Modify", "Change", "Submit", "Update", "Set", "Delete", "Post", "Put",
}

func TestNoWriteMethodsExist(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeOf(&SpotClient{}),
		reflect.TypeOf(&FuturesClient{}),
		reflect.TypeOf(&LiveProvider{}),
		reflect.TypeOf(&MockProvider{}),
		reflect.TypeOf(&ReadOnlyMexcClient{}),
		reflect.TypeOf((*Provider)(nil)).Elem(),
	}
	for _, typ := range types {
		for i := 0; i < typ.NumMethod(); i++ {
			name := typ.Method(i).Name
			for _, verb := range forbiddenVerbs {
				assert.False(t, strings.HasPrefix(name, verb),
					"%s exposes write-looking method %s", typ.String(), name)
			}
		}
	}
}

// Errors coming out of a signed request must never include the signed query.
func TestTransportErrorDoesNotLeakSignature(t *testing.T) {
	creds := Credentials{AccessKey: "AK_TEST", SecretKey: "SK_SUPER_SECRET"}
	// Point at an address that refuses connections to force a transport error.
	client := NewSpotClient("http://127.0.0.1:1", creds, NewReadOnlyHTTPClient(500*time.Millisecond), nil, 5000)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := client.Account(ctx)
	require.Error(t, err)
	msg := err.Error()
	assert.NotContains(t, msg, "signature=")
	assert.NotContains(t, msg, "SK_SUPER_SECRET")
	assert.NotContains(t, msg, "timestamp=")
}

func TestCredentialsNeverSerialize(t *testing.T) {
	creds := Credentials{AccessKey: "AK_VISIBLE", SecretKey: "SK_HIDDEN"}
	assert.Equal(t, "mexc.Credentials(redacted)", creds.String())
	assert.NotContains(t, creds.GoString(), "SK_HIDDEN")
}
