# x402-mcp-stellar-template

**Turn any HTTP API into a pay-per-call service for AI agents on Stellar.**

No signups, no API keys — the wallet is the identity, the on-chain transaction is the invoice.

> **Live demo:** [rivalyze.ffarinas.com](https://rivalyze.ffarinas.com) | **Repo:** [github.com/ffarinas/x402-mcp-stellar-template](https://github.com/ffarinas/x402-mcp-stellar-template)

---

## See it live

Visit **[rivalyze.ffarinas.com](https://rivalyze.ffarinas.com)** to walk through the full x402 payment flow:

1. **Discover** — agent calls `/api/catalog` to learn endpoints, prices, and treasury address
2. **402 Challenge** — agent calls without paying, gets `HTTP 402` with payment instructions
3. **Real Analysis** — Apify scrapes ~15 Instagram posts, OpenAI analyzes sentiment (live, ~15s)
4. **On-chain proof** — see the USDC settlement on Stellar mainnet via Horizon

Treasury: [`GAVHN...75TX5`](https://stellar.expert/explorer/public/account/GAVHN4KJJY7XQCUR3TF3ZPCKJTDEDB5OZXTDCFIWJWLPRP4LMMQ75TX5) |
Agent: [`GDJP...D5GT`](https://stellar.expert/explorer/public/account/GDJPWWVPSDULYR5LH2IKUJYC2EFTEX2EUERZYLRA23YSHIUC5YFZD5GT)

---

## What is this?

- **AI agents need APIs** — but traditional auth (API keys, OAuth) doesn't work for autonomous software
- **x402** is the HTTP 402 Payment Required protocol on Stellar: agents pay USDC per call, no signup needed
- **This repo** provides middleware, templates, and tooling so any SaaS can accept agent payments
- Includes a **live example (Rivalyze)**: real sentiment analysis for $0.10 USDC per call
- Everything runs on **Stellar mainnet** with real USDC — not testnet, not mock

---

## Quick start: SaaS owner

Add an x402 paywall to your existing API. Three options:

### Node (Express)

```bash
cd middleware/node && npm install && npm run build
cd ../../demo/express-app && npm install
npx x402-init     # interactive setup: treasury, SEP-10 key, facilitator
node server.js
```

```javascript
const { x402 } = require('@ffarinas/x402-middleware');
app.post('/api/sentiment', x402({ price: 0.10 }), handler);
```

### Python (FastAPI)

```bash
cd middleware/python && pip install -e .
python -m x402_middleware init
```

```python
@app.post("/api/sentiment")
@x402_paywall(price=0.10)
async def sentiment(request: Request): ...
```

### Go (full template)

```bash
git clone https://github.com/ffarinas/x402-mcp-stellar-template.git
cd backend && cp .env.example .env   # fill in your keys
go run ./cmd/api
```

Replace `backend/example/rivalyze/` with your own handlers.
See [`TEMPLATE.md`](./TEMPLATE.md) for the full 10-step adaptation guide.

---

## Quick start: AI agent

Consume a paid API using the MCP server:

```bash
# Build the MCP server
cd mcp-server && npm install && npm run build

# Provision agent wallet (generates 24-word BIP39 phrase, signs SEP-10)
npx x402-mcp init

# Or use --demo for operator-sponsored wallet (hackathon convenience)
npx x402-mcp init --demo

# Run the MCP server (point at local or production backend)
RIVALYZE_BASE_URL=https://rivalyze.ffarinas.com node dist/cli.js run
```

Add to your MCP client config (Claude Code, Cursor, Codex):

```json
{
  "mcpServers": {
    "rivalyze": {
      "command": "node",
      "args": ["/path/to/mcp-server/dist/cli.js", "run"],
      "env": { "RIVALYZE_BASE_URL": "https://rivalyze.ffarinas.com" }
    }
  }
}
```

---

## Architecture

```
AI Agent (MCP client)
    |
    |  POST /api/x402/sentiment { topic: "stellar" }
    v
SaaS Backend ── HTTP 402 ──> Agent signs USDC payment (Stellar)
    |                              |
    |  <── X-PAYMENT header ───────'
    v
x402 Middleware ──> OZ Facilitator ──> Stellar settlement (0.10 USDC)
    |
    v
Handler runs ──> { sentiment, score, summary, sources, keywords }
```

**Components:**
- **x402 Middleware** — intercepts requests, returns 402 challenge, verifies payment
- **OpenZeppelin Facilitator** — settles USDC on Stellar mainnet
- **SEP-10 Auth** — wallet-based identity, no passwords
- **Soroban Contract** — optional on-chain spending limits per agent

---

## On-chain proofs (Stellar mainnet)

Every transaction is verifiable on stellar.expert:

| What | Tx |
|---|---|
| First x402 settlement (0.10 USDC) | [`af4d17dd...`](https://stellar.expert/explorer/public/tx/af4d17dd8a5c33004365ae4d5c66c82d25cadbabe6af5a63c2450c0fd64fe58a) |
| Agent wallet sponsored (2 XLM) | [`a1b1117d...`](https://stellar.expert/explorer/public/tx/a1b1117d606ad58ab54eee58229f8fca03fc294b4b68df97991fa8b23fbeae4f) |
| Treasury USDC trustline | [`bc4a6cff...`](https://stellar.expert/explorer/public/tx/bc4a6cff448e00c106f9bb4e328acce8c1caaac749883bf83d94cf671624a036) |
| Soroban contract deploy | [`c953fd69...`](https://stellar.expert/explorer/public/tx/c953fd69873e200c9365d5b918f1c2bcb598a04a19286ac281f041f3dff105c0) |
| Soroban set_cap event | [`b563aaff...`](https://stellar.expert/explorer/public/tx/b563aaffa791f8f85aa6e8a65be48c6b7bf5632d3b664e2274f65aba3631f308) |
| Soroban try_spend event | [`8ebd6470...`](https://stellar.expert/explorer/public/tx/8ebd6470f4c61d46d372ac5cb0fefc6b2f0106c6e59cc8316a70a310e5148945) |

**Contract:** [`CCLM7COOL4SMIUXGL3S6MRK65PIV2SOWDIUBXDEZSFSEFSCB3ZGVJSZJ`](https://stellar.expert/explorer/public/contract/CCLM7COOL4SMIUXGL3S6MRK65PIV2SOWDIUBXDEZSFSEFSCB3ZGVJSZJ)

---

## Repo layout

```
x402-mcp-stellar-template/
├── middleware/node/          @ffarinas/x402-middleware (npm)
├── middleware/python/        x402-middleware (PyPI)
├── backend/                  Full Go template (x402 + SEP-10 + Postgres)
│   └── example/rivalyze/    Bundled example (Apify + OpenAI sentiment)
├── mcp-server/               MCP stdio server for AI clients
├── contracts/spending_limits/ Soroban agent_budget contract (Rust)
├── demo/express-app/         Working Express demo
├── landing/                  Landing page (rivalyze.ffarinas.com)
├── TEMPLATE.md               Fork-and-adapt guide
└── HACKATHON.md              Submission notes + architecture decisions
```

---

## Credits

- [**OpenZeppelin**](https://channels.openzeppelin.com) — x402 facilitator + `@x402/stellar` SDK
- [**Stellar Development Foundation**](https://stellar.org) — SEP-10, Horizon, Soroban, USDC SAC
- [**Anthropic**](https://modelcontextprotocol.io) — Model Context Protocol
- [**Creit Tech**](https://stellarwalletskit.dev) — Stellar Wallets Kit

MIT Licensed. Built by [@ffarinas](https://github.com/ffarinas) for
[Stellar Hacks: Agents](https://dorahacks.io/hackathon/stellar-agents-x402-stripe-mpp).
