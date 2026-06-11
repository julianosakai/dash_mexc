# MEXC Dashboard — Spot + Futures Multi-Conta (read-only)

Dashboard local e privado para visualizar contas e subcontas da MEXC: wallet,
saldos spot/futures, posições abertas e históricas, ordens, stop loss / take
profit, PnL, alavancagem, margem, funding e gráfico com RSI 14 / EMA 20 / EMA 50.

> **100% somente leitura.** Não existe nenhum código que crie/cancele ordens,
> transfira ativos, altere alavancagem, margem ou TP/SL. Veja o
> [checklist read-only](#checklist-read-only).

```txt
backend/   Go (REST API, clientes MEXC assinados, cache, indicadores, mock)
frontend/  Next.js + TypeScript + Tailwind + shadcn/ui + Recharts + TanStack Query
```

---

## 1. Rodando com mock (sem API keys)

O modo mock é o padrão e não faz nenhuma chamada à MEXC:

```bash
# Backend (porta 8080)
cd backend
MOCK_MEXC=true go run ./cmd/api

# Frontend (porta 3000), em outro terminal
cd frontend
npm install
npm run dev
```

Abra http://localhost:3000 — você verá 3 contas fake, 5 posições abertas,
10 posições históricas, wallets e gráficos com indicadores.

## 2. Configurando o `.env`

```bash
cd backend
cp .env.example .env
# edite o .env com suas keys read-only
```

Variáveis principais:

| Variável | Padrão | Descrição |
|---|---|---|
| `MOCK_MEXC` | `true` | `true` = dados fake, sem tocar na MEXC |
| `MEXC_LIVE_READ` | `false` | trava de segurança: leitura real exige `true` |
| `ACCOUNTS_FILE` | `accounts.yaml` | arquivo de contas |
| `PORT` | `8080` | porta da API interna |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000` | origem do frontend |
| `MEXC_<CONTA>_ACCESS_KEY` / `_SECRET_KEY` | — | keys read-only por conta |

Como a MEXC **não possui sandbox**, o backend só faz chamadas reais quando
`MOCK_MEXC=false` **e** `MEXC_LIVE_READ=true`. Qualquer outra combinação cai
no mock (com warning no log).

## 3. Configurando o `accounts.yaml`

O arquivo lista as contas exibidas e **apenas os nomes** das env vars das
keys (nunca valores):

```yaml
accounts:
  - id: main
    label: Main Account
    type: main            # main | subaccount
    markets: [spot, futures]
    apiKeyEnv: MEXC_MAIN_ACCESS_KEY
    secretKeyEnv: MEXC_MAIN_SECRET_KEY
```

Se as env vars de uma conta estiverem vazias, a conta aparece como
`disabled` no dashboard sem derrubar as demais.

### Subcontas: dois modos

- **Modo A (recomendado, especialmente para futures):** crie uma API key
  **read-only dentro de cada subconta** e configure como acima.
- **Modo B (master):** a API da master não expõe todos os dados de futures
  das subcontas. Sem key própria, a subconta aparece desabilitada com o aviso:
  *"Para visualizar futures desta subconta, configure uma API key read-only
  diretamente na subconta."*

## 4. Rodando o backend

```bash
cd backend
go run ./cmd/api            # usa .env do ambiente / accounts.yaml
```

Leitura real (após configurar keys read-only):

```bash
MOCK_MEXC=false MEXC_LIVE_READ=true go run ./cmd/api
```

## 5. Rodando o frontend

```bash
cd frontend
npm install
npm run dev                  # http://localhost:3000
# produção: npm run build && npm start
```

O frontend fala com o backend via `NEXT_PUBLIC_API_BASE_URL`
(padrão `http://localhost:8080`).

## 6. Docker

```bash
cp backend/.env.example backend/.env   # obrigatório (env_file)
docker compose up --build
# dashboard: http://localhost:3000 | API: http://localhost:8080
```

O `accounts.yaml` é montado como volume read-only no backend.

## 7. Testes

```bash
# Backend: assinatura, RSI/EMA, normalização, read-only, secrets, fallback
cd backend && go test ./...

# Frontend: cards, tabela, clique abre detalhe, gráfico com entry/SL/TP, erros
cd frontend && npm test
```

## 8. Segurança das API keys

- Crie as keys na MEXC **somente com permissão de leitura** (sem trade,
  sem withdraw). Se possível, restrinja por IP.
- `accessKey`/`secretKey` vivem **apenas** em env vars do backend.
  O frontend nunca os recebe; nenhuma resposta da API os contém
  (campos de credenciais têm `json:"-"` e há teste automatizado disso).
- Logs nunca incluem query string assinada, headers de autenticação ou
  secrets (erros de transporte são sanitizados).
- `.env` está no `.gitignore`; use `.env.example` como modelo.
- Defesa em profundidade no cliente HTTP: o transport recusa qualquer
  método não-GET e bloqueia paths de escrita conhecidos da MEXC antes de
  qualquer byte sair do processo.

## 9. Endpoints MEXC utilizados (todos GET)

**Spot V3 — `https://api.mexc.com`**

| Endpoint | Uso |
|---|---|
| `GET /api/v3/account` | saldos spot (assinado) |
| `GET /api/v3/openOrders` | ordens abertas (assinado) |
| `GET /api/v3/allOrders` | histórico de ordens, requer `symbol` (assinado) |
| `GET /api/v3/myTrades` | trades, requer `symbol` (assinado) |
| `GET /api/v3/ticker/price` | preço para valorizar wallet |
| `GET /api/v3/klines` | candles spot |

**Futures (contract) V1 — `https://contract.mexc.com`**

| Endpoint | Uso |
|---|---|
| `GET /api/v1/private/account/assets` | equity futures (assinado) |
| `GET /api/v1/private/position/open_positions` | posições abertas (assinado) |
| `GET /api/v1/private/position/list/history_positions` | posições históricas (assinado) |
| `GET /api/v1/private/order/list/open_orders` | ordens abertas (assinado) |
| `GET /api/v1/private/order/list/history_orders` | histórico de ordens (assinado) |
| `GET /api/v1/private/stoporder/list/orders` | lista TP/SL (assinado) |
| `GET /api/v1/contract/ticker` | mark/fair price + funding rate |
| `GET /api/v1/contract/detail` | contractSize para dimensionar posições |
| `GET /api/v1/contract/kline/{symbol}` | candles futures |

### API interna do backend

```txt
GET /health
GET /api/accounts
GET /api/dashboard/summary
GET /api/accounts/{accountId}/wallet
GET /api/accounts/{accountId}/positions/open
GET /api/accounts/{accountId}/positions/history
GET /api/accounts/{accountId}/orders/open
GET /api/accounts/{accountId}/orders/history?symbol=
GET /api/accounts/{accountId}/position/{positionId}
GET /api/accounts/{accountId}/position/{positionId}/chart?interval=15m&limit=300
GET /api/market/{symbol}/klines?market=spot|futures&interval=15m&limit=300
```

Qualquer método diferente de GET recebe **`403 {"error":"read_only_mode"}`**.

## 10. Checklist read-only

- [x] Nenhum endpoint de escrita da MEXC implementado (place/cancel order,
      transfer, leverage, margin, TP/SL, close position).
- [x] Transport HTTP recusa métodos não-GET + denylist de paths de escrita
      (`internal/mexc/readonly.go`).
- [x] API interna só registra rotas GET; resto → `403 read_only_mode`.
- [x] Secrets fora do frontend, fora dos logs e fora de qualquer JSON
      (testado em `handlers_test.go`, `config_test.go`, `readonly_test.go`).
- [x] Teste por reflexão garante que nenhum método com verbo de escrita
      existe nos clientes (`TestNoWriteMethodsExist`).
- [x] `MOCK_MEXC=true` por padrão; leitura real exige opt-in duplo.
- [x] Erro em uma conta não derruba o dashboard (campo `errors` por conta).

## Limitações conhecidas (MVP)

- Histórico de ordens **spot** exige `?symbol=` (limitação da API MEXC);
  sem o parâmetro, somente o histórico de futures é retornado, com aviso.
- Posições referem-se a futures; spot aparece como wallet/ordens.
- PnL realizado vem do campo `realised` das posições históricas da MEXC.
- Cache em memória (TTLs: wallet 15s, posições 10s, histórico 60s,
  klines 30s, ticker 5s). SQLite opcional não incluído no MVP.
