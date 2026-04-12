# Forking this template for your own agent-monetized API

This repository is two things in one box:

1. **The wire** — a production-quality reference implementation of x402 +
   MCP + SEP-10 on Stellar mainnet. Treasury-sponsored agent wallets,
   Soroban auth-entry signing, an MCP stdio server with budget enforcement,
   an operator dashboard, and a one-shot deploy runbook. None of this
   knows or cares about marketing analytics, social media, or any specific
   business domain.

2. **A bundled example called Rivalyze** — five paid HTTP endpoints that
   compute statistics over a deterministic mock dataset of Instagram posts.
   It exists so the wire has something concrete to monetize and so the
   demo video shows real money moving for a real-feeling API.

The wire is what you keep. The example is what you replace.

This document is the adaptation guide. After you finish reading it you
should be able to fork the repo, swap Rivalyze for your own API, and
have agents paying you in USDC on Stellar mainnet within a few hours.

---

## TL;DR

```bash
# 1. Fork the repo (rename it whatever you like)
git clone git@github.com:ffarinas/x402-mcp-stellar-template.git my-x402-api
cd my-x402-api
rm -rf .git && git init -b main

# 2. Verify the wire boots in dry-run mode (no Stellar funds needed)
cd backend && cp .env.example .env
make setup    # creates DB, runs migrations, seeds the example
make run      # starts the API on http://localhost:8086
# → curl http://localhost:8086/api/catalog returns the 5 Rivalyze example endpoints

# 3. Replace the example with yours (the rest of this doc)
#    See "Adaptation guide" below.

# 4. Deploy to a fresh Ubuntu VPS in ~15 min following DEPLOY.md
```

---

## Wire vs example map

Every file in the repo falls into one of two buckets. The split is
enforced at compile time: `go list -deps github.com/ffarinas/x402-mcp-stellar-template/internal/api | grep rivalyze`
returns nothing.

### The wire — keep these as-is

| Path | Responsibility |
|---|---|
| `backend/cmd/api/main.go` | Composition root: loads config, opens DB, wires the example into the server via DI. **Touch this only to swap the example import.** |
| `backend/cmd/gen-wallet/` | CLI to generate a fresh Stellar keypair (used for treasury + SEP-10 signer setup) |
| `backend/cmd/fund-wallet/` | CLI helper to fund a burner from the treasury (dev convenience) |
| `backend/cmd/dev-sep10-test/` | CLI to smoke-test the SEP-10 challenge/token loop locally |
| `backend/internal/api/server.go` | HTTP server, dependency injection root, defines the `X402EndpointRegistry` interface |
| `backend/internal/api/router.go` | All non-paid routes + the `/api/x402/*` group that delegates to the example |
| `backend/internal/api/middleware_x402.go` | The x402 middleware: builds 402 challenges, calls the OZ facilitator, settles on success, logs to the live feed |
| `backend/internal/api/handler_sep10.go` | SEP-10 challenge + token endpoints (wallet sign-in for the operator console) |
| `backend/internal/api/handler_agent.go` | Per-wallet usage dashboard endpoints |
| `backend/internal/api/handler_operator.go` | Operator dashboard endpoints (revenue, recent calls, leaderboard, pricing CRUD) |
| `backend/internal/api/handler_proxy.go` | Public catalog endpoint (`GET /api/catalog`) — agents discover paid endpoints here |
| `backend/internal/api/handler_auth.go` | Sponsor endpoint that funds new agent wallets with 2 XLM from the treasury |
| `backend/internal/api/feed_hub.go` | Server-Sent Events hub for the operator live feed |
| `backend/internal/stellar/sep10.go` | SEP-10 challenge construction + signature verification |
| `backend/internal/stellar/sponsor.go` | Treasury-funded `CreateAccount` for new agent wallets |
| `backend/internal/x402/facilitator.go` | Thin client over the OpenZeppelin Built-on-Stellar facilitator |
| `backend/internal/token/` | PASETO token issuer (sessions for the operator console) |
| `backend/internal/config/` | Env loader |
| `backend/internal/db/sqlc/` | Generated DB layer |
| `backend/internal/db/migration/001_init.up.sql` | Wire-only tables: `organizations`, `users`, `refresh_tokens` |
| `backend/internal/db/migration/010_stellar_x402.up.sql` | Wire-only tables: `agent_wallets`, `agent_calls`, `x402_pricing`, `operation_costs`, `usage_log`, `credit_transactions` |
| `backend/internal/worker/` | Asynq task distributor + processor + scheduler. Generic — accepts a `Scraper` interface that the example fulfills. |
| `backend/internal/api/static/agent-desk.html` | The bundled "Agent Desk" landing page served at `/demo` |
| `mcp-server/src/cli.ts` | Entry point: dispatches `init`, `run`, `help` |
| `mcp-server/src/run.ts` | The long-running stdio MCP server |
| `mcp-server/src/init.ts` | Agent provisioning flow (sponsor + trustline + SEP-10 handoff) |
| `mcp-server/src/client.ts` | `paidCall()` — the x402 retry/sign loop using `@x402/stellar` |
| `mcp-server/src/budget.ts` | Per-call/session/day spend caps |
| `mcp-server/src/wallet-store.ts` | Reads/writes `~/.config/x402-mcp/agent.json` |
| `frontend/src/pages/Login/` | Wallet sign-in UI (Stellar Wallets Kit) |
| `frontend/src/pages/OperatorHome/` | Revenue overview + SSE live feed + leaderboards |
| `frontend/src/pages/Pricing/` | Editable per-endpoint x402 prices |
| `frontend/src/pages/Integrate/` | Public catalog page agents/devs land on |
| `frontend/src/pages/AgentReceipt/` | Per-wallet dashboard at `/wallet/:address` (also handles the SEP-10 handoff from `init`) |
| `frontend/src/components/`, `frontend/src/lib/`, `frontend/src/i18n/` | Layout, API client, i18n |
| `DEPLOY.md` | Agentic runbook for a fresh Ubuntu 24.04 VPS deploy |

