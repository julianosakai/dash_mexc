package mexc

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// hmacSHA256Hex returns the lowercase hex encoded HMAC-SHA256 of payload.
func hmacSHA256Hex(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// BuildSignedSpotQuery implements the MEXC Spot V3 signature: the request
// query string (including timestamp and optional recvWindow) is signed with
// HMAC-SHA256 and the signature is appended as the last parameter.
// It returns the final raw query string to send.
func BuildSignedSpotQuery(secretKey string, params url.Values, timestampMS, recvWindowMS int64) string {
	if params == nil {
		params = url.Values{}
	}
	if recvWindowMS > 0 {
		params.Set("recvWindow", strconv.FormatInt(recvWindowMS, 10))
	}
	params.Set("timestamp", strconv.FormatInt(timestampMS, 10))
	qs := params.Encode() // url.Values.Encode sorts keys, matching what we send
	return qs + "&signature=" + hmacSHA256Hex(secretKey, qs)
}

// FuturesParamString builds the parameter string used by the contract API
// signature for GET requests: business parameters sorted in dictionary order
// and joined with '&' (values are not percent-encoded for signing).
func FuturesParamString(params url.Values) string {
	if len(params) == 0 {
		return ""
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params.Get(k))
	}
	return strings.Join(parts, "&")
}

// SignFutures implements the MEXC contract API signature for GET requests:
// HMAC-SHA256(secret, accessKey + timestamp + paramString).
func SignFutures(accessKey, secretKey string, timestampMS int64, paramString string) string {
	return hmacSHA256Hex(secretKey, accessKey+strconv.FormatInt(timestampMS, 10)+paramString)
}
