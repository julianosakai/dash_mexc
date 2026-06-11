package api

import (
	"time"

	"github.com/julianosakai/dash_mexc/backend/internal/portfolio"
)

// errorResponse is the uniform error payload of the internal API.
type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type healthResponse struct {
	Status string    `json:"status"`
	Mode   string    `json:"mode"`
	Time   time.Time `json:"time"`
}

type accountsResponse struct {
	Accounts []portfolio.AccountInfo `json:"accounts"`
}

type marketKlinesResponse struct {
	Symbol   string                 `json:"symbol"`
	Market   string                 `json:"market"`
	Interval string                 `json:"interval"`
	Points   []portfolio.ChartPoint `json:"points"`
}