### The example — replace these

| Path | Responsibility |
|---|---|
| `backend/example/rivalyze/handlers/handlers.go` | Implements `X402EndpointRegistry`. Owns the 5 paid endpoint handlers, their request/response shapes, and their default prices. **This is the surface you'll most often touch.** |
| `backend/example/rivalyze/analysis/` | Pure-Go statistical functions (heatmap, trending hashtags, breakouts, engagement scorecards). Zero dependencies on the wire. |
| `backend/example/rivalyze/mockscraper/` | Deterministic fake-data generator. Implements `worker.Scraper` so the wire's worker can refresh "competitor" data without touching a real network. |
| `backend/example/rivalyze/seed/` | `make seed` target — wipes and re-creates 3 demo brands with mock posts. |
| `backend/example/rivalyze/README.md` | Documents the example's wire boundary |
| `backend/internal/api/handler_competitors.go` | The CRUD endpoints for "tracked brands" — example, but lives in `internal/api/` for historical reasons. Replace alongside the example. |
| `backend/internal/db/migration/001_init.up.sql` (lines marked "example tables") | The `competitors`, `competitor_metrics`, `metrics_history` tables. Drop them and add yours. |
| `frontend/src/pages/example_rivalyze_brands/` | The "Tracked Brands" operator UI for managing the example's data |
| `mcp-server/src/example_rivalyze_tools.ts` | The 5 MCP tool definitions (`rivalyze_posting_heatmap`, etc.) |

The literal name "rivalyze" survives only in paths under `example/`,
`example_rivalyze_*`, and the SQL `competitors` table — it's a deliberate
naming convention so you can grep for it and know exactly what's example
code.

---

## Architecture in one diagram

