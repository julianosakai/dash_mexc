package mexc

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// RFC 4231 test case 2 validates the HMAC-SHA256 core.
func TestHmacSHA256Hex_RFC4231(t *testing.T) {
	got := hmacSHA256Hex("Jefe", "what do ya want for nothing?")
	assert.Equal(t, "5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843", got)
}

func TestBuildSignedSpotQuery(t *testing.T) {
	params := url.Values{}
	params.Set("symbol", "BTCUSDT")
	qs := BuildSignedSpotQuery("topsecret", params, 1700000000000, 5000)

	require.True(t, strings.Contains(qs, "timestamp=1700000000000"))
	require.True(t, strings.Contains(qs, "recvWindow=5000"))
	require.True(t, strings.Contains(qs, "symbol=BTCUSDT"))

	// The signature must be the HMAC of everything before "&signature=".
	idx := strings.LastIndex(qs, "&signature=")
	require.Greater(t, idx, 0)
	payload, sig := qs[:idx], qs[idx+len("&signature="):]
	assert.Regexp(t, regexp.MustCompile(`^[0-9a-f]{64}$`), sig)
	assert.Equal(t, hmacSHA256Hex("topsecret", payload), sig)

	// url.Values.Encode sorts keys, so the signed payload is deterministic.
	assert.Equal(t, "recvWindow=5000&symbol=BTCUSDT&timestamp=1700000000000", payload)

	// Different secrets must produce different signatures.
	other := BuildSignedSpotQuery("othersecret", url.Values{"symbol": {"BTCUSDT"}}, 1700000000000, 5000)
	assert.NotEqual(t, qs, other)
}

func TestFuturesParamString_SortsKeys(t *testing.T) {
	params := url.Values{}
	params.Set("symbol", "BTC_USDT")
	params.Set("page_size", "20")
	params.Set("is_finished", "0")
	assert.Equal(t, "is_finished=0&page_size=20&symbol=BTC_USDT", FuturesParamString(params))
	assert.Equal(t, "", FuturesParamString(url.Values{}))
}

func TestSignFutures(t *testing.T) {
	sig := SignFutures("accessKey", "secretKey", 1700000000000, "symbol=BTC_USDT")
	assert.Regexp(t, regexp.MustCompile(`^[0-9a-f]{64}$`), sig)
	// Signature target is accessKey + timestamp + paramString.
	assert.Equal(t, hmacSHA256Hex("secretKey", "accessKey1700000000000symbol=BTC_USDT"), sig)
	// Deterministic.
	assert.Equal(t, sig, SignFutures("accessKey", "secretKey", 1700000000000, "symbol=BTC_USDT"))
	// Sensitive to every input.
	assert.NotEqual(t, sig, SignFutures("accessKey2", "secretKey", 1700000000000, "symbol=BTC_USDT"))
	assert.NotEqual(t, sig, SignFutures("accessKey", "secretKey2", 1700000000000, "symbol=BTC_USDT"))
	assert.NotEqual(t, sig, SignFutures("accessKey", "secretKey", 1700000000001, "symbol=BTC_USDT"))
}
