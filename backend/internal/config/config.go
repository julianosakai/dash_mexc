// Package config loads environment variables and the accounts.yaml file.
// Secrets are resolved from env vars only and never serialized or logged.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/julianosakai/dash_mexc/backend/internal/mexc"
)

const (
	AccountTypeMain = "main"
	AccountTypeSub  = "subaccount"
)

// SubaccountFuturesNotice is shown when a subaccount has no API key of its
// own: the master account API cannot read all subaccount futures data.
const SubaccountFuturesNotice = "Para visualizar futures desta subconta, configure uma API key read-only diretamente na subconta."

type Account struct {
	ID           string   `yaml:"id"`
	Label        string   `yaml:"label"`
	Type         string   `yaml:"type"`
	Markets      []string `yaml:"markets"`
	APIKeyEnv    string   `yaml:"apiKeyEnv"`
	SecretKeyEnv string   `yaml:"secretKeyEnv"`

	Enabled        bool             `yaml:"-"`
	DisabledReason string           `yaml:"-"`
	Credentials    mexc.Credentials `yaml:"-" json:"-"`
}

func (a Account) HasMarket(market string) bool {
	for _, m := range a.Markets {
		if m == market {
			return true
		}
	}
	return false
}

type accountsFile struct {
	Accounts []Account `yaml:"accounts"`
}

type Config struct {
	Port            int
	MockMexc        bool
	LiveRead        bool
	ForcedMock      bool // true when live mode was requested without MEXC_LIVE_READ=true
	AccountsFile    string
	SpotBaseURL     string
	FuturesBaseURL  string
	HTTPTimeout     time.Duration
	RecvWindowMS    int64
	SyncConcurrency int
	CORSOrigins     []string
	LogLevel        slog.Level
	LogFormat       string
	Accounts        []Account
}

// UseMock reports whether the app must run against fake data.
func (c *Config) UseMock() bool { return c.MockMexc || c.ForcedMock }

func (c *Config) Mode() string {
	if c.UseMock() {
		return "mock"
	}
	return "live-read-only"
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:            envInt("PORT", 8080),
		MockMexc:        envBool("MOCK_MEXC", true),
		LiveRead:        envBool("MEXC_LIVE_READ", false),
		AccountsFile:    envStr("ACCOUNTS_FILE", "accounts.yaml"),
		SpotBaseURL:     envStr("MEXC_SPOT_BASE_URL", mexc.DefaultSpotBaseURL),
		FuturesBaseURL:  envStr("MEXC_FUTURES_BASE_URL", mexc.DefaultFuturesBaseURL),
		HTTPTimeout:     time.Duration(envInt("HTTP_TIMEOUT_SECONDS", 10)) * time.Second,
		RecvWindowMS:    int64(envInt("MEXC_RECV_WINDOW_MS", 10000)),
		SyncConcurrency: envInt("SYNC_CONCURRENCY", 3),
		CORSOrigins:     splitCSV(envStr("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		LogLevel:        parseLogLevel(envStr("LOG_LEVEL", "info")),
		LogFormat:       envStr("LOG_FORMAT", "text"),
	}

	// MEXC has no sandbox: real calls are only allowed with explicit opt-in.
	if !cfg.MockMexc && !cfg.LiveRead {
		cfg.ForcedMock = true
	}

	accounts, err := loadAccounts(cfg.AccountsFile, cfg.UseMock())
	if err != nil {
		return nil, err
	}
	cfg.Accounts = accounts
	return cfg, nil
}

func loadAccounts(path string, mock bool) ([]Account, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) && mock {
			return ResolveAccounts(DefaultMockAccounts(), true), nil
		}
		return nil, fmt.Errorf("read accounts file %s: %w", path, err)
	}
	var file accountsFile
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("parse accounts file %s: %w", path, err)
	}
	if len(file.Accounts) == 0 {
		return nil, fmt.Errorf("accounts file %s has no accounts", path)
	}
	seen := map[string]bool{}
	for i := range file.Accounts {
		a := &file.Accounts[i]
		if a.ID == "" {
			return nil, fmt.Errorf("accounts file %s: account #%d has empty id", path, i+1)
		}
		if seen[a.ID] {
			return nil, fmt.Errorf("accounts file %s: duplicated account id %q", path, a.ID)
		}
		seen[a.ID] = true
		if a.Label == "" {
			a.Label = a.ID
		}
		if a.Type == "" {
			a.Type = AccountTypeMain
		}
		if len(a.Markets) == 0 {
			a.Markets = []string{mexc.MarketSpot, mexc.MarketFutures}
		}
		for _, m := range a.Markets {
			if m != mexc.MarketSpot && m != mexc.MarketFutures {
				return nil, fmt.Errorf("accounts file %s: account %q has invalid market %q", path, a.ID, m)
			}
		}
	}
	return ResolveAccounts(file.Accounts, mock), nil
}

// ResolveAccounts fills credentials from env vars and decides which accounts
// are enabled. In mock mode every account is enabled and the access key is
// set to the account id so the mock provider can select its dataset.
func ResolveAccounts(accounts []Account, mock bool) []Account {
	out := make([]Account, len(accounts))
	copy(out, accounts)
	for i := range out {
		a := &out[i]
		if mock {
			a.Enabled = true
			a.DisabledReason = ""
			a.Credentials = mexc.Credentials{AccessKey: a.ID, SecretKey: "mock"}
			continue
		}
		access := os.Getenv(a.APIKeyEnv)
		secret := os.Getenv(a.SecretKeyEnv)
		if a.APIKeyEnv == "" || a.SecretKeyEnv == "" || access == "" || secret == "" {
			a.Enabled = false
			if a.Type == AccountTypeSub && a.HasMarket(mexc.MarketFutures) {
				a.DisabledReason = SubaccountFuturesNotice
			} else {
				a.DisabledReason = fmt.Sprintf("credenciais ausentes: defina %s e %s", orPlaceholder(a.APIKeyEnv), orPlaceholder(a.SecretKeyEnv))
			}
			continue
		}
		a.Enabled = true
		a.Credentials = mexc.Credentials{AccessKey: access, SecretKey: secret}
	}
	return out
}

// DefaultMockAccounts mirrors the example accounts.yaml so the mock mode
// works with zero configuration.
func DefaultMockAccounts() []Account {
	return []Account{
		{ID: "main", Label: "Main Account", Type: AccountTypeMain, Markets: []string{mexc.MarketSpot, mexc.MarketFutures},
			APIKeyEnv: "MEXC_MAIN_ACCESS_KEY", SecretKeyEnv: "MEXC_MAIN_SECRET_KEY"},
		{ID: "sub_scalp_01", Label: "Sub Scalp 01", Type: AccountTypeSub, Markets: []string{mexc.MarketSpot, mexc.MarketFutures},
			APIKeyEnv: "MEXC_SUB_SCALP_01_ACCESS_KEY", SecretKeyEnv: "MEXC_SUB_SCALP_01_SECRET_KEY"},
		{ID: "sub_swing_01", Label: "Sub Swing 01", Type: AccountTypeSub, Markets: []string{mexc.MarketSpot, mexc.MarketFutures},
			APIKeyEnv: "MEXC_SUB_SWING_01_ACCESS_KEY", SecretKeyEnv: "MEXC_SUB_SWING_01_SECRET_KEY"},
	}
}

func orPlaceholder(s string) string {
	if s == "" {
		return "<env var não configurada>"
	}
	return s
}

func envStr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func envBool(key string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return def
	}
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