```
                     ┌─────────────────────────────┐
                     │  AI agent (Claude Code,     │
                     │  Codex, Cursor, ...)        │
                     └────────────┬────────────────┘
                                  │ stdio JSON-RPC
                                  ▼
            ┌────────────────────────────────────────┐
            │  mcp-server (Node)                     │
            │  ─────────────────                     │
            │  cli.ts ──┬─ init.ts  (provisioning)   │
            │           └─ run.ts   (MCP stdio)      │
            │               │                        │
            │               ▼                        │
            │   client.ts → @x402/stellar           │ ◄── wire
            │     │            │                     │
            │     │     reads ~/.config/x402-mcp/    │
            │     │            agent.json            │
            │     │                                  │
            │     ▼                                  │
            │   example_rivalyze_tools.ts            │ ◄── example
            └─────────────┬──────────────────────────┘
                          │ HTTPS
                          ▼
            ┌────────────────────────────────────────┐
            │  backend (Go, Gin, sqlc, asynq)        │
            │                                        │
            │  cmd/api/main.go  (composition root)   │
            │       │                                │
            │       ▼                                │
            │  internal/api/server.go ────────┐      │ ◄── wire
            │       │ NewServer(..., reg)     │      │
            │       │                         │      │
            │       ▼                         │      │
            │  router.go                      │      │
            │   ├─ /api/auth/*  (SEP-10)      │      │
            │   ├─ /api/agent/sponsor         │      │
            │   ├─ /api/operator/*            │      │
            │   ├─ /api/catalog               │      │
            │   └─ /api/x402/* ──┐            │      │
            │                    │            │      │
            │                    ▼            │      │
            │       middleware_x402.go        │      │
            │                    │            │      │
            │     ┌──────────────┘            │      │
            │     ▼                           │      │
            │  X402EndpointRegistry interface │      │
            │     ▲                           │      │
            └─────┼───────────────────────────┘      │
                  │ DI                               │
                  │                                  │
            ┌─────┴─────────────────────────────────┐│
            │  example/rivalyze/handlers/           ││ ◄── example
            │  ───────────────────────────          ││
            │  ExampleService.RegisterRoutes(...)   ││
            │   ├─ /posting_heatmap                 ││
            │   ├─ /trending_hashtags               ││
            │   ├─ /breakout_posts                  ││
            │   ├─ /competitor_snapshot             ││
            │   └─ /compare_competitors             ││
            └────────────────────────────────────────┘
                                  │
                                  ▼
            ┌────────────────────────────────────────┐
            │  Stellar mainnet                       │
            │  ─────────────────                     │
            │  • USDC SAC                            │
            │  • OpenZeppelin x402 facilitator       │
            │    (areFeesSponsored = true)           │
            │  • Treasury G-account                  │
            └────────────────────────────────────────┘
```

The arrows that cross the wire/example line are all interface calls:

- Backend: `api.X402EndpointRegistry` is the only contract between the
  wire and the example. The wire imports the interface, the example
  implements it, `cmd/api/main.go` glues them together with `New(store)`.
- Frontend: the example "Tracked Brands" page is a React route registered
  in `App.tsx`. Removing it is one route deletion + one sidebar entry
  deletion.
- MCP server: `run.ts` imports `dispatch` and `listTools` from
  `example_rivalyze_tools.ts`. Replace the import and the file.

---

## Adaptation guide

The shortest path from "fresh fork" to "your own paid API" is roughly
ten steps. None of them touch the wire packages.

### 1. Decide what your endpoints are

Pick 1–5 paid endpoints. For each, decide:

- **Name** (what agents call): e.g. `geocode_batch`, `fact_check`,
  `summarize_pdf`
- **Inputs**: a small JSON object
- **Output**: a JSON object (what the LLM will read)
- **Default price** in USDC: somewhere between $0.01 and $1.00 is the
  sweet spot for agent-callable APIs. Operators can edit it later from
  the Pricing page.

Write these on a napkin before touching code. The wire doesn't care
how many endpoints you have — 1 is fine, 50 is fine.

### 2. Pick a new package name and rename the directory

```bash
mv backend/example/rivalyze backend/example/yourapi
```

Open `backend/example/yourapi/handlers/handlers.go` and change the
package comment + the `ExampleService` constructor to whatever fits
your domain. (Renaming the type is optional — the interface only cares
about the method signature.)

### 3. Replace the analysis package

Delete `backend/example/yourapi/analysis/` and write whatever your
domain needs in its place. This is 100% pure Go — the wire never imports
it. If your "analysis" is actually calling out to OpenAI or a vector
DB, that's fine — put your API client here.

If your endpoints don't need pre-loaded data (e.g. `geocode_batch`
takes an address and returns a lat/lng), you can also delete:

- `backend/example/yourapi/mockscraper/`
- `backend/example/yourapi/seed/`
- `backend/internal/api/handler_competitors.go`
- `frontend/src/pages/example_rivalyze_brands/`
- The `competitors`/`competitor_metrics`/`metrics_history` tables from
  the migrations
- The `Scraper` setup in `cmd/api/main.go`

The wire keeps booting without any of those.

### 4. Replace the handlers

Open `backend/example/yourapi/handlers/handlers.go`. There's roughly one
method per endpoint, all with the shape:

```go
func (es *ExampleService) X402YourEndpoint(c *gin.Context) {
    var req YourRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, api.ErrorResponse{Error: err.Error()})
        return
    }

    result := es.callYourLogic(c.Request.Context(), req)

    c.JSON(http.StatusOK, gin.H{
        "data": result,
    })
}
```

Then in `RegisterRoutes`, register them:

```go
func (es *ExampleService) RegisterRoutes(
    group *gin.RouterGroup,
    mw func(endpoint string, fallbackPriceUSDC float64) gin.HandlerFunc,
) {
    group.POST("/your_endpoint",
        mw("your_endpoint", 0.05), // default price; operator can override
        es.X402YourEndpoint)
    // ... more endpoints
}
```

