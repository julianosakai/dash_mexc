package mexc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
)

// APIError is a sanitized MEXC API error. It never carries query strings,
// headers or signatures — only the path, HTTP status and the exchange's own
// error code/message.
type APIError struct {
	Market   string
	Endpoint string
	Status   int
	Code     int
	Message  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("mexc %s %s: http %d code %d: %s", e.Market, e.Endpoint, e.Status, e.Code, e.Message)
}

// IsRateLimited reports whether err is a MEXC HTTP 429 response.
func IsRateLimited(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Status == http.StatusTooManyRequests
}

// apiErrorBody covers both the spot ({code,msg}) and futures
// ({code,message,success}) error payload shapes.
type apiErrorBody struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg"`
	Message string `json:"message"`
}

func (b apiErrorBody) text() string {
	if b.Msg != "" {
		return b.Msg
	}
	return b.Message
}

const (
	maxAttempts   = 3
	maxBodyBytes  = 8 << 20 // 8 MiB
	baseBackoff   = 300 * time.Millisecond
	defaultJitter = 150
)

// doGetJSON performs a GET request with bounded retries on rate limits and
// transient 5xx errors, then unmarshals the body into out. The URL query is
// never logged.
func doGetJSON(ctx context.Context, hc *http.Client, logger *slog.Logger, market string, fullURL *url.URL, headers http.Header, out any) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			if err := sleepBackoff(ctx, attempt, lastErr); err != nil {
				return err
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL.String(), nil)
		if err != nil {
			return fmt.Errorf("build request %s: %w", fullURL.Path, err)
		}
		for k, vs := range headers {
			for _, v := range vs {
				req.Header.Add(k, v)
			}
		}
		start := time.Now()
		resp, err := hc.Do(req)
		if err != nil {
			if errors.Is(err, ErrReadOnly) || ctx.Err() != nil {
				return sanitizeTransportError(market, fullURL.Path, err)
			}
			lastErr = sanitizeTransportError(market, fullURL.Path, err)
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
		resp.Body.Close()
		logger.Debug("mexc request",
			"market", market,
			"path", fullURL.Path,
			"status", resp.StatusCode,
			"durationMs", time.Since(start).Milliseconds(),
		)
		if readErr != nil {
			lastErr = fmt.Errorf("mexc %s %s: read body: %w", market, fullURL.Path, readErr)
			continue
		}
		switch {
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
			lastErr = newAPIError(market, fullURL.Path, resp.StatusCode, body)
			lastErr = withRetryAfter(lastErr, resp.Header.Get("Retry-After"))
			continue
		case resp.StatusCode != http.StatusOK:
			return newAPIError(market, fullURL.Path, resp.StatusCode, body)
		}
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("mexc %s %s: decode response: %w", market, fullURL.Path, err)
		}
		return nil
	}
	return lastErr
}

// sanitizeTransportError strips the full URL (which may contain a signed
// query string) from transport-level errors such as *url.Error.
func sanitizeTransportError(market, path string, err error) error {
	var uerr *url.Error
	if errors.As(err, &uerr) {
		return fmt.Errorf("mexc %s %s: %s: %w", market, path, uerr.Op, uerr.Err)
	}
	return fmt.Errorf("mexc %s %s: %w", market, path, err)
}

func newAPIError(market, path string, status int, body []byte) *APIError {
	var parsed apiErrorBody
	_ = json.Unmarshal(body, &parsed)
	msg := parsed.text()
	if msg == "" {
		msg = http.StatusText(status)
	}
	return &APIError{Market: market, Endpoint: path, Status: status, Code: parsed.Code, Message: msg}
}

// retryAfterError lets sleepBackoff honor the Retry-After header.
type retryAfterError struct {
	err   error
	after time.Duration
}

func (r *retryAfterError) Error() string { return r.err.Error() }
func (r *retryAfterError) Unwrap() error { return r.err }

func withRetryAfter(err error, header string) error {
	if header == "" {
		return err
	}
	secs, parseErr := strconv.Atoi(header)
	if parseErr != nil || secs <= 0 || secs > 30 {
		return err
	}
	return &retryAfterError{err: err, after: time.Duration(secs) * time.Second}
}

func sleepBackoff(ctx context.Context, attempt int, lastErr error) error {
	wait := baseBackoff * time.Duration(1<<(attempt-1))
	var ra *retryAfterError
	if errors.As(lastErr, &ra) {
		wait = ra.after
	}
	wait += time.Duration(rand.Intn(defaultJitter)) * time.Millisecond
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

// flexDecimal converts a raw JSON scalar (string or number) into a decimal.
func flexDecimal(raw json.RawMessage) (decimal.Decimal, error) {
	s := string(raw)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	if s == "" || s == "null" {
		return decimal.Zero, nil
	}
	return decimal.NewFromString(s)
}

func flexInt64(raw json.RawMessage) (int64, error) {
	s := string(raw)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	return strconv.ParseInt(s, 10, 64)
}
