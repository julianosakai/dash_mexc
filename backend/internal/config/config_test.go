package config

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/julianosakai/dash_mexc/backend/internal/mexc"
)

func sampleAccounts() []Account {
	return []Account{
		{ID: "main", Label: "Main", Type: AccountTypeMain,
			Markets:   []string{mexc.MarketSpot, mexc.MarketFutures},
			APIKeyEnv: "TEST_MAIN_AK", SecretKeyEnv: "TEST_MAIN_SK"},
		{ID: "sub01", Label: "Sub", Type: AccountTypeSub,
			Markets:   []string{mexc.MarketSpot, mexc.MarketFutures},
			APIKeyEnv: "TEST_SUB_AK", SecretKeyEnv: "TEST_SUB_SK"},
	}
}

func TestResolveAccounts_MockEnablesEverything(t *testing.T) {
	accounts := ResolveAccounts(sampleAccounts(), true)
	for _, a := range accounts {
		assert.True(t, a.Enabled, "account %s", a.ID)
		assert.Equal(t, a.ID, a.Credentials.AccessKey, "mock access key selects the dataset")
	}
}

func TestResolveAccounts_MissingEnvDisablesAccount(t *testing.T) {
	t.Setenv("TEST_MAIN_AK", "ak-main")
	t.Setenv("TEST_MAIN_SK", "sk-main")
	// TEST_SUB_AK / TEST_SUB_SK intentionally unset.

	accounts := ResolveAccounts(sampleAccounts(), false)

	require.Len(t, accounts, 2)
	assert.True(t, accounts[0].Enabled)
	assert.Equal(t, "ak-main", accounts[0].Credentials.AccessKey)

	assert.False(t, accounts[1].Enabled)
	// Subaccounts with futures get the dedicated notice about read-only keys.
	assert.Equal(t, SubaccountFuturesNotice, accounts[1].DisabledReason)
	assert.True(t, accounts[1].Credentials.Empty())
}

func TestAccountJSONNeverContainsSecrets(t *testing.T) {
	t.Setenv("TEST_MAIN_AK", "AK_SENSITIVE")
	t.Setenv("TEST_MAIN_SK", "SK_SENSITIVE")
	accounts := ResolveAccounts(sampleAccounts(), false)

	raw, err := json.Marshal(accounts)
	require.NoError(t, err)
	body := string(raw)
	assert.NotContains(t, body, "AK_SENSITIVE")
	assert.NotContains(t, body, "SK_SENSITIVE")
}

func TestLoad_ForcesMockWithoutLiveReadOptIn(t *testing.T) {
	t.Setenv("MOCK_MEXC", "false")
	t.Setenv("MEXC_LIVE_READ", "")
	t.Setenv("ACCOUNTS_FILE", "does-not-exist.yaml")

	cfg, err := Load()
	require.NoError(t, err)
	assert.True(t, cfg.ForcedMock, "live mode without MEXC_LIVE_READ=true must fall back to mock")
	assert.True(t, cfg.UseMock())
	assert.Equal(t, "mock", cfg.Mode())
	// Default demo accounts are loaded when the file is missing in mock mode.
	assert.Len(t, cfg.Accounts, 3)
}

func TestLoad_AccountsFromYAML(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/accounts.yaml"
	yaml := `
accounts:
  - id: main
    label: Main Account
    type: main
    markets: [spot, futures]
    apiKeyEnv: Y_MAIN_AK
    secretKeyEnv: Y_MAIN_SK
`
	require.NoError(t, writeFile(path, yaml))
	t.Setenv("MOCK_MEXC", "true")
	t.Setenv("ACCOUNTS_FILE", path)

	cfg, err := Load()
	require.NoError(t, err)
	require.Len(t, cfg.Accounts, 1)
	assert.Equal(t, "main", cfg.Accounts[0].ID)
	assert.Equal(t, "Main Account", cfg.Accounts[0].Label)
	assert.True(t, cfg.Accounts[0].Enabled)
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}