The middleware `mw(name, price)` is the x402 wire. It runs **before**
your handler and:

1. Checks if the request has an `X-PAYMENT` header. If not, returns 402
   with the price + treasury address + USDC asset.
2. If it does, asks the OZ facilitator to verify + settle the payment.
3. On success, logs the call to the live feed and runs your handler.
4. Your handler doesn't need to know any of this happened. The
   `c.GetString("payer_address")` is set so you can access the agent
   wallet that paid you.

### 5. Add your own DB tables

If your endpoints need pre-loaded or per-tenant data, add a new
migration:

```bash
backend/internal/db/migration/020_yourapi.up.sql
backend/internal/db/migration/020_yourapi.down.sql
```

The wire's pattern is: one migration per logical package, prefixed with
a 3-digit number, with both up and down. Generate the sqlc layer with
`make sqlc` after editing the migration.

### 6. Wire your example into `cmd/api/main.go`

Open `backend/cmd/api/main.go` and update the import + the constructor:

```go
import (
    yourapihandlers "github.com/your-org/your-repo/example/yourapi/handlers"
    // delete the rivalyze imports
)

// In main():
exampleEndpoints := yourapihandlers.New(store)
server, err := api.NewServer(cfg, store, distributor, redisClient, exampleEndpoints)
```

If you removed the mockscraper, also remove the
`processor.SetScraper(...)` line.

### 7. Update the Go module path

```bash
go mod edit -module github.com/your-org/your-repo
find . -name '*.go' -exec sed -i '' 's|github.com/ffarinas/x402-mcp-stellar-template|github.com/your-org/your-repo|g' {} +
go build ./...
```

### 8. Replace the MCP tool definitions

Open `mcp-server/src/example_rivalyze_tools.ts`, rename it to
`mcp-server/src/yourapi_tools.ts`, and replace the contents with one
`ToolDef` per endpoint. The shape is:

```ts
{
  name: "yourapi_your_endpoint",
  description: "What this tool does — written for the LLM, not for humans. " +
               "Mention the price: 'Pay-per-call $0.05 USDC on Stellar via x402.'",
  inputSchema: { type: "object", properties: { ... }, required: [...] },
  endpoint: "your_endpoint",
  priceUSDC: 0.05,
  formatResult: (data) => `... markdown summary the LLM will read ...`,
}
```

Then update the import in `mcp-server/src/run.ts` from
`./example_rivalyze_tools.js` to `./yourapi_tools.js`.

### 9. Update the frontend operator-facing surface

You probably want to:

- Replace `frontend/src/pages/example_rivalyze_brands/` with whatever
  management UI your domain needs (or delete it if your API is
  stateless).
- Update the sidebar entry in `frontend/src/components/layout/Sidebar.tsx`.
- Update the route in `frontend/src/App.tsx`.

The other 4 operator pages (Login, OperatorHome, Pricing, Integrate,
AgentReceipt) are wire and you almost certainly want to keep them
identical.

### 10. Boot it and run a paid call against your endpoint in dry-run

```bash
# Backend (terminal 1)
cd backend
cp .env.example .env
make setup       # db-create + migrate-up + seed
make run         # listens on http://localhost:8086

# MCP server (terminal 2)
cd mcp-server
npm install && npm run build
RIVALYZE_BASE_URL=http://localhost:8086 \
RIVALYZE_DRY_RUN=true \
node dist/cli.js init --force
# Then point your MCP client at `node dist/cli.js run`
```

Once dry-run works end-to-end, follow `DEPLOY.md` to put it on a real
VPS with real treasury secrets and `X402_DRY_RUN=false`.

---

## Removing the example completely

If you'd rather start with an empty wire and add your endpoints from
scratch (no Rivalyze code at all), here's the full surgery:

```bash
# 1. Delete the Go example package
rm -rf backend/example/rivalyze/

# 2. Delete the example DB tables (edit migration 001 by hand to drop
#    the competitors / competitor_metrics / metrics_history blocks, OR
#    add a new migration that DROPs them)

# 3. Delete the example CRUD handler that lives in the wire's api/ dir
rm backend/internal/api/handler_competitors.go
# Then remove the `competitors := authed.Group("competitors")` block from
# backend/internal/api/router.go

# 4. Delete the example frontend page
rm -rf frontend/src/pages/example_rivalyze_brands/
# Then remove the <Route path="brands"> from frontend/src/App.tsx
# and the "Brands" link from frontend/src/components/layout/Sidebar.tsx

# 5. Delete the example MCP tools
rm mcp-server/src/example_rivalyze_tools.ts
# Then remove the dispatch/listTools import from mcp-server/src/run.ts
# and replace the listTools/dispatch wiring with empty stubs (or your
# own tools file when you have it)

# 6. Update cmd/api/main.go
#    - Remove rivalyzehandlers + mockscraper imports
#    - Remove the processor.SetScraper(...) line
#    - Change `api.NewServer(..., exampleEndpoints)` to `api.NewServer(..., nil)`
#    The wire's router checks for nil and skips registering /api/x402/* if
#    no example is provided. The rest of the server keeps working.

# 7. Rebuild
cd backend && go build ./...

# 8. Reset the DB
make migrate-down && make migrate-up && make sqlc
```

