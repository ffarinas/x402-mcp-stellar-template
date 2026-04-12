# x402-mcp-stellar-template

**The missing glue between any HTTP API and autonomous agent payments on Stellar.**

Turn any endpoint into one that AI agents can discover, pay per call in
USDC, and consume — without signups, subscriptions, or API keys. The
wallet is the identity. The on-chain transaction is the invoice.

> **Repo:** <https://github.com/ffarinas/x402-mcp-stellar-template>
> Built for [Stellar Hacks: Agents](https://dorahacks.io/hackathon/stellar-agents-x402-stripe-mpp).

---

## Choose your integration path

There are **two ways** to use this project, depending on your stack.
Pick the one that fits you:

| Path | For whom | Effort |
|---|---|---|
| **[Path A: Middleware libraries](#path-a--middleware-libraries-node--python)** | Any Node or Python backend | `npm install` or `pip install` + 1 line per endpoint |
| **[Path B: Full Go template](#path-b--full-go-template-fork--replace)** | Go developers who want full control | Fork, replace example, deploy |

Both paths include:
- x402 paywall (agents pay USDC per call via OpenZeppelin facilitator)
- SEP-10 wallet authentication (no passwords, the wallet IS the identity)
- MCP stdio server (Claude Code, Cursor, Codex can consume your API)
- On-chain safety via an optional Soroban spending-limits contract

---

## Path A — Middleware libraries (Node + Python)

**Best for:** you already have a Node or Python backend and want to add
agent payments with minimal changes.

### Installation

The libraries are not yet published to npm / PyPI — they will be after
the hackathon. For now, install from this repo:

```bash
# Node
git clone https://github.com/ffarinas/x402-mcp-stellar-template.git
cd x402-mcp-stellar-template/middleware/node
npm install && npm run build
# Then in your project:
npm install /path/to/x402-mcp-stellar-template/middleware/node

# Python
cd x402-mcp-stellar-template/middleware/python
pip install -e .
```

### Interactive setup

Both libraries ship with an interactive CLI that generates everything
you need: treasury wallet, SEP-10 signing key, JWT secret, and an
OpenZeppelin facilitator API key. One command, under 2 minutes:

```bash
# Node
npx x402-init

# Python
python -m x402_middleware init
```

The CLI writes a `.env` file and adds it to `.gitignore`. You never
have to visit a web console or copy-paste between tabs.

### Integration (Node / Express)

```javascript
const express = require('express');
const { x402, sep10Auth, dashboard } = require('@ffarinas/x402-middleware');

const app = express();
app.use(express.json());

// SEP-10 wallet auth — auto-registers /api/auth/challenge + /api/auth/token
app.use(sep10Auth.routes());

// Embedded operator dashboard at /x402/dashboard (optional)
dashboard.mount(app);

// Paid endpoint — ONE LINE adds the x402 paywall
app.post('/api/sentiment',
  x402({ price: 0.05 }),         // reads treasury + facilitator from .env
  (req, res) => {
    // Your normal handler. req.x402.payer has the agent's G-address.
    res.json({ score: 0.82, paidBy: req.x402.payer });
  }
);

app.listen(3000);
```

### Integration (Python / FastAPI)

```python
from fastapi import FastAPI, Request
from x402_middleware import x402_paywall, sep10_auth, dashboard

app = FastAPI()

# SEP-10 wallet auth
sep10_auth.mount(app)

# Embedded operator dashboard (optional)
dashboard.mount(app)

# Paid endpoint — ONE DECORATOR adds the x402 paywall
@app.post("/api/sentiment")
@x402_paywall(price=0.05)       # reads treasury + facilitator from .env
async def sentiment(request: Request):
    return {"score": 0.82, "paidBy": request.state.x402_payer}
```

### What the libraries handle for you

You don't write any of this — the middleware does it:

- HTTP 402 challenge with the correct `accepts[]` shape (stroops, USDC
  SAC contract, `areFeesSponsored=true`)
- Payment verification + on-chain settlement via the OpenZeppelin
  facilitator
- SEP-10 challenge/response for wallet-based login (no passwords)
- JWT session tokens for protected routes
- In-memory call logger + embedded operator dashboard
- Agent wallet injection (`req.x402.payer` / `request.state.x402_payer`)

### Try the Node library locally

A working Express demo is included in the repo:

```bash
# One-time: build the library
cd middleware/node && npm install && npm run build

# Run the demo
cd ../../demo/express-app
npm install
npx x402-init            # interactive setup
node server.js            # http://localhost:3000

# Test from another terminal
curl http://localhost:3000/api/catalog
curl -X POST http://localhost:3000/api/sentiment \
  -H "Content-Type: application/json" \
  -d '{"topic":"stellar"}'
# → 402 Payment Required
```

---

## Path B — Full Go template (fork + replace)

**Best for:** Go developers who want a complete backend + MCP server +
operator dashboard from scratch, with full control over the code.

### What you get

- **Backend (Go):** HTTP server with x402 middleware, SEP-10 auth,
  SSE live feed, Postgres persistence, operator dashboard API
- **Frontend (React):** Operator dashboard with revenue metrics, live
  agent call feed, pricing management, wallet sign-in via Freighter.
  *This is a reference implementation — not needed if using Path A.*
- **MCP server (TypeScript):** Stdio server for Claude Code / Cursor /
  Codex with budget enforcement and agent wallet provisioning
- **Bundled example (Rivalyze):** A single sentiment-analysis endpoint
  that calls Apify + OpenAI for real data. Replace this with your own
  business logic.

### How to fork

```bash
git clone https://github.com/ffarinas/x402-mcp-stellar-template.git my-api
cd my-api

# Replace the example with your own endpoints
rm -rf backend/example/rivalyze/
mkdir -p backend/example/yourapi/handlers/
# Write your handler implementing X402EndpointRegistry
# Change 1 line in backend/cmd/api/main.go

# Update the Go module path
go mod edit -module github.com/your-org/your-repo
find . -name '*.go' -exec sed -i '' \
  's|github.com/ffarinas/x402-mcp-stellar-template|github.com/your-org/your-repo|g' {} +

go build ./...
```

See [`TEMPLATE.md`](./TEMPLATE.md) for the full 10-step adaptation guide.

---

## Agent-side: MCP server

Both paths work with the same MCP server. AI clients (Claude Code,
Cursor, Codex) use it to discover and pay your endpoints.

### Agent wallet provisioning

```bash
cd mcp-server && npm install && npm run build

# Default: agent funds their own wallet (production pattern)
x402-mcp init

# --demo: operator sponsors the wallet with 2 XLM (hackathon convenience)
x402-mcp init --demo
```

The CLI generates a **24-word BIP39 recovery phrase** (SEP-0005
compatible) so the agent wallet can be imported into Freighter for
manual management. It also signs a **headless SEP-10 challenge** to
get a session — no browser, no UI, pure CLI.

### Running the MCP server

```bash
# Point at your backend (local or production)
RIVALYZE_BASE_URL=http://localhost:8086 node dist/cli.js run
```

Or add it to your MCP client config:

```json
{
  "mcpServers": {
    "my-api": {
      "command": "node",
      "args": ["/path/to/mcp-server/dist/cli.js", "run"],
      "env": {
        "RIVALYZE_BASE_URL": "https://your-api.com"
      }
    }
  }
}
```

---

## On-chain safety: Soroban spending-limits contract (optional)

A Soroban smart contract deployed on **Stellar mainnet** that can
enforce per-agent daily USDC spending caps and emit immutable
payment attestation events.

**This is optional.** Your API works without it. The contract adds a
layer of on-chain safety for operators who want trustless spending
limits — the kind that can't be bypassed by patching client code.

**Contract address (mainnet):**
[`CCLM7COOL4SMIUXGL3S6MRK65PIV2SOWDIUBXDEZSFSEFSCB3ZGVJSZJ`](https://stellar.expert/explorer/public/contract/CCLM7COOL4SMIUXGL3S6MRK65PIV2SOWDIUBXDEZSFSEFSCB3ZGVJSZJ)

```rust
// Set a daily cap (only the operator wallet can call this)
fn set_cap(operator: Address, agent: Address, cap_stroops: i128);

// Check + log a payment (emits paid_call event on-chain)
fn try_spend(operator: Address, agent: Address, amount: i128) -> Result<i128, Error>;

// Read current state (free, no tx fee)
fn get_budget(operator: Address, agent: Address) -> (i128, i128);
```

Run the live demo:

```bash
cd backend && go run ./cmd/budget-demo
```

See [`contracts/spending_limits/README.md`](./contracts/spending_limits/README.md)
for deployment details and on-chain tx hashes.

---

## On-chain proofs (Stellar mainnet)

Every transaction below is verifiable on stellar.expert:

| What | Tx |
|---|---|
| First x402 settlement (0.10 USDC agent → operator) | [`af4d17dd…`](https://stellar.expert/explorer/public/tx/af4d17dd8a5c33004365ae4d5c66c82d25cadbabe6af5a63c2450c0fd64fe58a) |
| Agent wallet sponsored (CreateAccount, 2 XLM) | [`a1b1117d…`](https://stellar.expert/explorer/public/tx/a1b1117d606ad58ab54eee58229f8fca03fc294b4b68df97991fa8b23fbeae4f) |
| Treasury USDC trustline | [`bc4a6cff…`](https://stellar.expert/explorer/public/tx/bc4a6cff448e00c106f9bb4e328acce8c1caaac749883bf83d94cf671624a036) |
| Soroban contract deploy | [`c953fd69…`](https://stellar.expert/explorer/public/tx/c953fd69873e200c9365d5b918f1c2bcb598a04a19286ac281f041f3dff105c0) |
| Soroban set_cap (cap_set event) | [`b563aaff…`](https://stellar.expert/explorer/public/tx/b563aaffa791f8f85aa6e8a65be48c6b7bf5632d3b664e2274f65aba3631f308) |
| Soroban try_spend (paid_call event) | [`8ebd6470…`](https://stellar.expert/explorer/public/tx/8ebd6470f4c61d46d372ac5cb0fefc6b2f0106c6e59cc8316a70a310e5148945) |

**Production treasury:**
[`GAVHN4KJJY7XQCUR3TF3ZPCKJTDEDB5OZXTDCFIWJWLPRP4LMMQ75TX5`](https://stellar.expert/explorer/public/account/GAVHN4KJJY7XQCUR3TF3ZPCKJTDEDB5OZXTDCFIWJWLPRP4LMMQ75TX5)

---

## Repo layout

```
x402-mcp-stellar-template/
├── middleware/                       ← PATH A: drop-in libraries
│   ├── node/                        @ffarinas/x402-middleware (npm)
│   │   ├── src/index.ts             x402() paywall middleware
│   │   ├── src/sep10.ts             SEP-10 wallet auth
│   │   ├── src/dashboard.ts         Embedded operator dashboard
│   │   ├── src/cli.ts               Interactive x402-init setup
│   │   └── example.js               Working Express demo
│   └── python/                      x402-middleware (PyPI)
│       ├── x402_middleware/
│       │   ├── middleware.py         @x402_paywall() decorator
│       │   ├── sep10.py             SEP-10 wallet auth
│       │   ├── dashboard.py         Embedded operator dashboard
│       │   └── cli.py               Interactive setup CLI
│       └── example.py               Working FastAPI demo
├── backend/                         ← PATH B: full Go template
│   ├── cmd/api/                     HTTP server composition root
│   ├── cmd/sidecar/                 x402-sidecar binary (any backend)
│   ├── cmd/budget-demo/             Soroban safety-rail demo CLI
│   ├── internal/                    Wire (x402, SEP-10, facilitator, feed)
│   └── example/rivalyze/            Bundled example (Apify + OpenAI)
├── mcp-server/                      MCP stdio server (TypeScript)
├── contracts/spending_limits/       Soroban agent_budget contract (Rust)
├── demo/
│   ├── express-app/                 Working Express demo for video
│   └── record.sh                    Orchestrated video recording script
├── TEMPLATE.md                      Fork-and-adapt guide for Path B
├── HACKATHON.md                     Stellar Hacks: Agents submission notes
└── VIDEO_SCRIPT.md                  3-minute video script
```

---

## Security considerations

- **Treasury keys** are in `.env` (gitignored). Never committed.
- **Agent wallets** are stored at `~/.config/x402-mcp/agent.json`
  (mode 0600) with budget caps (`BUDGET_USDC_PER_CALL/SESSION/DAY`).
- **The `--demo` sponsor mode** is for hackathon evaluators only. In
  production, agents bring their own XLM via the default self-fund flow.
- **HTTPS is mandatory** in production. SEP-10 signatures over plain
  HTTP are a credential leak.
- **Operator dashboard**: Path A ships an embedded dashboard via
  `dashboard.mount(app)` — no separate frontend needed.

---

## Credits

- [**OpenZeppelin Built-on-Stellar**](https://channels.openzeppelin.com) — facilitator + `@x402/stellar` SDK
- [**Stellar Development Foundation**](https://stellar.org) — SEP-10, Horizon, Soroban, USDC SAC
- [**Anthropic**](https://modelcontextprotocol.io) — Model Context Protocol
- [**Creit Tech**](https://stellarwalletskit.dev) — Stellar Wallets Kit

MIT licensed. Built by [@ffarinas](https://github.com/ffarinas) for
Stellar Hacks: Agents.
