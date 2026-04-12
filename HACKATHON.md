# Stellar Hacks: Agents — submission notes

**Hackathon:** [Stellar Hacks: Agents](https://dorahacks.io/hackathon/stellar-agents-x402-stripe-mpp)
**Track:** x402 + MPP (single-track, $10k prize pool)
**Deadline:** 2026-04-13 17:00 UTC
**Live demo:** <https://rivalyze.ffarinas.com>
**Repo:** <https://github.com/ffarinas/x402-mcp-stellar-template>

---

## What this is

This submission is **not** a standalone x402 demo — judges already know what
x402 does. It's the **missing integration layer** between any HTTP API and
autonomous-agent payments on Stellar mainnet.

Our contribution is **five distinct integration paths** so any SaaS team, on
any stack, can adopt x402 in ten minutes instead of two weeks:

1. **`@ffarinas/x402-middleware`** — npm package with an interactive
   `npx x402-init` CLI that generates keypairs, fetches an OZ facilitator
   API key, and writes `.env`. One import, one middleware line per endpoint.
   Ships with an **embedded SEP-10 operator dashboard** at `/x402/dashboard`.

2. **`x402-middleware`** — Python/FastAPI port with identical semantics.
   `python -m x402_middleware init` + `@x402_paywall(price=0.05)` decorator.

3. **`x402-sidecar`** — Standalone Go binary that reads a YAML endpoint
   config and reverse-proxies paid calls to any backend (Rails, PHP, Deno,
   whatever). Your backend code doesn't change at all.

4. **Full Go template** — The backend in this repo uses a clean
   **wire/example separation** (enforced at compile time via
   `go list -deps`). Fork the repo, replace `example/rivalyze/` with your
   package, change one line in `cmd/api/main.go`, deploy.

5. **`agent_budget` Soroban contract** — 200 lines of Rust that enforces
   per-agent daily USDC spending caps **on-chain**. The backend middleware
   calls `try_spend` before every settlement; over-cap spends are rejected
   BEFORE any USDC moves. Events are emitted for a trustless audit trail.

Plus a bundled **Rivalyze example** that actually does something useful:
a real sentiment-analysis service that scrapes Instagram via Apify, analyzes
via OpenAI `gpt-5-mini`, and monetizes the result at $0.10 USDC per call
(with ~80 % operator margin over API costs).

---

## Why mainnet, not testnet

- **OZ facilitator `areFeesSponsored=true` flow** is mainnet-first;
  testnet support is partial.
- Real USDC moving through real wallets is more credible to judges than
  testnet noise.
- The economics work: a $0.10 call earns the operator ~$0.08 net. The
  only real outlay is ~2 XLM per `CreateAccount` sponsor (optional,
  `--demo` mode only).

**On-chain contract:** the `agent_budget` Soroban contract is deployed on
**mainnet** at `CCLM7COOL4SMIUXGL3S6MRK65PIV2SOWDIUBXDEZSFSEFSCB3ZGVJSZJ`,
using the production treasury `GAVHN…75TX5` as operator. Every set_cap and
try_spend call emits events on-chain, auditable via stellar.expert.

---

## On-chain proofs

All transactions are verifiable on stellar.expert.

### Stellar mainnet (x402 payment settlements)

| What | Tx | Link |
|---|---|---|
| First sponsored agent wallet (CreateAccount, 2 XLM from treasury) | `e8c93da6…` | [explorer](https://stellar.expert/explorer/public/tx/e8c93da60511a222e6b125f674b15db661dc708036107393d10ef01b613bf744) |
| USDC trustline establishment | `d46c7f91…` | [explorer](https://stellar.expert/explorer/public/tx/d46c7f91229258d1ca1b64bbd10b839a6697d66933df22ad7728f02930ea2190) |
| Treasury → burner USDC funding | `14d6e7fa…` | [explorer](https://stellar.expert/explorer/public/tx/14d6e7fa9337e206e8ca737b796c027729369fe09ce9614ade1d2c6c150a8680) |
| **First live x402 settlement (0.04 USDC via OZ facilitator)** | `af4d17dd…` | [explorer](https://stellar.expert/explorer/public/tx/af4d17dd8a5c33004365ae4d5c66c82d25cadbabe6af5a63c2450c0fd64fe58a) |
| Production deploy sponsor (second agent from live VPS) | `a1b1117d…` | [explorer](https://stellar.expert/explorer/public/tx/a1b1117d606ad58ab54eee58229f8fca03fc294b4b68df97991fa8b23fbeae4f) |

**Production treasury wallet:**
[`GAVHN4KJJY7XQCUR3TF3ZPCKJTDEDB5OZXTDCFIWJWLPRP4LMMQ75TX5`](https://stellar.expert/explorer/public/account/GAVHN4KJJY7XQCUR3TF3ZPCKJTDEDB5OZXTDCFIWJWLPRP4LMMQ75TX5)

### Stellar mainnet (Soroban spending-limits contract)

| What | Tx | Link |
|---|---|---|
| Contract WASM upload | `11fe5932…` | [explorer](https://stellar.expert/explorer/public/tx/11fe5932c01b4952e6398df589cd524ec1c31901616bf913c4482ca96fdfa025) |
| Contract deploy | `c953fd69…` | [explorer](https://stellar.expert/explorer/public/tx/c953fd69873e200c9365d5b918f1c2bcb598a04a19286ac281f041f3dff105c0) |
| `set_cap` (1 USDC daily cap, emitted `cap_set` event) | `b563aaff…` | [explorer](https://stellar.expert/explorer/public/tx/b563aaffa791f8f85aa6e8a65be48c6b7bf5632d3b664e2274f65aba3631f308) |
| `try_spend` (0.1 USDC approved, emitted `paid_call` event) | `35683406…` | [explorer](https://stellar.expert/explorer/public/tx/35683406626c36f4ecaca5cfd21df14c0fa99a33810a8f2bc381fe0062c5b862) |

**Contract address (mainnet):**
[`CCLM7COOL4SMIUXGL3S6MRK65PIV2SOWDIUBXDEZSFSEFSCB3ZGVJSZJ`](https://stellar.expert/explorer/public/contract/CCLM7COOL4SMIUXGL3S6MRK65PIV2SOWDIUBXDEZSFSEFSCB3ZGVJSZJ)

---

## Judge experience: verify in 60 seconds

### Zero-setup path (browser only)

1. Open <https://rivalyze.ffarinas.com> — operator dashboard with live SSE feed
2. Open `/api/catalog` — JSON catalog of the paid endpoint with price + USDC SAC
3. Click any tx hash above → stellar.expert

### Click-and-try path (~2 minutes)

```bash
git clone https://github.com/ffarinas/x402-mcp-stellar-template
cd x402-mcp-stellar-template/mcp-server && npm install && npm run build

# Provision a burner wallet against the live deploy
RIVALYZE_BASE_URL=https://rivalyze.ffarinas.com \
RIVALYZE_FRONTEND_URL=https://rivalyze.ffarinas.com \
RIVALYZE_DRY_RUN=false \
node dist/cli.js init --demo

# Run the MCP smoke test against the live deploy
RIVALYZE_BASE_URL=https://rivalyze.ffarinas.com \
node scripts/smoke-test.mjs
```

### Full local validation path (~10 minutes)

```bash
# 1. Backend smoke test (direct handler, no HTTP, no DB)
cd backend
source .env && go run ./cmd/test-rivalyze "stellar blockchain"
# → real Apify scrape + real OpenAI analysis

# 2. Full demo script (3 acts with narration)
cd .. && ./demo/record.sh

# 3. Soroban safety-rail demo on mainnet
cd backend && go run ./cmd/budget-demo
```

---

## Five Stellar primitives used

| Primitive | Where it's used | Why it matters |
|---|---|---|
| **x402 v2 `exact` scheme on stellar:pubnet** | The whole flow | The protocol itself; integer stroops and `areFeesSponsored=true` are the gotchas we absorb |
| **OpenZeppelin Built-on-Stellar facilitator** | `internal/x402/facilitator.go` + middleware libs | verify + settle without forcing operators to learn Soroban |
| **SEP-10 Web Authentication** | Operator dashboard login + agent dashboard handoff + embedded libraries | Wallet-based auth without passwords, JWT sessions |
| **Treasury-sponsored `CreateAccount`** | `internal/stellar/sponsor.go` + `x402-mcp init --demo` | Agents bootstrap without XLM in their pocket |
| **Soroban `agent_budget` contract + events** | `contracts/spending_limits/` + `backend/cmd/budget-demo` | On-chain spending limits with emitted attestation events |
| **USDC SAC (Soroban Asset Contract)** | `X402_USDC_CONTRACT` in config | Bridges classic USDC into the Soroban world x402 lives in |

---

## Decisions we made (and why)

### Mock vs. real scraping in the example
**Decision:** Rivalyze uses **real Apify + real OpenAI** when the keys are
set, **deterministic mock** when they're not.
**Why:** Judges/evaluators can run the full stack offline. Dev builds work
without API keys. The video shows real live scraping and analysis.

### Self-fund as default in `x402-mcp init`
**Decision:** The default flow asks the agent developer to fund their own
XLM (~2 XLM = $0.50). The `--demo` flag triggers the old operator-sponsored
path, documented as "hackathon convenience, not production."
**Why:** Operator-sponsored sponsoring doesn't scale. At 10k agents, the
operator is on the hook for 20k XLM (~$5k). Inverting the default is the
right production pattern; `--demo` exists so evaluators can try in 30s.

### Five integration paths, not one
**Decision:** Ship npm + PyPI + Go binary + Go template + Soroban contract
all in the same repo.
**Why:** x402 is meaningless unless SaaS operators can actually adopt it.
A single Go template serves Go developers; the npm/PyPI middleware libraries
serve Node/Python (which is 80% of agent dev); the sidecar binary serves
everything else. The Soroban contract adds the on-chain safety layer that
no existing x402 project has.

### SEP-10 as dashboard auth, not just agent handoff
**Decision:** The middleware libraries embed a single-page operator
dashboard at `/x402/dashboard` that uses SEP-10 for login.
**Why:** SEP-10 is usually treated as a "fiat anchor login" protocol. This
submission uses it as a general-purpose wallet-based auth layer for any
operator surface. One import, no passwords, no cookies, no rolling your
own session management. The dashboard is the **visual protagonism for
SEP-10** in the video.

### JWT (not PASETO) in the libraries
**Decision:** The Node and Python libraries use `jsonwebtoken` and `pyjwt`.
The Go backend uses PASETO.
**Why:** The Go backend can afford the extra security of PASETO (no
algorithm confusion bug). The libraries prioritize developer familiarity —
every Node/Python dev knows JWT already.

### Single-endpoint example
**Decision:** Rivalyze has **one** paid endpoint (`/api/x402/sentiment`),
not five like earlier iterations.
**Why:** Judges should understand the example in 5 seconds. "You POST a
topic, you get back sentiment analysis, the agent pays 10 cents." One
endpoint is enough to show the wire; more endpoints just distract.

---

## Known limitations

- **Single-tenant.** `demoOrgID = 1` is hardcoded in the example. The wire's
  `organizations`/`users` tables are multi-tenant ready, the example isn't.
- **No automatic refund** if the handler panics after settlement. The call
  is logged so manual refund is possible, but there's no reverse hook.
- **On-chain contract deployed to mainnet.** The agent_budget contract runs on
  but requires the mainnet treasury to sign; we kept the two networks
  separate for this submission to avoid entangling live USDC with untested
  contract calls.
- **No npm publish.** Distribution of the libraries is `git clone +
  npm install`. Out of scope for the hackathon timebox.
- **Dashboard is in-memory only.** For multi-instance production, the
  `defaultLogger` should be replaced with Redis or a DB-backed logger
  (the interface is plug-in).

---

## What's NOT in this submission

- No multi-tenant Rivalyze UI (operator dashboard works but is single-org).
- No LLM-based insight generation beyond the sentiment call.
- No proprietary scraping integrations.
- No real-time SSE feed in the middleware libraries (the full Go backend
  has it; the libraries use a simpler polling-based stats endpoint).

---

## How this maps to the hackathon brief

| Ask | How this submission addresses it |
|---|---|
| **Real Stellar interaction** | Mainnet deploy with real USDC, 4 tx hashes above |
| **Agent-callable monetization** | MCP stdio server with budget enforcement; tested with Claude Code + MCP smoke test |
| **x402 protocol** | v2 `exact` scheme, stroops, `areFeesSponsored=true`, OZ facilitator |
| **Working public demo** | <https://rivalyze.ffarinas.com> with HTTPS + SEP-10 login |
| **Open source** | MIT license, full repo public, no proprietary deps |
| **Reusable contribution** | Five integration paths (npm, PyPI, sidecar, template, contract) |
| **Trust + safety** | On-chain spending limits via Soroban + emitted events |

---

## Acknowledgements

Built in 6 days by [Fabian Farinas](https://github.com/ffarinas) with
[Claude Opus 4.6](https://www.anthropic.com/claude) as pair-programmer.
The MCP + x402 mainnet integration and the 5-integration-path architecture
are entirely original work.

- **OpenZeppelin Built-on-Stellar** team for the facilitator + `@x402/stellar`
- **Stellar Development Foundation** for SEP-10 + Horizon + Soroban + USDC SAC
- **Anthropic** for Model Context Protocol and the agentic deploy model
- **Creit Tech** for the Stellar Wallets Kit