After this you have a wire that boots, exposes the catalog (empty),
the operator dashboard (empty), the public landing page, and the SEP-10
sign-in flow — but no paid endpoints. Add your own example package to
fill the gap.

---

## What the wire actually buys you

Things you DO NOT have to write yourself when starting from this template:

- **The 402 challenge / settle loop** — building the `accepts` payload
  with the right asset, network, scheme, treasury address, and the
  `areFeesSponsored: true` flag is one of those things that takes a day
  to get right by reading the x402 spec. The middleware does it for you.
- **The integer-stroops formatter** — x402 v2 expects amounts in stroops
  (e.g. `"400000"` for 0.04 USDC), not decimal. A subtle gotcha that
  costs an evening if you skip it.
- **The Soroban auth-entry signing** — the agent-side `paidCall` uses
  `@x402/stellar`'s `ExactStellarScheme` with a Soroban RPC URL, which
  is required so the SDK can simulate the auth entry before signing.
- **SEP-10 with PASETO sessions** — challenge construction, signature
  verification (including the multi-signer case), and a PASETO-backed
  session token are all wired up.
- **The agent provisioning flow** — `x402-mcp init` creates a Stellar
  keypair, asks your treasury to fund it with 2 XLM via `CreateAccount`,
  waits for Horizon to see the new account, signs a `ChangeTrust` for
  USDC, signs a SEP-10 challenge, and hands off a base64 session blob
  to the operator dashboard via a public URL — all in a single command
  and ~30 seconds.
- **The treasury-sponsored wallet model** — your operators absorb the
  XLM gas for new agents, so AI clients only need USDC and never have
  to think about XLM. This is the only model that makes agent-monetized
  APIs ergonomic.
- **The operator live feed (SSE)** — every paid call is broadcast to a
  React dashboard in real time. Great for the demo video and for
  monitoring usage in production.
- **The dry-run mode** — `X402_DRY_RUN=true` lets you (and reviewers,
  and CI) run the entire stack end-to-end with stub payments and no
  Stellar funds. Real settlement is one env-var flip away.
- **The DEPLOY.md runbook** — fresh Ubuntu 24.04 to live HTTPS with auto
  Let's Encrypt in ~15 minutes, designed to be executed by Claude Code
  on the VPS with you confirming at each checkpoint.

---

## Things the wire intentionally does NOT do

- **No npm publish for the MCP server.** Distribution is `git clone +
  npm install + node dist/cli.js`. If you want to publish, you can —
  the package.json is ready — but the template doesn't assume it.
- **No multi-tenant isolation in the example.** The handlers hardcode
  `demoOrgID = 1` because the demo is single-tenant. The wire's
  `organizations` and `users` tables are intact for when you want to
  add real multi-tenancy.
- **No rate limiting beyond the x402 paywall itself.** The paywall is
  the rate limit — agents can't exceed your endpoint's per-call cost
  without paying. Add IP-level limits in Caddy/Nginx if you need them.
- **No retry/refund logic for failed handlers after settlement.** If
  your handler panics after the payment is settled, the agent's USDC
  is gone. The wire logs the call so you can do manual refunds, but
  there is no automatic refund mechanism. (For Stellar mainnet this
  is the right default — refunds need a treasury signature anyway.)
- **No KYC, no whitelist, no jurisdiction filtering.** Agents are
  identified only by their G-address. If you need any of that, add it
  in your handler before doing the actual work.

---

## Where to look next

- **`README.md`** — the project overview, live demo URL, quick-start
- **`DEPLOY.md`** — the VPS deployment runbook
- **`HACKATHON.md`** — the Stellar Hacks: Agents submission notes
- **`backend/example/rivalyze/README.md`** — the bundled example's own
  README (a smaller, more focused version of this document)

If you adapt this template and ship something, open a PR or issue —
we'll link it.
