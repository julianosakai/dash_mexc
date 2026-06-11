// Package api wires the portfolio service to the internal REST endpoints.
// Every route is GET-only; writes are rejected by the server middleware with
// 403 read_only_mode before they ever reach a handler.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/julianosakai/dash_mexc/backend/internal/mexc"
	"github.com/julianosakai/dash_mexc/backend/internal/portfolio"
)

type Handlers struct {
	svc    *portfolio.Service
	logger *slog.Logger
	mode   string
}

func New(svc *portfolio.Service, logger *slog.Logger, mode string) *Handlers {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handlers{svc: svc, logger: logger, mode: mode}
}

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /api/accounts", h.accounts)
	mux.HandleFunc("GET /api/dashboard/summary", h.summary)
	mux.HandleFunc("GET /api/accounts/{accountId}/wallet", h.wallet)
	mux.HandleFunc("GET /api/accounts/{accountId}/positions/open", h.openPositions)
	mux.HandleFunc("GET /api/accounts/{accountId}/positions/history", h.historyPositions)
	mux.HandleFunc("GET /api/accounts/{accountId}/orders/open", h.openOrders)
	mux.HandleFunc("GET /api/accounts/{accountId}/orders/history", h.orderHistory)
	mux.HandleFunc("GET /api/accounts/{accountId}/position/{positionId}", h.position)
	mux.HandleFunc("GET /api/accounts/{accountId}/position/{positionId}/chart", h.positionChart)
	mux.HandleFunc("GET /api/market/{symbol}/klines", h.marketKlines)
	mux.HandleFunc("/", h.notFound)
}

func (h *Handlers) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok", Mode: h.mode, Time: time.Now().UTC()})
}

func (h *Handlers) accounts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, accountsResponse{Accounts: h.svc.AccountsInfo()})
}

func (h *Handlers) summary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.Summary(r.Context()))
}

func (h *Handlers) wallet(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Wallet(r.Context(), r.PathValue("accountId"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handlers) openPositions(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.OpenPositions(r.Context(), r.PathValue("accountId"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handlers) historyPositions(w http.ResponseWriter, r *http.Request) {
	limit, ok := parseLimit(w, r, 50, 200)
	if !ok {
		return
	}
	res, err := h.svc.HistoryPositions(r.Context(), r.PathValue("accountId"), limit)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handlers) openOrders(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.OpenOrders(r.Context(), r.PathValue("accountId"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handlers) orderHistory(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.OrderHistory(r.Context(), r.PathValue("accountId"), strings.TrimSpace(r.URL.Query().Get("symbol")))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handlers) position(w http.ResponseWriter, r *http.Request) {
	pos, err := h.svc.Position(r.Context(), r.PathValue("accountId"), r.PathValue("positionId"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pos)
}

func (h *Handlers) positionChart(w http.ResponseWriter, r *http.Request) {
	interval, ok := parseInterval(w, r)
	if !ok {
		return
	}
	limit, ok := parseLimit(w, r, 300, 1000)
	if !ok {
		return
	}
	chart, err := h.svc.PositionChart(r.Context(), r.PathValue("accountId"), r.PathValue("positionId"), interval, limit)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, chart)
}

func (h *Handlers) marketKlines(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	interval, ok := parseInterval(w, r)
	if !ok {
		return
	}
	limit, ok := parseLimit(w, r, 300, 1000)
	if !ok {
		return
	}
	market := strings.TrimSpace(r.URL.Query().Get("market"))
	if market == "" {
		// Futures symbols use underscores (BTC_USDT), spot symbols don't.
		if strings.Contains(symbol, "_") {
			market = mexc.MarketFutures
		} else {
			market = mexc.MarketSpot
		}
	}
	if market != mexc.MarketSpot && market != mexc.MarketFutures {
		writeError(w, http.StatusBadRequest, "invalid_params", "market deve ser spot ou futures")
		return
	}
	points, err := h.svc.MarketChart(r.Context(), market, symbol, interval, limit)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, marketKlinesResponse{Symbol: symbol, Market: market, Interval: interval, Points: points})
}

func (h *Handlers) notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "rota desconhecida")
}

func (h *Handlers) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, portfolio.ErrAccountNotFound):
		writeError(w, http.StatusNotFound, "account_not_found", "conta não encontrada")
	case errors.Is(err, portfolio.ErrPositionNotFound):
		writeError(w, http.StatusNotFound, "position_not_found", "posição não encontrada")
	case errors.Is(err, mexc.ErrReadOnly):
		writeError(w, http.StatusForbidden, "read_only_mode", "operações de escrita não são permitidas")
	default:
		h.logger.Error("request failed", "err", err.Error())
		writeError(w, http.StatusBadGateway, "upstream_error", err.Error())
	}
}

func parseInterval(w http.ResponseWriter, r *http.Request) (string, bool) {
	interval := strings.TrimSpace(r.URL.Query().Get("interval"))
	if interval == "" {
		interval = "15m"
	}
	if !mexc.ValidInterval(interval) {
		writeError(w, http.StatusBadRequest, "invalid_params", "interval inválido (use 1m,5m,15m,30m,1h,4h,8h,1d,1w)")
		return "", false
	}
	return interval, true
}

func parseLimit(w http.ResponseWriter, r *http.Request, def, max int) (int, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get("limit"))
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_params", "limit deve ser um inteiro positivo")
		return 0, false
	}
	if n > max {
		n = max
	}
	return n, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: code, Message: message})
}
